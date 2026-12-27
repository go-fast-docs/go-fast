// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/go-fast-docs/go-fast"
	"github.com/go-fast-docs/go-fast-core"
)

// unwritable has the document of each file whose name holds "bad" come
// with a time that JSON cannot hold (an offset of 24 hours), after
// hundreds of KB that it can.
func unwritable(t *testing.T) {
	read := extractKind
	extractKind = func(e *gofast.Extractor, ctx context.Context, kind gofast.Kind, name string, r io.ReaderAt, size int64, o *gofastcore.Options) (*gofastcore.Document, error) {
		doc, err := read(e, ctx, kind, name, r, size, o)
		if doc != nil && strings.Contains(o.Name, "bad") {
			d := gofastcore.New("text")
			d.Source.Name = "inner"
			d.Metadata.Created = time.Date(2024, 2, 1, 10, 0, 0, 0, time.FixedZone("", 24*3600))
			doc.Children = append(doc.Children, d)
		}
		return doc, err
	}
	t.Cleanup(func() { extractKind = read })
}

// A document that cannot be written as JSON fails by itself: an error
// with its name, and with -envelope a line of its own; nothing of it is
// written, it counts as not read, and the next file is read.
func TestUnwritableDocument(t *testing.T) {
	unwritable(t)
	dir := t.TempDir()
	var paths []string
	for _, name := range []string{"a.html", "bad.html", "c.html"} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(strings.Repeat("<p>A paragraph of the page.</p>\n", 10000)), 0o600); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, p)
	}
	bad := paths[1]
	said := func(errs string, status int) {
		t.Helper()
		if status != 1 || !strings.Contains(errs, bad+": the document cannot be written as JSON: ") || !strings.Contains(errs, "gofast: 2 documents, 1 not read") {
			t.Errorf("status %d, messages:\n%s", status, errs)
		}
	}
	for _, args := range [][]string{{"-envelope"}, {"-envelope", "-children=separate"}, {}, {"-children=separate"}, {"-j", "1"}} {
		out, errs, status := runCmd(t, "", append(args, paths...)...)
		said(errs, status)
		lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
		want := 2
		if len(args) > 0 && args[0] == "-envelope" {
			want = 3
		}
		if len(lines) != want {
			t.Fatalf("%v: %d lines, want %d", args, len(lines), want)
		}
		for i, line := range lines {
			var rec struct {
				Path     string
				Document json.RawMessage
				Error    struct{ Kind, Message string }
			}
			if err := json.Unmarshal([]byte(line), &rec); err != nil {
				t.Errorf("%v: line %d: %v", args, i+1, err)
			}
			if want == 3 && (rec.Path != paths[i] || (i == 1) != (rec.Error.Kind == "failed") || (i == 1) == (rec.Document != nil)) {
				t.Errorf("%v: line %d: path %q, error %+v", args, i+1, rec.Path, rec.Error)
			}
		}
	}
	// Alone, and in Markdown, which has no time in it.
	if out, errs, status := runCmd(t, "", bad); out != "" || status != 1 || !strings.Contains(errs, bad+": ") {
		t.Errorf("alone: %d bytes, status %d, messages %s", len(out), status, errs)
	}
	if out, errs, status := runCmd(t, "", "-format", "markdown", bad); out == "" || status != 0 {
		t.Errorf("Markdown: status %d, messages %s", status, errs)
	}
	// In files.
	o := filepath.Join(dir, "out")
	_, errs, status := runCmd(t, "", append([]string{"-dir", o}, paths...)...)
	said(errs, status)
	if got := names(t, o); got != "a.html.json c.html.json" {
		t.Errorf("-dir: %s", got)
	}
	_, errs, status = runCmd(t, "", append([]string{"-o", filepath.Join(o, "all.json")}, paths...)...)
	said(errs, status)
	if b, err := os.ReadFile(filepath.Join(o, "all.json")); err != nil || strings.Count(string(b), "\n") != 2 {
		t.Errorf("-o: %v, %d bytes", err, len(b))
	}
	if _, _, status := runCmd(t, "", "-o", filepath.Join(o, "none.json"), bad); status != 1 {
		t.Errorf("-o alone: status %d", status)
	}
	if got := names(t, o); got != "a.html.json all.json c.html.json" {
		t.Errorf("-o: %s", got)
	}
}

