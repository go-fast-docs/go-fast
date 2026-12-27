// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofast

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// latin1Tar is a tar (GNU format: its names are bytes as given) with a
// file of one byte for each name, and a hard link to nothing for each
// link.
func latin1Tar(t *testing.T, names, links []string) []byte {
	t.Helper()
	var b bytes.Buffer
	tw := tar.NewWriter(&b)
	for _, name := range names {
		if err := tw.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o644, Size: 1, Format: tar.FormatGNU}); err != nil {
			t.Fatal(err)
		}
		tw.Write([]byte("x"))
	}
	for _, name := range links {
		if err := tw.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeLink, Linkname: "nowhere.txt", Mode: 0o644, Format: tar.FormatGNU}); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// TestTarNamesWindows1252: a tar member's name that is not UTF-8 is read
// as windows-1252 (a tar comes from a system whose locale was Latin-1;
// code page 437 is the zip format's rule, and stays a zip's), and the
// member says which was assumed. The five bytes windows-1252 gives no
// character are written %XX, so that no two names become one.
func TestTarNamesWindows1252(t *testing.T) {
	const win, oem = "it was read as windows-1252", "it was read as code page 437"
	// In Latin-1: "été.txt", "Résumé de réunion.txt", "Été/À côté.txt";
	// in windows-1252 alone: "€ 5.txt"; and two names apart only by a
	// byte windows-1252 gives no character.
	tb := latin1Tar(t, []string{"\xe9t\xe9.txt", "R\xe9sum\xe9 de r\xe9union.txt", "\xc9t\xe9/\xc0 c\xf4t\xe9.txt", "\x80 5.txt",
		"a\x81b.txt", "a\x8db.txt", "\x8f\x90\x9d\xe9.txt", "ascii.txt", "déjà.txt"}, nil)
	paths, repaired := walkMembers(t, Kind{LibArchive, "tar"}, tb)
	want := []string{"été.txt", "Résumé de réunion.txt", "Été/À côté.txt", "€ 5.txt", "a%81b.txt", "a%8Db.txt", "%8F%90%9Dé.txt", "ascii.txt", "déjà.txt"}
	if strings.Join(paths, "|") != strings.Join(want, "|") {
		t.Errorf("tar names %q\nwant      %q", paths, want)
	}
	for i, r := range repaired {
		assumed, escaped := i < 7, i >= 4 && i < 7
		if (r != "") != assumed || assumed && (!strings.Contains(r, win) || strings.Contains(r, "437")) || escaped != strings.Contains(r, "written as %81") {
			t.Errorf("%s: Repaired %q", want[i], r)
		}
	}
	if repaired[0] != nameAssumed("windows-1252") || repaired[4] != nameAssumed("windows-1252")+nameEscaped {
		t.Errorf("Repaired %q, %q", repaired[0], repaired[4])
	}

	// The same letters in a zip, written in code page 850 (the bytes of
	// 437 for them): a zip's name is read as code page 437, and says so.
	z := namesZip(t, &zip.FileHeader{Name: "\x82t\x82.txt"}, &zip.FileHeader{Name: "R\x82sum\x82 de r\x82union.txt"})
	paths, repaired = walkMembers(t, Kind{LibArchive, "zip"}, z)
	if strings.Join(paths, "|") != "été.txt|Résumé de réunion.txt" || repaired[0] != nameAssumed("code page 437") ||
		!strings.Contains(repaired[1], oem) || strings.Contains(repaired[1], "1252") {
		t.Errorf("zip names %q, Repaired %q", paths, repaired)
	}

	// A member left out says what was assumed of its name too: a hard
	// link to nothing in a tar, an encrypted member in a zip.
	_, skipped, err := walkAll(t, &Extractor{}, Kind{LibArchive, "tar"}, "l.tar", latin1Tar(t, nil, []string{"li\xe9.txt", "plain.txt"}), WalkOptions{})
	if err != nil || len(skipped) != 2 || skipped[0].Path != "lié.txt" || skipped[0].Repaired != nameAssumed("windows-1252") || skipped[1].Repaired != "" {
		t.Errorf("tar links: %+v %v", skipped, err)
	}
	var eb bytes.Buffer
	ez := zip.NewWriter(&eb)
	for _, name := range []string{"secr\x8at.txt", "secret.txt"} {
		w, _ := ez.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store, Flags: 1})
		w.Write([]byte("x"))
	}
	ez.Close()
	_, skipped, err = walkAll(t, &Extractor{}, Kind{LibArchive, "zip"}, "e.zip", eb.Bytes(), WalkOptions{})
	if err != nil || len(skipped) != 2 || skipped[0].Path != "secrèt.txt" || skipped[0].Repaired != nameAssumed("code page 437") || skipped[1].Repaired != "" {
		t.Errorf("zip members: %+v %v", skipped, err)
	}
	// An encrypted zip member is not read whatever the password: its
	// kind is unsupported, and the reason says what is not read.
	for _, s := range skipped {
		if !errors.Is(s.Err, gofastcore.ErrUnsupported) || errors.Is(s.Err, gofastcore.ErrPasswordRequired) ||
			s.Reason != "encrypted: the encryption of zip members is not read" {
			t.Errorf("%s: reason %q, kind %v", s.Path, s.Reason, s.Err)
		}
	}

	// As one document: the child of a member left out has the reason,
	// and input.repaired for its name.
	doc, err := (&Extractor{}).Extract(context.Background(), bytes.NewReader(eb.Bytes()), int64(eb.Len()), &gofastcore.Options{Name: "e.zip"})
	if err != nil || len(doc.Children) != 2 {
		t.Fatalf("%v", err)
	}
	for i, c := range doc.Children {
		var codes []string
		for _, w := range c.Warnings {
			codes = append(codes, string(w.Code)+"="+w.Message)
		}
		wantCodes := gofastcore.WarnChildNotExtracted + "=encrypted: the encryption of zip members is not read"
		if i == 0 {
			wantCodes += "|" + gofastcore.WarnInputRepaired + "=" + nameAssumed("code page 437")
		}
		if strings.Join(codes, "|") != wantCodes {
			t.Errorf("child %d: %q\nwant %q", i, codes, wantCodes)
		}
	}
}
