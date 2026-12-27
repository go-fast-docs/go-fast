// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/go-fast-docs/go-fast"
	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// One file alone is read with the processors its library can use
// (Options.Workers 0), and several, the members of an archive, a mailbox
// and whatever -j above 1 is given for with one worker each.
func TestOneFileWorkers(t *testing.T) {
	var mu sync.Mutex
	var workers []int
	old := extractKind
	extractKind = func(e *gofast.Extractor, ctx context.Context, k gofast.Kind, name string, r io.ReaderAt, size int64, o *gofastcore.Options) (*gofastcore.Document, error) {
		mu.Lock()
		workers = append(workers, o.Workers)
		mu.Unlock()
		return old(e, ctx, k, name, r, size, o)
	}
	t.Cleanup(func() { extractKind = old })

	const message = "From: a@example.com\nTo: b@example.com\nSubject: s\n\nhello\n"
	const mbox = "From a@example.com Mon Jan  1 00:00:00 2024\n" + message
	dir, full := t.TempDir(), t.TempDir()
	write := func(p, text string) string {
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	page := write(filepath.Join(dir, "a.html"), "<p>one</p>")
	write(filepath.Join(dir, "lock.unknown"), "not read")
	write(filepath.Join(full, "a.html"), "<p>one</p>")
	write(filepath.Join(full, "b.html"), "<p>two</p>")
	other := t.TempDir()
	mail := write(filepath.Join(other, "m.eml"), message)
	box := write(filepath.Join(other, "m.mbox"), mbox)
	saved := write(filepath.Join(other, "saved.eml"), mbox)
	archive := filepath.Join(other, "c.zip")
	writeZip(t, archive, [2]string{"d.html", "<p>three</p>"})

	for _, c := range []struct {
		name, stdin string
		args        []string
		want        []int
		status      int
	}{
		{"one file", "", []string{page}, []int{0}, 0},
		{"a message", "", []string{mail}, []int{0}, 0},
		{"standard input", "<p>one</p>", []string{"-"}, []int{0}, 0},
		{"a directory of one file", "", []string{dir}, []int{0}, 0},
		{"one file into -dir", "", []string{"-dir", t.TempDir(), page}, []int{0}, 0},
		{"one file and one that is missing", "", []string{page, filepath.Join(dir, "none.html")}, []int{0}, 1},
		{"the same, -envelope", "", []string{"-envelope", page, filepath.Join(dir, "none.html")}, []int{0}, 1},
		{"one file, -j 1", "", []string{"-j", "1", page}, []int{0}, 0},
		{"one file, -j 4", "", []string{"-j", "4", page}, []int{1}, 0},
		{"two files", "", []string{page, mail}, []int{1, 1}, 0},
		{"a file and standard input", "<p>one</p>", []string{page, "-"}, []int{1, 1}, 0},
		{"a directory of two files", "", []string{full}, []int{1, 1}, 0},
		{"an archive of one file", "", []string{archive}, []int{1}, 0},
		{"a mailbox", "", []string{box}, []int{1}, 0},
		{"a mailbox on standard input", mbox, []string{"-"}, []int{1}, 0},
		{"a mailbox named as a message", "", []string{saved}, []int{1}, 0},
	} {
		workers = nil
		if runtime.NumCPU() == 1 && !slices.Contains(c.args, "-j") {
			clear(c.want) // one file at a time is the default there
		}
		out, errs, status := runCmd(t, c.stdin, c.args...)
		if !slices.Equal(workers, c.want) || status != c.status {
			t.Errorf("%s: read with workers %v, status %d; want %v and %d\n%s%s", c.name, workers, status, c.want, c.status, strings.TrimSpace(errs), out)
		}
	}
}
