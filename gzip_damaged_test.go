// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofast

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// TestGzipDamaged: a gzip file of one file that is cut short, whose
// trailer is missing or wrong, or that has bytes after its end, gives
// what was decompressed before the damage, as a member that says so,
// and then the error of a damaged archive: the form of a zip cut short,
// whose members found are read before it is reported damaged.
func TestGzipDamaged(t *testing.T) {
	var sb strings.Builder
	for i := range 4000 {
		fmt.Fprintf(&sb, "line %d of the notes, with some words in it\n", i)
	}
	content := sb.String()
	whole := gzOf([]byte(content))
	wrongSum := bytes.Clone(whole)
	binary.LittleEndian.PutUint32(wrongSum[len(wrongSum)-8:], 0xDEADBEEF)
	for _, c := range []struct {
		what   string
		body   []byte
		all    bool // everything was decompressed
		damage string
	}{
		{"cut at 70%", whole[:len(whole)*7/10], false, "the file is cut short"},
		{"its trailer missing", whole[:len(whole)-8], true, "the file is cut short"},
		{"its last 4 bytes missing", whole[:len(whole)-4], true, "the file is cut short"},
		{"zero bytes after its end", append(bytes.Clone(whole), make([]byte, 1024)...), true, "bytes that are no gzip data follow its end"},
		{"text after its end", append(bytes.Clone(whole), "appended text\n"...), true, "bytes that are no gzip data follow its end"},
		{"a wrong checksum", wrongSum, true, "its checksum or its length is not that of what was decompressed"},
	} {
		var members []Member
		var data []string
		err := (&Extractor{}).Walk(context.Background(), Kind{LibArchive, "gzip"}, "notes.txt.gz", bytes.NewReader(c.body), int64(len(c.body)),
			WalkOptions{}, func(m Member) error {
				b := make([]byte, m.Size)
				m.R.ReadAt(b, 0)
				members, data = append(members, m), append(data, string(b))
				return nil
			}, func(s Skipped) { t.Errorf("%s: skipped %+v", c.what, s) })
		if !errors.Is(err, ErrArchive) || !errors.Is(err, gofastcore.ErrMalformed) || !strings.Contains(err.Error(), c.damage) {
			t.Errorf("%s: error %v, want a damaged archive: %s", c.what, err, c.damage)
		}
		if len(members) != 1 {
			t.Errorf("%s: %d members, want what was decompressed", c.what, len(members))
			continue
		}
		m := members[0]
		if m.Path != "notes.txt" || m.Size == 0 || !strings.HasPrefix(content, data[0]) || c.all != (data[0] == content) {
			t.Errorf("%s: member %q of %d bytes (of %d), all of it: %v", c.what, m.Path, m.Size, len(content), data[0] == content)
		}
		if !strings.Contains(m.Repaired, c.damage) || !strings.Contains(m.Repaired, fmt.Sprintf("%d bytes", m.Size)) ||
			!strings.Contains(err.Error(), fmt.Sprintf("the %d bytes decompressed before the damage were read, as notes.txt", m.Size)) {
			t.Errorf("%s: Repaired %q, error %v", c.what, m.Repaired, err)
		}

		// As one document: the member is a child that says so, and the
		// archive says it is damaged, at error.
		doc, err := (&Extractor{}).Extract(context.Background(), bytes.NewReader(c.body), int64(len(c.body)), &gofastcore.Options{Name: "notes.txt.gz"})
		if err != nil || len(doc.Children) != 1 {
			t.Errorf("%s: Extract: %v", c.what, err)
			continue
		}
		if len(doc.Warnings) != 1 || doc.Warnings[0].Code != gofastcore.WarnInputRepaired || doc.Warnings[0].Severity != gofastcore.SeverityError ||
			!strings.Contains(doc.Warnings[0].Message, c.damage) || strings.Contains(doc.Warnings[0].Message, "members before the damage") {
			t.Errorf("%s: the archive's warnings %+v", c.what, doc.Warnings)
		}
		child, said := doc.Children[0], false
		for _, w := range child.Warnings {
			said = said || w.Code == gofastcore.WarnInputRepaired && w.Message == m.Repaired
		}
		if !said || !strings.HasPrefix(content, child.Text()[:min(len(child.Text()), 40)]) || child.Text() == "" {
			t.Errorf("%s: the child's warnings %+v, text %.40q", c.what, child.Warnings, child.Text())
		}
	}

	// Nothing decompressed: no member, the archive's error alone, as before.
	got, _, err := walkAll(t, &Extractor{}, Kind{LibArchive, "gzip"}, "notes.txt.gz", whole[:12], WalkOptions{})
	if !errors.Is(err, ErrArchive) || len(got) != 0 {
		t.Errorf("cut in its header: %q %v", got, err)
	}
	// Two gzip members are one file, read whole, as before.
	two := append(gzOf([]byte("first\n")), gzOf([]byte("second\n"))...)
	got, _, err = walkAll(t, &Extractor{}, Kind{LibArchive, "gzip"}, "two.txt.gz", two, WalkOptions{})
	if err != nil || strings.Join(got, ",") != "two.txt=first\nsecond\n" {
		t.Errorf("two members: %q %v", got, err)
	}
	// A .tar.gz cut short gives the members before the cut, as before.
	var files []file
	for i := range 40 {
		files = append(files, file{name: fmt.Sprintf("f%02d.txt", i), body: fmt.Sprintf("file %d\n%s", i, content[:5000+97*i])})
	}
	tgz := gz(tarOf(t, files...), "")
	got, _, err = walkAll(t, &Extractor{}, Kind{LibArchive, "gzip"}, "cut.tar.gz", tgz[:len(tgz)/2], WalkOptions{})
	if !errors.Is(err, ErrArchive) || len(got) == 0 || len(got) >= 40 || !strings.HasPrefix(got[0], "f00.txt=file 0\n") {
		t.Errorf("a .tar.gz cut in half: %d members, %v", len(got), err)
	}
}
