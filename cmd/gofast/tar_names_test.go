// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// TestTarNamesLatin1: the members of a tar written in a Latin-1 locale
// are named as windows-1252 reads them, in the envelope and in
// Source.Name, and each document says that its name was read so. Code
// page 437 is the zip format's rule, not a tar's.
func TestTarNamesLatin1(t *testing.T) {
	var b bytes.Buffer
	tw := tar.NewWriter(&b)
	// "été.txt" and "Résumé de réunion.txt" in Latin-1.
	for _, name := range []string{"\xe9t\xe9.txt", "R\xe9sum\xe9 de r\xe9union.txt", "plain.txt"} {
		if err := tw.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o644, Size: 10, Format: tar.FormatGNU}); err != nil {
			t.Fatal(err)
		}
		tw.Write([]byte("Some text."))
	}
	tw.Close()
	p := filepath.Join(t.TempDir(), "latin1.tar")
	os.WriteFile(p, b.Bytes(), 0o644)

	stdout, errs, status := runCmd(t, "", "-envelope", "-quiet", p)
	es := envelopes(t, stdout)
	if status != 0 || len(es) != 3 {
		t.Fatalf("status %d, %d lines\n%s", status, len(es), errs)
	}
	for i, want := range []string{"été.txt", "Résumé de réunion.txt", "plain.txt"} {
		d := es[i].Document
		if es[i].Path != p+"/"+want || d == nil || d.Source.Name != "latin1.tar/"+want {
			t.Errorf("line %d: path %q, want %q", i, es[i].Path, p+"/"+want)
			continue
		}
		warned := false
		for _, w := range d.Warnings {
			warned = warned || w.Code == gofastcore.WarnInputRepaired && strings.Contains(w.Message, "it was read as windows-1252")
		}
		if warned != (want != "plain.txt") {
			t.Errorf("%s: warnings %+v", want, d.Warnings)
		}
	}
}

// TestEncryptedMemberUnsupported: an encrypted zip member is kind
// unsupported, as no password opens it, and its line says what is not
// read; one whose name is not UTF-8 says what was assumed of the name
// there too, having no document to say it.
func TestEncryptedMemberUnsupported(t *testing.T) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	// "secrèt.txt" in code page 850 (the same bytes in 437).
	for _, name := range []string{"secr\x8at.txt", "secret.txt"} {
		w, _ := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store, Flags: 1})
		w.Write([]byte("x"))
	}
	z.Close()
	p := filepath.Join(t.TempDir(), "e.zip")
	os.WriteFile(p, b.Bytes(), 0o644)
	stdout, errs, status := runCmd(t, "", "-envelope", "-quiet", "-password", "anything", p)
	es := envelopes(t, stdout)
	if status != 1 || len(es) != 2 || es[0].Error == nil || es[1].Error == nil {
		t.Fatalf("status %d, %d lines\n%s", status, len(es), errs)
	}
	const reason = "not read: encrypted: the encryption of zip members is not read"
	if es[0].Path != p+"/secrèt.txt" || es[0].Error.Kind != "unsupported" ||
		!strings.HasPrefix(es[0].Error.Message, reason+" (its name in the archive is not UTF-8") || !strings.Contains(es[0].Error.Message, "it was read as code page 437") {
		t.Errorf("%s: %+v", es[0].Path, es[0].Error)
	}
	if es[1].Path != p+"/secret.txt" || es[1].Error.Kind != "unsupported" || !strings.HasPrefix(es[1].Error.Message, reason) || strings.Contains(es[1].Error.Message, "UTF-8") {
		t.Errorf("%s: %+v", es[1].Path, es[1].Error)
	}
}

// TestOutputFileNotLeftEmpty: -o leaves no empty file when the run wrote
// no document to it: every input failed, or none gave a document. A file
// that was there before is the caller's, and stays (emptied, as it is
// when the run begins). A run that writes keeps its file.
func TestOutputFileNotLeftEmpty(t *testing.T) {
	dir := t.TempDir()
	bad, good, empty := filepath.Join(dir, "bad.docx"), filepath.Join(dir, "good.txt"), filepath.Join(dir, "empty")
	os.WriteFile(bad, []byte("not a zip"), 0o644)
	os.WriteFile(good, []byte("Some text."), 0o644)
	os.Mkdir(empty, 0o755)
	exists := func(p string) bool {
		_, err := os.Stat(p)
		return err == nil
	}

	out := filepath.Join(dir, "out.json")
	if _, errs, status := runCmd(t, "", "-quiet", "-o", out, bad); status != 1 || exists(out) || !strings.Contains(errs, "bad.docx: ") {
		t.Errorf("every input failed: status %d, file left: %v\n%s", status, exists(out), errs)
	}
	if _, errs, status := runCmd(t, "", "-quiet", "-o", out, empty); status != 0 || exists(out) {
		t.Errorf("no document: status %d, file left: %v\n%s", status, exists(out), errs)
	}
	if _, errs, status := runCmd(t, "", "-quiet", "-o", out, bad, good); status != 1 || !exists(out) {
		t.Errorf("one document: status %d, file: %v\n%s", status, exists(out), errs)
	} else if b, _ := os.ReadFile(out); !strings.Contains(string(b), "Some text.") {
		t.Errorf("one document: %q", b)
	}
	// The file is there now, from the run before: a run that fails
	// empties it and leaves it.
	if _, _, status := runCmd(t, "", "-quiet", "-o", out, bad); status != 1 || !exists(out) {
		t.Errorf("a file that was there: status %d, file: %v", status, exists(out))
	} else if b, _ := os.ReadFile(out); len(b) != 0 {
		t.Errorf("a file that was there: %q", b)
	}
	// A directory that does not exist: nothing is read, nothing is made.
	missing := filepath.Join(dir, "nodir", "out.json")
	if _, errs, status := runCmd(t, "", "-o", missing, bad); status != 1 || exists(filepath.Dir(missing)) || strings.Contains(errs, "bad.docx: ") {
		t.Errorf("no directory: status %d\n%s", status, errs)
	}
}
