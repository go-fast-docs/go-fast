// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofast

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-fast-docs/go-fast/internal/memberclock"
)

// A member that passes the time it may take while it is unpacked is left
// out with the clock's error, and the walk goes on with the next one: in a
// zip, in a tar, in a compressed tar (where the next is reached by
// decompressing the rest of the one left out), in an archive in an
// archive, and for the one file of a gzip. The limits here are none at all
// and an hour, so nothing depends on how fast the machine is: a first
// walk lets every member through, and in the second the clock's limit
// passes at the member named big.
func TestMemberTime(t *testing.T) {
	big := strings.Repeat("one line of the member\n", 200_000)
	members := [][2]string{{"a.txt", "first"}, {"big.txt", big}, {"c.txt", "third"}}
	zipped := func(members [][2]string) []byte {
		var b bytes.Buffer
		w := zip.NewWriter(&b)
		for _, m := range members {
			f, _ := w.Create(m[0])
			io.WriteString(f, m[1])
		}
		w.Close()
		return b.Bytes()
	}
	var tarred bytes.Buffer
	tw := tar.NewWriter(&tarred)
	for _, m := range members {
		tw.WriteHeader(&tar.Header{Name: m[0], Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(m[1]))})
		io.WriteString(tw, m[1])
	}
	tw.Close()
	gz := func(b []byte) []byte {
		var out bytes.Buffer
		w := gzip.NewWriter(&out)
		w.Write(b)
		w.Close()
		return out.Bytes()
	}
	late := errors.New("took too long")
	for _, c := range []struct {
		name string
		data []byte
		kept []string // without big
		big  string
	}{
		{"m.zip", zipped(members), []string{"a.txt", "c.txt"}, "big.txt"},
		{"m.tar.gz", gz(tarred.Bytes()), []string{"a.txt", "c.txt"}, "big.txt"},
		{"n.zip", zipped([][2]string{{"in.tgz", string(gz(tarred.Bytes()))}, {"last.txt", "x"}}), []string{"in.tgz/a.txt", "in.tgz/c.txt", "last.txt"}, "in.tgz/big.txt"},
		{"big.txt.gz", gz([]byte(big)), nil, "big.txt"},
	} {
		for _, pass := range []bool{false, true} {
			// A clock that moves by a millisecond each time it is read.
			var now time.Time
			clock := &memberclock.Clock{Limit: time.Hour, Err: late, Now: func() time.Time { now = now.Add(time.Millisecond); return now }}
			ctx := memberclock.With(t.Context(), clock)
			var got []string
			var left []Skipped
			// The limit passes as big is begun: what it may hold is asked
			// for once its clock runs.
			hold := func(n, own int64) (func(), error) {
				if clock.Limit = time.Hour; pass && n >= int64(len(big))/2 {
					clock.Limit = -1
				}
				return func() {}, nil
			}
			r := bytes.NewReader(c.data)
			if c.name == "big.txt.gz" && pass {
				clock.Limit = -1
				hold = nil
			}
			e := &Extractor{}
			err := e.Walk(ctx, Detect(c.name, "", r, r.Size()), c.name, r, r.Size(), WalkOptions{Hold: hold}, func(m Member) error {
				if m.Path == c.big && clock.Used() <= 0 {
					t.Errorf("%s: unpacking %s took no time", c.name, m.Path)
				}
				got = append(got, m.Path)
				if m.Release != nil {
					m.Release()
				}
				return nil
			}, func(s Skipped) { left = append(left, s) })
			if err != nil {
				t.Errorf("%s: %v", c.name, err)
			}
			if pass {
				if !slices.Equal(got, c.kept) || len(left) != 1 || left[0].Path != c.big || left[0].Err != late || !left[0].Limit {
					t.Errorf("%s: read %q, left out %+v", c.name, got, left)
				}
			} else if len(got) != len(c.kept)+1 || len(left) != 0 {
				t.Errorf("%s, within the limit: read %q, left out %+v", c.name, got, left)
			}
		}
	}
}

// A walk that is stopped ends while it passes over a member of a
// compressed tar, and not at the next one.
func TestWalkStopsPassingOver(t *testing.T) {
	var b bytes.Buffer
	zw := gzip.NewWriter(&b)
	tw := tar.NewWriter(zw)
	tw.WriteHeader(&tar.Header{Name: "a.txt", Typeflag: tar.TypeReg, Mode: 0o644, Size: 1})
	tw.Write([]byte("x"))
	tw.WriteHeader(&tar.Header{Name: "big.txt", Typeflag: tar.TypeReg, Mode: 0o644, Size: 64 << 20})
	zeros := make([]byte, 1<<20)
	for range 64 {
		tw.Write(zeros)
	}
	tw.Close()
	zw.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	e := &Extractor{MaxMemberBytes: 1 << 20, MaxArchiveBytes: 32 << 20}
	r := bytes.NewReader(b.Bytes())
	err := e.Walk(ctx, Detect("a.tar.gz", "", r, r.Size()), "a.tar.gz", r, r.Size(), WalkOptions{}, func(Member) error { return nil },
		func(s Skipped) { cancel() }) // big.txt, larger than a member may be
	if !errors.Is(err, context.Canceled) {
		t.Errorf("the walk went on to the bound on the archive: %v", err)
	}
}