func names(t *testing.T, dir string) string {
	t.Helper()
	list, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range list {
		out = append(out, e.Name())
	}
	return strings.Join(out, " ")
}

// A disk that is full leaves no part of a document: the file of -o is cut
// back to the whole documents in it, and one of -dir is not there, or
// empty if it was.
func TestFullDisk(t *testing.T) {
	dir := t.TempDir()
	var in []string
	for name, n := range map[string]int{"a.html": 10, "b.html": 10_000, "c.html": 10} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(strings.Repeat("<p>A paragraph of the page.</p>\n", n)), 0o600); err != nil {
			t.Fatal(err)
		}
		in = append(in, p)
	}
	slices.Sort(in)
	write := writeOut
	defer func() { writeOut = write }()
	left := 0
	writeOut = func(f *os.File, b []byte) (int, error) {
		if left -= len(b); left < 0 {
			n, _ := write(f, b[:len(b)/2])
			return n, errors.New("no space left on device")
		}
		return write(f, b)
	}
	run := func(args ...string) string {
		t.Helper()
		left = 100_000
		_, errs, status := runCmd(t, "", args...)
		if status != 1 || !strings.Contains(errs, "no space left on device") {
			t.Errorf("%v: status %d, messages %s", args, status, errs)
		}
		return errs
	}
	for _, format := range []string{"json", "markdown", "html", "text"} {
		o := filepath.Join(dir, "out")
		for _, there := range []bool{false, true} {
			os.RemoveAll(o)
			if err := os.MkdirAll(o, 0o700); err != nil {
				t.Fatal(err)
			}
			all, one := filepath.Join(o, "all"), filepath.Join(o, "b.html"+extensions[format])
			if there {
				for _, p := range []string{all, one} {
					if err := os.WriteFile(p, []byte("as it was"), 0o600); err != nil {
						t.Fatal(err)
					}
				}
			}
			// The first document is whole, the second does not fit.
			run(append([]string{"-format", format, "-o", all}, in...)...)
			left = 1 << 30
			both, _, _ := runCmd(t, "", "-format", format, in[0], in[2])
			got, err := os.ReadFile(all)
			rest, ok := strings.CutPrefix(both, string(got))
			named := 1 // how often a document has its name
			if format == "html" {
				named = 2 // in an attribute too
			}
			if err != nil || len(got) == 0 || !ok || strings.Count(string(got), ".html") != named || strings.Count(rest, ".html") != named {
				t.Errorf("-o, %s: %v, not the first document alone:\n%.300s", format, err, got)
			}
			// None is whole.
			os.Remove(all)
			run("-format", format, "-o", all, in[1])
			if _, err := os.Stat(all); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("-o, %s: a file with no document is left (%v)", format, err)
			}
			if errs := run(append([]string{"-format", format, "-dir", o}, in...)...); !strings.Contains(errs, "1 document, 2 not read") {
				t.Errorf("-dir, %s: %s", format, errs)
			}
			list := names(t, o)
			if info, err := os.Stat(one); there && (err != nil || info.Size() != 0) || !there && err == nil {
				t.Errorf("-dir, %s: %s: the one that did not fit: %v, %v", format, list, info, err)
			}
			if strings.Contains(list, ".tmp") {
				t.Errorf("-dir, %s: left %s", format, list)
			}
		}
	}
}

// TestMain runs the command itself in place of the tests where a test
// says so, to have a process of its own to stop.
func TestMain(m *testing.M) {
	if os.Getenv("GOFAST_TEST_COMMAND") == "1" {
		main()
	}
	os.Exit(m.Run())
}

