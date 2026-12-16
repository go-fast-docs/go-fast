package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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

// A file of -dir or -o is whole or is not there, whatever goes wrong
// while it is written: here the disk is full after some of it. A file
// that was there stays as it was.
func TestFullDisk(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "a.html")
	if err := os.WriteFile(in, []byte(strings.Repeat("<p>A paragraph of the page.</p>\n", 10000)), 0o600); err != nil {
		t.Fatal(err)
	}
	o := filepath.Join(dir, "out")
	if err := os.MkdirAll(o, 0o700); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(o, "old.json")
	if err := os.WriteFile(old, []byte("as it was"), 0o600); err != nil {
		t.Fatal(err)
	}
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
	for _, args := range [][]string{{"-dir", o}, {"-o", filepath.Join(o, "new.json")}, {"-o", old}} {
		left = 100_000
		_, errs, status := runCmd(t, "", append(args, in)...)
		if status != 1 || !strings.Contains(errs, "no space left on device") || strings.Contains(errs, "1 documents") {
			t.Errorf("%v: status %d, messages %s", args, status, errs)
		}
		if got := names(t, o); got != "old.json" {
			t.Errorf("%v: left %s", args, got)
		}
		if b, _ := os.ReadFile(old); string(b) != "as it was" {
			t.Errorf("%v: the file that was there holds %d bytes", args, len(b))
		}
	}
	// With room, the file that was there is replaced and keeps its mode.
	left = 1 << 30
	if _, errs, status := runCmd(t, "", "-o", old, in); status != 0 {
		t.Fatal(errs)
	}
	info, err := os.Stat(old)
	if err != nil || info.Size() < 100_000 || runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("replaced: %v, %v", info, err)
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
		"warning":        plain(func(d *gofastcore.Document) { d.Warnings = []gofastcore.Warning{{Code: "x"}} }),
		"part's kind":    plain(func(d *gofastcore.Document) { d.Parts[1].Kind = 0 }),
		"part's width":   plain(func(d *gofastcore.Document) { d.Parts[0].Width = math.NaN() }),
		"part's warning": plain(func(d *gofastcore.Document) { d.Parts[1].Warnings = []gofastcore.Warning{{Code: "x"}} }),
		"block's kind":   block(func(b *gofastcore.Block) { b.Kind = 0 }),
		"block's box":    block(func(b *gofastcore.Block) { b.Loc.BBox = gofastcore.Rect{X1: math.Inf(-1)} }),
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
