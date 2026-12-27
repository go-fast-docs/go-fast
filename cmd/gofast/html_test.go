// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestHTML: -format html writes a page for one document, one page of all for
// several that go to one output, and with -dir a page for each.
func TestHTML(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in")
	a, b, bad := filepath.Join(in, "a.html"), filepath.Join(in, "b.rtf"), filepath.Join(in, "bad.docx")
	if err := os.Mkdir(in, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, text := range map[string]string{a: `<h1 id="x">One &lt;b&gt;</h1><p><img src="p.png" alt="dot">`, b: `{\rtf1 two\par}`, bad: "PK\x03\x04no", filepath.Join(in, "p.png"): "\x89PNG\r\n\x1a\n"} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	html := func(want int, args ...string) string {
		t.Helper()
		out, errs, status := runCmd(t, "", append([]string{"-quiet", "-format", "html"}, args...)...)
		if status != want {
			t.Fatalf("%v: status %d, %s", args, status, errs)
		}
		return out
	}
	pages := func(name, page string, whole, articles int) {
		t.Helper()
		if strings.Count(page, "<!DOCTYPE html>") != whole || strings.Count(page, "</html>") != whole ||
			strings.Count(page, "<article") != articles || strings.Count(page, "</article>") != articles {
			t.Errorf("%s: not %d pages with %d articles: %q", name, whole, articles, page)
		}
	}
	one := html(0, a)
	if pages("one", one, 1, 0); !strings.Contains(one, "One &lt;b&gt;</h1>") {
		t.Errorf("%q", one)
	}
	pages("several", html(0, a, b), 1, 2)
	pages("one that cannot be read", html(1, a, bad, b), 1, 2)
	pages("fragments", html(0, "-fragment", a, b), 0, 2)

	// To files, each a page, with the pictures that are there linked to.
	out := filepath.Join(dir, "out")
	html(1, "-dir", out, in)
	for _, name := range []string{"a.html.html", "b.rtf.html"} {
		page, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Fatal(err)
		}
		if pages(name, string(page), 1, 0); name[0] == 'a' && !strings.Contains(string(page), `src="../in/p.png"`) {
			t.Errorf("no picture: %s", page)
		}
	}
	all := filepath.Join(dir, "all.html")
	html(0, "-o", all, a, b)
	if page, err := os.ReadFile(all); err != nil {
		t.Error(err)
	} else {
		pages("-o", string(page), 1, 2)
	}
}
