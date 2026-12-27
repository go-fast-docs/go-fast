// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofast

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"hash/crc32"
	"strings"
	"testing"
	"unicode/utf8"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// unicodePath is a zip member's Info-ZIP Unicode Path extra field
// (0x7075): the name in UTF-8, for the name whose bytes are raw.
func unicodePath(raw, name string) []byte {
	b := binary.LittleEndian.AppendUint16(nil, 0x7075)
	b = binary.LittleEndian.AppendUint16(b, uint16(5+len(name)))
	b = append(b, 1)
	b = binary.LittleEndian.AppendUint32(b, crc32.ChecksumIEEE([]byte(raw)))
	return append(b, name...)
}

// namesZip is a zip whose members have the headers given, each holding
// its own number as text.
func namesZip(t *testing.T, headers ...*zip.FileHeader) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for i, h := range headers {
		h.Method = zip.Store
		w, err := z.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte{'0' + byte(i)})
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// walkMembers gives each member's path and what is said of how it was
// read.
func walkMembers(t *testing.T, k Kind, b []byte) (paths []string, repaired []string) {
	t.Helper()
	err := (&Extractor{}).Walk(context.Background(), k, "a", bytes.NewReader(b), int64(len(b)), WalkOptions{}, func(m Member) error {
		paths = append(paths, m.Path)
		repaired = append(repaired, m.Repaired)
		return nil
	}, func(s Skipped) { t.Errorf("skipped %+v", s) })
	if err != nil {
		t.Fatal(err)
	}
	return paths, repaired
}

// TestMemberNamesNotUTF8: a member's name that is not UTF-8 (a zip
// written in an OEM code page without the UTF-8 flag, a tar written in a
// Latin-1 locale) is read from the zip's Unicode Path field when it has
// one whose checksum matches, and otherwise as code page 437 (a tar's as
// windows-1252: TestTarNamesWindows1252), which is said on the member;
// no two names become one. A name that is valid
// UTF-8 is kept as it is, flag or no flag, whatever the comment.
func TestMemberNamesNotUTF8(t *testing.T) {
	// "Résumé de réunion.txt", "éèê.txt", "êèé.txt" and a directory
	// "été", in code page 850 (the same bytes in 437).
	resume, a, b, dir := "R\x82sum\x82 de r\x82union.txt", "\x82\x8a\x88.txt", "\x88\x8a\x82.txt", "\x82t\x82/pr\x82f\x82r\x82s.txt"
	exact, wrongSum := "No\x89l.txt", "Fa\x87ade.txt"
	z := namesZip(t,
		&zip.FileHeader{Name: resume}, &zip.FileHeader{Name: a}, &zip.FileHeader{Name: b}, &zip.FileHeader{Name: dir},
		// The Unicode Path field gives the name exactly: here one that
		// code page 437 could not (the writer's page was another).
		&zip.FileHeader{Name: exact, Extra: unicodePath(exact, "Noël €.txt")},
		// A field for another name (its checksum is not this name's) is
		// not believed.
		&zip.FileHeader{Name: wrongSum, Extra: unicodePath("other", "Wrong.txt")},
		// Valid UTF-8 without the flag, as macOS writes it; and an ASCII
		// name beside a comment that is not UTF-8.
		&zip.FileHeader{Name: "déjà vu.txt", NonUTF8: true},
		&zip.FileHeader{Name: "plain.txt", Comment: "\x82t\x82"},
	)
	paths, repaired := walkMembers(t, Kind{LibArchive, "zip"}, z)
	want := []string{"Résumé de réunion.txt", "éèê.txt", "êèé.txt", "été/préférés.txt", "Noël €.txt", "Façade.txt", "déjà vu.txt", "plain.txt"}
	said := []bool{true, true, true, true, false, true, false, false}
	if strings.Join(paths, "|") != strings.Join(want, "|") {
		t.Errorf("zip names %q\nwant      %q", paths, want)
	}
	for i, r := range repaired {
		if (r != "") != said[i] || r != "" && !strings.Contains(r, "not UTF-8") || r != "" && !strings.Contains(r, "code page 437") {
			t.Errorf("%s: Repaired %q, want one: %v", paths[i], r, said[i])
		}
	}

	// A tar with Latin-1 names (GNU format; PAX names are UTF-8): two
	// names that were one (U+FFFD, t, U+FFFD) stay two.
	var tb bytes.Buffer
	tw := tar.NewWriter(&tb)
	for _, name := range []string{"\xe9t\xe9.txt", "\xe8t\xe9.txt", "ascii.txt"} {
		if err := tw.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o644, Size: 1, Format: tar.FormatGNU}); err != nil {
			t.Fatal(err)
		}
		tw.Write([]byte("x"))
	}
	tw.Close()
	paths, repaired = walkMembers(t, Kind{LibArchive, "tar"}, tb.Bytes())
	if len(paths) != 3 || paths[0] == paths[1] || strings.ContainsRune(paths[0]+paths[1], utf8.RuneError) ||
		paths[0] != "été.txt" || paths[1] != "èté.txt" || paths[2] != "ascii.txt" || repaired[0] == "" || repaired[1] == "" || repaired[2] != "" {
		t.Errorf("tar names %q, repaired %q", paths, repaired)
	}

	// As one document: the member's child says so, with input.repaired.
	doc, err := (&Extractor{}).Extract(context.Background(), bytes.NewReader(z), int64(len(z)), &gofastcore.Options{Name: "oem.zip"})
	if err != nil || len(doc.Children) != len(want) {
		t.Fatalf("%v %d children", err, len(doc.Children))
	}
	for i, c := range doc.Children {
		warned := false
		for _, w := range c.Warnings {
			if w.Code == gofastcore.WarnInputRepaired && w.Severity == gofastcore.SeverityWarning && w.Message == nameAssumed("code page 437") {
				warned = true
			}
		}
		if c.Source.Name != want[i] || warned != said[i] {
			t.Errorf("child %d: name %q, warned %v (want %q, %v): %+v", i, c.Source.Name, warned, want[i], said[i], c.Warnings)
		}
	}
}
