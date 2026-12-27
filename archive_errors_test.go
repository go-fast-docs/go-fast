// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofast

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"errors"
	"strings"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// TestArchiveErrorsWrapCore: this package's own errors and reasons wrap
// the errors of go-fast-core that name their kind, as a library's do: a
// bound gofastcore.ErrLimitExceeded, a damaged archive or member
// gofastcore.ErrMalformed, an encrypted member
// gofastcore.ErrUnsupported (no password opens it).
func TestArchiveErrorsWrapCore(t *testing.T) {
	if !errors.Is(ErrLimit, gofastcore.ErrLimitExceeded) || !errors.Is(ErrArchive, gofastcore.ErrMalformed) {
		t.Errorf("ErrLimit %v, ErrArchive %v", ErrLimit, ErrArchive)
	}
	text := strings.Repeat("some text to decompress\n", 400)
	three := zipOf(t, file{name: "a.txt", body: text}, file{name: "b.txt", body: text}, file{name: "c.txt", body: text})
	_, _, err := walkAll(t, &Extractor{MaxArchiveBytes: 12000}, Kind{LibArchive, "zip"}, "l.zip", three, WalkOptions{})
	if !errors.Is(err, ErrLimit) || !errors.Is(err, gofastcore.ErrLimitExceeded) {
		t.Errorf("the bound on an archive: %v", err)
	}
	_, _, err = walkAll(t, &Extractor{}, Kind{LibArchive, "zip"}, "n.zip", []byte("not a zip archive"), WalkOptions{})
	if !errors.Is(err, ErrArchive) || !errors.Is(err, gofastcore.ErrMalformed) {
		t.Errorf("not a zip: %v", err)
	}

	var eb bytes.Buffer
	zw := zip.NewWriter(&eb)
	w, _ := zw.CreateHeader(&zip.FileHeader{Name: "secret.txt", Method: zip.Store, Flags: 1})
	w.Write([]byte("x"))
	zw.Close()
	nested := zipOf(t, file{name: "in.zip", body: string(zipOf(t, file{name: "x.txt", body: "x"}))})
	for _, c := range []struct {
		what string
		e    *Extractor
		body []byte
		opts WalkOptions
		want error
	}{
		{"an encrypted member", &Extractor{}, eb.Bytes(), WalkOptions{}, gofastcore.ErrUnsupported},
		{"a member past the bound on one", &Extractor{MaxMemberBytes: 100}, three, WalkOptions{}, gofastcore.ErrLimitExceeded},
		{"an archive nested too deep", &Extractor{}, nested, WalkOptions{MaxDepth: 1}, gofastcore.ErrLimitExceeded},
		{"a damaged archive inside", &Extractor{}, zipOf(t, file{name: "in.zip", body: "PK\x03\x04 not a zip archive"}), WalkOptions{}, gofastcore.ErrMalformed},
	} {
		_, skipped, err := walkAll(t, c.e, Kind{LibArchive, "zip"}, "a.zip", c.body, c.opts)
		if err != nil || len(skipped) == 0 || !errors.Is(skipped[0].Err, c.want) {
			t.Errorf("%s: %v %+v, want Err %v", c.what, err, skipped, c.want)
		}
	}
	// A note is no error.
	var tb bytes.Buffer
	tw := tar.NewWriter(&tb)
	tw.WriteHeader(&tar.Header{Name: "a.txt", Typeflag: tar.TypeReg, Size: 1})
	tw.Write([]byte("a"))
	tw.WriteHeader(&tar.Header{Name: "b.txt", Typeflag: tar.TypeLink, Linkname: "a.txt"})
	tw.Close()
	_, skipped, _ := walkAll(t, &Extractor{}, Kind{LibArchive, "tar"}, "h.tar", tb.Bytes(), WalkOptions{})
	if len(skipped) != 1 || !skipped[0].Note || skipped[0].Err != nil {
		t.Errorf("a hard link: %+v", skipped)
	}
}