// A command that is stopped leaves the documents it has written, with -o
// as with -dir, by a signal it knows nothing of as well as by the one no
// program sees.
func TestStopped(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("signals")
	}
	for _, sig := range []os.Signal{syscall.SIGTERM, os.Kill} {
		for _, flag := range []string{"-o", "-dir"} {
			dir := t.TempDir()
			for _, name := range []string{"a.txt", "b.txt"} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte("Hello"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			out := filepath.Join(dir, "out")
			// It waits at its standard input, which does not end.
			cmd := exec.Command(os.Args[0], "-quiet", flag, out, filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt"), "-")
			cmd.Env = append(os.Environ(), "GOFAST_TEST_COMMAND=1")
			stdin, err := cmd.StdinPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			whole := func() bool {
				if flag == "-o" {
					b, _ := os.ReadFile(out)
					return strings.Count(string(b), "\n") == 2 && strings.HasSuffix(string(b), "\n")
				}
				list, _ := os.ReadDir(out)
				return len(list) == 2 && list[0].Name() == "a.txt.json" && list[1].Name() == "b.txt.json"
			}
			for range 1000 { // ten seconds, which it never takes
				if whole() {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			cmd.Process.Signal(sig)
			err = cmd.Wait()
			stdin.Close()
			if err == nil || !whole() {
				t.Errorf("%v, %s: %v, the two documents are not there as they were", sig, flag, err)
			}
		}
	}
}

// -o writes through a symbolic link, to a file in a directory that takes
// no new one, and to what is no file.
func TestOutputInPlace(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symbolic links and modes of directories")
	}
	dir := t.TempDir()
	in := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(in, []byte("Hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "sub")
	file, link := filepath.Join(sub, "out.json"), filepath.Join(dir, "link")
	for _, err := range []error{os.Mkdir(sub, 0o700), os.WriteFile(file, nil, 0o600), os.Symlink(file, link)} {
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, shut := range []bool{false, true} {
		if shut {
			if err := os.Chmod(sub, 0o500); err != nil {
				t.Fatal(err)
			}
			defer os.Chmod(sub, 0o700)
		}
		os.Truncate(file, 0)
		if _, errs, status := runCmd(t, "", "-quiet", "-o", link, in); status != 0 {
			t.Fatal(errs)
		}
		if b, err := os.ReadFile(file); err != nil || !json.Valid(b) {
			t.Errorf("through the link: %q, %v", b, err)
		}
		if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Errorf("the link is gone: %v, %v", info, err)
		}
	}
	if _, errs, status := runCmd(t, "", "-quiet", "-o", os.DevNull, in); status != 0 {
		t.Error(errs)
	}
}

// canWrite gives the error WriteJSON gives, wherever in a document what
// cannot be written is, and none for what can.
func TestCanWriteAsWriteJSON(t *testing.T) {
	block := func(change func(b *gofastcore.Block)) *gofastcore.Document {
		d := gofastcore.New("text")
		p := gofastcore.Part{Kind: gofastcore.PartBody, Number: 1}
		for range 600 {
			p.Blocks = append(p.Blocks, gofastcore.Block{Kind: gofastcore.KindTable, Text: "text", Table: &gofastcore.Table{Rows: [][]string{{"a", "b"}}}})
		}
		change(&p.Blocks[599])
		d.Parts = []gofastcore.Part{{Kind: gofastcore.PartBody, Number: 1}, p}
		return d
	}
	plain := func(change func(d *gofastcore.Document)) *gofastcore.Document {
		d := block(func(*gofastcore.Block) {})
		change(d)
		return d
	}
	zone := time.Date(2024, 2, 1, 0, 0, 0, 0, time.FixedZone("", 24*3600))
	cycle := gofastcore.New("text")
	cycle.Children = []*gofastcore.Document{cycle}
	for name, d := range map[string]*gofastcore.Document{
		"sound":    plain(func(d *gofastcore.Document) { d.Children = []*gofastcore.Document{block(func(*gofastcore.Block) {})} }),
		"created":  plain(func(d *gofastcore.Document) { d.Metadata.Created = zone }),
		"modified": plain(func(d *gofastcore.Document) { d.Metadata.Modified = time.Date(12024, 1, 1, 0, 0, 0, 0, time.UTC) }),
		"outline": plain(func(d *gofastcore.Document) {
			d.Outline = []gofastcore.OutlineItem{{Title: "x", Part: 1, Y: math.Inf(1)}}
		}),
		"warning": plain(func(d *gofastcore.Document) { d.Warnings = []gofastcore.Warning{{Code: "x"}} }),
		"origin": plain(func(d *gofastcore.Document) {
			d.Source.Origin = &gofastcore.ChildPlace{Loc: gofastcore.Location{BBox: gofastcore.Rect{X0: math.NaN()}}}
		}),
		"part's height":      plain(func(d *gofastcore.Document) { d.Parts[1].Height = math.Inf(1) }),
		"part's kind":        plain(func(d *gofastcore.Document) { d.Parts[1].Kind = 0 }),
		"part's width":       plain(func(d *gofastcore.Document) { d.Parts[0].Width = math.NaN() }),
		"part's warning":     plain(func(d *gofastcore.Document) { d.Parts[1].Warnings = []gofastcore.Warning{{Code: "x"}} }),
		"block's kind":       block(func(b *gofastcore.Block) { b.Kind = 0 }),
		"first block's kind": plain(func(d *gofastcore.Document) { d.Parts[1].Blocks[0].Kind = 0 }),
		"block's box":        block(func(b *gofastcore.Block) { b.Loc.BBox = gofastcore.Rect{X1: math.Inf(-1)} }),
		"picture's crop": block(func(b *gofastcore.Block) {
			b.Image = &gofastcore.Image{Crop: &gofastcore.ImageCrop{Right: math.NaN()}}
		}),
		"row's box": block(func(b *gofastcore.Block) {
			b.Table.RowLocs = []gofastcore.Location{{BBox: gofastcore.Rect{Y0: math.NaN()}}}
		}),
		"column's box": block(func(b *gofastcore.Block) {
			b.Table.ColLocs = []gofastcore.Location{{BBox: gofastcore.Rect{Y1: math.Inf(1)}}}
		}),
		"cell's type": block(func(b *gofastcore.Block) { b.Table.Cells = []gofastcore.CellDetail{{Type: 200}} }),
		"child": plain(func(d *gofastcore.Document) {
			d.Children = []*gofastcore.Document{block(func(b *gofastcore.Block) { b.Kind = 0 })}
		}),
		"cycle": cycle,
	} {
		got, want := canWrite(d), d.WriteJSON(io.Discard, nil)
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s: %v, WriteJSON: %v", name, got, want)
		}
		if (want == nil) != (name == "sound") {
			t.Errorf("%s: WriteJSON gives %v", name, want)
		}
	}
}

// What writable looks at is all in a document that JSON may not hold: a
// number or an enum that a later go-fast-core adds to the model is to be
// looked at too.
func TestWritableLooksAtAll(t *testing.T) {
	var found []string
	var walk func(path string, x reflect.Type)
	walk = func(path string, x reflect.Type) {
		switch {
		case x == reflect.TypeFor[[]*gofastcore.Document]():
			// The children, documents too.
		case x.Implements(reflect.TypeFor[encoding.TextMarshaler]()), x.Kind() == reflect.Float64, x.Kind() == reflect.Float32, x.Kind() == reflect.Interface:
			found = append(found, strings.TrimSpace(path))
		case x == reflect.TypeFor[gofastcore.Rect]():
			found = append(found, strings.TrimSpace(path))
		case x.Kind() == reflect.Pointer, x.Kind() == reflect.Slice, x.Kind() == reflect.Array, x.Kind() == reflect.Map:
			walk(path, x.Elem())
		case x.Kind() == reflect.Struct:
			for field := range x.Fields() {
				walk(path+" "+field.Name, field.Type)
			}
		}
	}
	walk("", reflect.TypeFor[gofastcore.Document]())
	want := []string{
		"Metadata Created", "Metadata Modified", "Outline Y", "Source Origin Loc BBox", "Warnings Severity",
		"Parts Kind", "Parts Width", "Parts Height", "Parts Warnings Severity",
		"Parts Blocks Kind", "Parts Blocks Loc BBox", "Parts Blocks Table Cells Type", "Parts Blocks Table RowLocs BBox", "Parts Blocks Table ColLocs BBox",
		"Parts Blocks Image Crop Left", "Parts Blocks Image Crop Top", "Parts Blocks Image Crop Right", "Parts Blocks Image Crop Bottom",
		// Display, Origin and Style have a text for every value.
		"Parts Display", "Parts Blocks Origin", "Parts Blocks Display", "Parts Blocks Spans Style", "Parts Blocks Spans Display", "Parts Blocks Table Display Display",
	}
	slices.Sort(found)
	slices.Sort(want)
	if !slices.Equal(found, want) {
		t.Errorf("the model holds\n%q\nand writable knows\n%q", found, want)
	}
}
