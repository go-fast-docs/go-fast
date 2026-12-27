// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// TestGzipCutShort: a .gz cut short gives the text decompressed before
// the cut, in a document that says so, and then the archive's error:
// exit status 1, kind malformed. It gave nothing but the error.
func TestGzipCutShort(t *testing.T) {
	var sb strings.Builder
	for i := range 4000 {
		fmt.Fprintf(&sb, "line %d of the notes, with some words in it\n", i)
	}
	var b bytes.Buffer
	zw := gzip.NewWriter(&b)
	zw.Write([]byte(sb.String()))
	zw.Close()
	p := filepath.Join(t.TempDir(), "notes.txt.gz")
	os.WriteFile(p, b.Bytes()[:b.Len()/2], 0o644)

	out, errs, status := runCmd(t, "", "-envelope", p)
	es := envelopes(t, out)
	if status != 1 || len(es) != 2 || es[0].Document == nil || es[1].Error == nil {
		t.Fatalf("status %d\n%.300s\n%s", status, out, errs)
	}
	d := es[0].Document
	said := false
	for _, w := range d.Warnings {
		said = said || w.Code == gofastcore.WarnInputRepaired && strings.Contains(w.Message, "the file is cut short")
	}
	text := d.Text()
	if es[0].Path != p+"/notes.txt" || !said || !strings.HasPrefix(text, "line 0 of the notes") || !strings.Contains(text, "line 500 of the notes") || strings.Contains(text, "line 3999 ") {
		t.Errorf("the member: path %s, warnings %+v, %d bytes of text", es[0].Path, d.Warnings, len(text))
	}
	if es[1].Path != p || es[1].Error.Kind != "malformed" || !strings.Contains(es[1].Error.Message, "the file is cut short") ||
		!strings.Contains(es[1].Error.Message, "decompressed before the damage were read, as notes.txt") {
		t.Errorf("the archive: %+v", es[1].Error)
	}
	if !strings.Contains(errs, "gofast: 1 document, 1 not read") {
		t.Errorf("summary: %s", errs)
	}
}
