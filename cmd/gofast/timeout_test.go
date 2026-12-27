// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// -timeout: a file that takes longer fails with a line that names it and
// the limit, and writes nothing; the next is read; a member of an archive
// is a file; 0 is no limit.
func TestTimeout(t *testing.T) {
	dir := t.TempDir()
	page, rtf, archive := filepath.Join(dir, "a.html"), filepath.Join(dir, "b.rtf"), filepath.Join(dir, "c.zip")
	for path, text := range map[string]string{page: "<p>one</p>", rtf: `{\rtf1 two\par}`} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeZip(t, archive, [2]string{"in/d.html", "<p>three</p>"}, [2]string{"e.csv", "four,five\n"})
	names := []string{page, rtf, archive + "/in/d.html", archive + "/e.csv"}
	const message = "not read within 1ns, the longest one file may take (-timeout)"
	for _, jobs := range []string{"1", "4"} {
		for _, format := range []string{"json", "markdown", "html", "text"} {
			want := ""
			for _, name := range names {
				want += name + ": " + message + "\n"
			}
			out, errs, code := runCmd(t, "", "-quiet", "-j", jobs, "-timeout", "1ns", "-format", format, page, rtf, archive)
			if out != "" || errs != want || code != 1 {
				t.Errorf("-j %s, %s: status %d\nstandard output %q\nstandard error %q\nwant %q", jobs, format, code, out, errs, want)
			}
			whole, errs, code := runCmd(t, "", "-quiet", "-j", jobs, "-format", format, page, rtf, archive)
			if whole == "" || errs != "" || code != 0 {
				t.Fatalf("%s with the default: status %d, %d bytes, %q", format, code, len(whole), errs)
			}
			if out, errs, code := runCmd(t, "", "-quiet", "-j", jobs, "-timeout", "0", "-format", format, page, rtf, archive); out != whole || errs != "" || code != 0 {
				t.Errorf("%s with no limit: status %d, %q, not the output with the default", format, code, errs)
			}
		}
	}
	// Standard input, and the error of -envelope.
	out, _, code := runCmd(t, "<p>one</p>", "-timeout", "1ns", "-envelope", "-")
	if want := `{"path":"-","error":{"kind":"limit_exceeded","message":"` + message + `"}}` + "\n"; out != want || code != 1 {
		t.Errorf("-envelope: status %d, %q, want %q", code, out, want)
	}
	if out, errs, code := runCmd(t, "", "-timeout", "-1s", page); code != 2 || out != "" || !strings.Contains(errs, "-timeout") {
		t.Errorf("a limit below 0: status %d, %q", code, errs)
	}
}
