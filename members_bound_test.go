// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofast

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// flaggedZip is a zip of n stored one-byte members: encrypted (the flag
// set), or named outside the archive.
func flaggedZip(t *testing.T, n int, kind string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for i := range n {
		h := &zip.FileHeader{Name: fmt.Sprintf("m%06d.txt", i), Method: zip.Store}
		switch kind {
		case "encrypted":
			h.Flags |= 1
		case "outside":
			h.Name = "../" + h.Name
		case "mixed":
			if i%2 == 1 {
				h.Flags |= 1
			}
		}
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte("x"))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// danglingLinks is a tar of n hard links to a file that is not in it.
func danglingLinks(n int) []byte {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for i := range n {
		tw.WriteHeader(&tar.Header{Typeflag: tar.TypeLink, Name: fmt.Sprintf("l%06d.txt", i), Linkname: "nowhere.txt", Mode: 0o644})
	}
	tw.Close()
	return buf.Bytes()
}

// TestSkippedMembersBounded: the members an archive read as one document
// leaves out (encrypted, named outside it, a hard link to nothing) count
// against MaxArchiveMembers as the members read do. Past the bound they
// are counted, not listed: the document says how many, with
// limit.exceeded.
func TestSkippedMembersBounded(t *testing.T) {
	for _, c := range []struct {
		what, name string
		body       []byte
		bound, n   int
	}{
		{"encrypted", "a.zip", flaggedZip(t, 200, "encrypted"), 50, 200},
		{"named outside the archive", "a.zip", flaggedZip(t, 200, "outside"), 50, 200},
		{"read and encrypted in turn", "a.zip", flaggedZip(t, 200, "mixed"), 50, 200},
		{"hard links to nothing", "a.tar", danglingLinks(200), 50, 200},
		{"the default bound", "a.zip", flaggedZip(t, DefaultMaxArchiveMembers+50, "encrypted"), 0, DefaultMaxArchiveMembers + 50},
	} {
		doc, err := (&Extractor{MaxArchiveMembers: c.bound}).Extract(context.Background(), bytes.NewReader(c.body), int64(len(c.body)),
			&gofastcore.Options{Name: c.name})
		if err != nil {
			t.Errorf("%s: %v", c.what, err)
			continue
		}
		bound := c.bound
		if bound == 0 {
			bound = DefaultMaxArchiveMembers
		}
		want := fmt.Sprintf("members past %d were not read (%d members)", bound, c.n-bound)
		if len(doc.Children) != bound || len(doc.Warnings) != 1 || doc.Warnings[0].Code != gofastcore.WarnLimitExceeded ||
			doc.Warnings[0].Severity != gofastcore.SeverityError || doc.Warnings[0].Message != want {
			t.Errorf("%s: %d children of %d members under a bound of %d; warnings %+v, want %q", c.what, len(doc.Children), c.n, bound, doc.Warnings, want)
		}
	}
	// Under the bound nothing changes: each member left out is a child.
	b := flaggedZip(t, 20, "mixed")
	doc, err := (&Extractor{}).Extract(context.Background(), bytes.NewReader(b), int64(len(b)), &gofastcore.Options{Name: "a.zip"})
	if err != nil || len(doc.Children) != 20 || len(doc.Warnings) != 0 {
		t.Errorf("%v: %d children, warnings %+v", err, len(doc.Children), doc.Warnings)
	}
}
