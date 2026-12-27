// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// TestMemberNameCodePage: members whose names are not UTF-8 (a zip
// written in an OEM code page) are named as code page 437 reads them, in
// the envelope, in Source.Name and under -dir, where two such names no
// longer become one file; each document says its name was read so.
func TestMemberNameCodePage(t *testing.T) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	// "éèê.txt" and "êèé.txt" in code page 850 (the same bytes in 437).
	for _, name := range []string{"\x82\x8a\x88.txt", "\x88\x8a\x82.txt", "plain.txt"} {
		w, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte("Some text."))
	}
	z.Close()
	in, out := t.TempDir(), t.TempDir()
	p := filepath.Join(in, "oem.zip")
	os.WriteFile(p, b.Bytes(), 0o644)

	stdout, errs, status := runCmd(t, "", "-envelope", "-quiet", p)
	es := envelopes(t, stdout)
	if status != 0 || len(es) != 3 {
		t.Fatalf("status %d, %d lines\n%s", status, len(es), errs)
	}
	for i, want := range []string{"éèê.txt", "êèé.txt", "plain.txt"} {
		d := es[i].Document
		if es[i].Path != p+"/"+want || d == nil || d.Source.Name != "oem.zip/"+want {
			t.Errorf("line %d: path %q, want %q", i, es[i].Path, p+"/"+want)
			continue
		}
		warned := false
		for _, w := range d.Warnings {
			warned = warned || w.Code == gofastcore.WarnInputRepaired && strings.Contains(w.Message, "code page 437")
		}
		if warned != (want != "plain.txt") {
			t.Errorf("%s: warnings %+v", want, d.Warnings)
		}
	}

	_, errs, status = runCmd(t, "", "-quiet", "-dir", out, p)
	entries, _ := os.ReadDir(filepath.Join(out, "oem.zip"))
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if status != 0 || strings.Join(names, "|") != "plain.txt.json|éèê.txt.json|êèé.txt.json" {
		t.Errorf("-dir: status %d, files %q\n%s", status, names, errs)
	}
}
