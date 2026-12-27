// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofast

import (
	"bytes"
	"compress/gzip"
	"context"
	"math/rand"
	"runtime"
	"strings"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// gzOf is content as a gzip file.
func gzOf(content []byte) []byte {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	zw.Write(content)
	zw.Close()
	return buf.Bytes()
}

// TestGzipMemberHeldAsRead: the one file of a gzip file is read into a
// buffer that grows with it, and what is held for it (WalkOptions.Hold)
// and allocated follows what is read: not the 1,032 bytes deflate could
// at most make of each compressed byte, which set aside 53 MB for a file
// of 51 KB and all a walk may hold for one of 1 MiB.
func TestGzipMemberHeldAsRead(t *testing.T) {
	noise := func(n int) []byte {
		b := make([]byte, n)
		rand.New(rand.NewSource(7)).Read(b)
		return b
	}
	for _, c := range []struct {
		what    string
		content []byte
	}{
		{"1 KiB that does not compress", noise(1 << 10)},
		{"50 KiB that does not compress", noise(50 << 10)},
		{"300 KiB that does not compress", noise(300 << 10)},
		{"200 KiB of text", []byte(strings.Repeat("a line of text that compresses well\n", 200<<10/36))},
	} {
		gz := gzOf(c.content)
		n := int64(len(c.content))
		most := 2*n + 1024 // a buffer that doubles holds at most twice what it read

		type call struct{ n, own int64 }
		var calls []call
		held := int64(0)
		hold := func(n, own int64) (func(), error) {
			calls = append(calls, call{n, own})
			held += n
			return func() { held -= n }, nil
		}
		var got Member
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		err := (&Extractor{}).Walk(context.Background(), Kind{LibArchive, "gzip"}, "x.bin.gz", bytes.NewReader(gz), int64(len(gz)),
			WalkOptions{Hold: hold}, func(m Member) error { got = m; return nil }, func(s Skipped) { t.Errorf("skipped %+v", s) })
		runtime.ReadMemStats(&after)
		if err != nil || got.Size != n {
			t.Fatalf("%s: %v, %d bytes", c.what, err, got.Size)
		}
		data := make([]byte, n)
		if _, err := got.R.ReadAt(data, 0); err != nil || !bytes.Equal(data, c.content) {
			t.Errorf("%s: the content differs (%v)", c.what, err)
		}
		// The first call holds the file; the others the member, as it grows,
		// each telling what the walk holds already (the file, and the
		// member so far).
		if len(calls) < 2 || calls[0] != (call{int64(len(gz)), 0}) {
			t.Fatalf("%s: Hold calls %v", c.what, calls)
		}
		member := int64(0)
		for _, k := range calls[1:] {
			if k.own != int64(len(gz))+member {
				t.Errorf("%s: Hold(%d, own %d), with %d held by the walk", c.what, k.n, k.own, int64(len(gz))+member)
			}
			member += k.n
		}
		if member < n || member > most {
			t.Errorf("%s: %d bytes held for a member of %d (Hold calls %v), want at most %d", c.what, member, n, calls, most)
		}
		if b, ok := got.R.(bytesReaderAt); !ok || int64(cap(b)) > most {
			t.Errorf("%s: a buffer of %d bytes for %d", c.what, cap(b), n)
		}
		if alloc := int64(after.TotalAlloc - before.TotalAlloc); alloc > 6*n+1<<20 {
			t.Errorf("%s: %d bytes allocated to read %d", c.what, alloc, n)
		}
		// The file is given back when the walk is out of it, the member
		// when it is released.
		if held != member {
			t.Errorf("%s: %d held after the walk, want the member's %d", c.what, held, member)
		}
		got.Release()
		if held != 0 {
			t.Errorf("%s: %d held after the member is released", c.what, held)
		}

		// Read as a document (Extract, a .gz attached to a message): the
		// same buffer, and what reading the member as a document takes.
		runtime.ReadMemStats(&before)
		doc, err := (&Extractor{}).Extract(context.Background(), bytes.NewReader(gz), int64(len(gz)), &gofastcore.Options{Name: "x.bin.gz"})
		runtime.ReadMemStats(&after)
		if err != nil || len(doc.Children) != 1 {
			t.Fatalf("%s: Extract: %v", c.what, err)
		}
		if alloc := int64(after.TotalAlloc - before.TotalAlloc); alloc > 16*n+2<<20 {
			t.Errorf("%s: Extract: %d bytes allocated to read %d", c.what, alloc, n)
		}
	}

	// The bound on a member holds as before, and is said as before.
	gz := gzOf(bytes.Repeat([]byte("x"), 5000))
	_, skipped, err := walkAll(t, &Extractor{MaxMemberBytes: 1000}, Kind{LibArchive, "gzip"}, "big.txt.gz", gz, WalkOptions{})
	if err != nil || len(skipped) != 1 || !skipped[0].Limit || skipped[0].Reason != "larger than the bound on a member decompressed (1000 bytes)" {
		t.Errorf("past the bound on a member: %v %+v", err, skipped)
	}
	gz = gzOf(bytes.Repeat([]byte("x"), 1000))
	got, skipped, err := walkAll(t, &Extractor{MaxMemberBytes: 1000}, Kind{LibArchive, "gzip"}, "fits.txt.gz", gz, WalkOptions{})
	if err != nil || len(skipped) != 0 || len(got) != 1 || len(got[0]) != len("fits.txt=")+1000 {
		t.Errorf("at the bound on a member: %v %+v", err, skipped)
	}
}
