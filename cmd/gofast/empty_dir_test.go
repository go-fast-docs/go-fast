// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDirectoryWithNothingToRead: a directory that stands for no file
// (empty, or holding only files of no known extension, or only symbolic
// links) is said on standard error, with a line under -envelope. It is
// not a failure of reading: the exit status is 0 whether it is the only
// input or stands beside others.
func TestDirectoryWithNothingToRead(t *testing.T) {
	root := t.TempDir()
	empty := filepath.Join(root, "empty")
	os.Mkdir(empty, 0o755)
	other := filepath.Join(root, "other")
	os.MkdirAll(filepath.Join(other, "sub"), 0o755)
	os.WriteFile(filepath.Join(other, "a.bin"), []byte{0, 1, 2}, 0o644)
	os.WriteFile(filepath.Join(other, "sub", "Makefile"), []byte("all:\n"), 0o644)
	full := filepath.Join(root, "full")
	os.Mkdir(full, 0o755)
	os.WriteFile(filepath.Join(full, "a.txt"), []byte("alpha"), 0o644)
	dirs := []string{empty, other}
	links := filepath.Join(root, "links")
	os.Mkdir(links, 0o755)
	linked := false
	if err := os.Symlink(filepath.Join(full, "a.txt"), filepath.Join(links, "l.txt")); err == nil {
		// A link in a directory is not followed, to a file or a directory.
		os.Symlink(full, filepath.Join(links, "d"))
		dirs, linked = append(dirs, links), true
	}

	for _, d := range dirs {
		said := "gofast: no file of a known format in " + d + "\n"
		for _, args := range [][]string{{d}, {"-quiet", d}, {"-dir", filepath.Join(root, "out"), d}} {
			out, errs, status := runCmd(t, "", args...)
			if status != 0 || out != "" || !strings.Contains(errs, said) {
				t.Errorf("%q: status %d, output %q\n%s", args, status, out, errs)
			}
		}
		_, errs, _ := runCmd(t, "", d)
		if !strings.Contains(errs, "gofast: 0 documents, 0 not read, 1 skipped, in ") {
			t.Errorf("summary: %s", errs)
		}
		out, errs, status := runCmd(t, "", "-envelope", "-quiet", d)
		es := envelopes(t, out)
		if status != 0 || len(es) != 1 || es[0].Path != d || es[0].Skipped == nil || *es[0].Skipped != "no file of a known format in "+d {
			t.Errorf("-envelope %s: status %d\n%s\n%s", d, status, out, errs)
		}
		// Beside another input: the same status, the same word, in its turn.
		out, errs, status = runCmd(t, "", "-envelope", "-quiet", full, d, full)
		es = envelopes(t, out)
		if status != 0 || len(es) != 3 || es[0].Document == nil || es[1].Skipped == nil || es[2].Document == nil || !strings.Contains(errs, said) {
			t.Errorf("beside others, %s: status %d\n%s\n%s", d, status, out, errs)
		}
	}
	if linked {
		// Named on the command line, a link is read.
		out, errs, status := runCmd(t, "", "-quiet", "-format", "text", filepath.Join(links, "l.txt"))
		if status != 0 || !strings.Contains(out, "alpha") {
			t.Errorf("a link named on the command line: status %d %q\n%s", status, out, errs)
		}
	}
	// A directory that is missing is still a failure.
	if _, _, status := runCmd(t, "", filepath.Join(root, "missing")); status != 1 {
		t.Errorf("a missing directory: status %d", status)
	}
}
