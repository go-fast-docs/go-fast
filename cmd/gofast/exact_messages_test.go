// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSameNameUnderDir: two documents whose files under -dir would have
// the same name (one file name under two directories given) are both
// written, the second with "~2", and the note says the names are the
// same; it said they were the same "but for case".
func TestSameNameUnderDir(t *testing.T) {
	in, out := t.TempDir(), t.TempDir()
	for _, d := range []string{"d1", "d2"} {
		os.Mkdir(filepath.Join(in, d), 0o755)
		os.WriteFile(filepath.Join(in, d, "x.txt"), []byte("text of "+d), 0o644)
	}
	_, errs, status := runCmd(t, "", "-quiet", "-dir", out, filepath.Join(in, "d1"), filepath.Join(in, "d2"))
	second := filepath.Join(out, "x.txt~2.json")
	want := filepath.Join(in, "d2", "x.txt") + ": written to " + second + ", as another document's file has the same name\n"
	if status != 0 || errs != want {
		t.Errorf("status %d\n got %q\nwant %q", status, errs, want)
	}
	for _, p := range []string{filepath.Join(out, "x.txt.json"), second} {
		if _, err := os.Stat(p); err != nil {
			t.Error(err)
		}
	}
}

// TestLongNameUnderDir: a member whose name is longer than a file's may
// be (a zip allows 65,535 bytes) is written under a shortened name, and
// said so once it is written; it was lost with "file name too long". Two
// long names with one start stay two files.
func TestLongNameUnderDir(t *testing.T) {
	in, out := t.TempDir(), t.TempDir()
	long := strings.Repeat("a", 300)
	p := filepath.Join(in, "long.zip")
	writeZip(t, p, [2]string{long + "1.txt", "one"}, [2]string{long + "2.txt", "two"}, [2]string{strings.Repeat("é", 150) + "/short.txt", "three"})
	_, errs, status := runCmd(t, "", "-quiet", "-dir", out, p)
	if status != 0 || strings.Count(errs, ": written to ") != 3 || strings.Count(errs, "its name is longer than a file's may be") != 3 {
		t.Errorf("status %d\n%s", status, errs)
	}
	entries, _ := os.ReadDir(filepath.Join(out, "long.zip"))
	files := 0
	for _, e := range entries {
		if len(e.Name()) > 255 {
			t.Errorf("a name of %d bytes", len(e.Name()))
		}
		if e.IsDir() {
			if sub, _ := os.ReadDir(filepath.Join(out, "long.zip", e.Name())); len(sub) != 1 || sub[0].Name() != "short.txt.json" {
				t.Errorf("under the long directory: %v", sub)
			}
			continue
		}
		files++
		if !strings.HasPrefix(e.Name(), strings.Repeat("a", 191)+"~") || !strings.HasSuffix(e.Name(), ".json") {
			t.Errorf("file %q", e.Name())
		}
	}
	if files != 2 || len(entries) != 3 {
		t.Errorf("%d files, %d entries: %s", files, len(entries), errs)
	}
	// Names that fit are as they were.
	if got, err := outputPath(out, strings.Repeat("b", 200)+"/c.txt", ".json"); err != nil || got != filepath.Join(out, strings.Repeat("b", 200), "c.txt.json") {
		t.Errorf("a name of 200 bytes: %q %v", got, err)
	}
}

// TestOutputFileCannotBeCreated: -o in a directory that does not exist
// ends the run before an input is read; every input was read first.
func TestOutputFileCannotBeCreated(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.docx")
	os.WriteFile(bad, []byte("not a zip"), 0o644)
	stdout, errs, status := runCmd(t, "", "-o", filepath.Join(dir, "nodir", "out.json"), bad)
	if status != 1 || stdout != "" || !strings.HasPrefix(errs, "gofast: writing: ") || strings.Contains(errs, "bad.docx: ") || strings.Count(errs, "\n") != 1 {
		t.Errorf("status %d: %q", status, errs)
	}
}

// TestMemoryBoundHelp: the help of -max-memory-bytes says that -1 means
// no limit, as the help of the other bounds does.
func TestMemoryBoundHelp(t *testing.T) {
	_, help, _ := runCmd(t, "", "-h")
	i := strings.Index(help, "  -max-memory-bytes ")
	if i < 0 {
		t.Fatal("no -max-memory-bytes in the help")
	}
	text, _, _ := strings.Cut(help[i+1:], "\n  -")
	if !strings.Contains(text, "-1: no limit") {
		t.Errorf("help: %s", text)
	}
	// And it is so: with no bound a member is read.
	p := filepath.Join(t.TempDir(), "a.zip")
	writeZip(t, p, [2]string{"a.txt", "alpha"})
	if out, errs, status := runCmd(t, "", "-quiet", "-max-memory-bytes", "-1", p); status != 0 || len(docs(t, out)) != 1 {
		t.Errorf("-max-memory-bytes -1: status %d %s", status, errs)
	}
}
