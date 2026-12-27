// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Pictures saved to files: every link of the Markdown leads to its file,
// from wherever the document is, and one picture has one file.
func TestPicturesAsFiles(t *testing.T) {
	const gif = "R0lGODlhAQABAAAAACH5BAEAAAAALAAAAAABAAEAAAIBRAA7"
	dir := t.TempDir()
	in := filepath.Join(dir, "in", "sub")
	if err := os.MkdirAll(in, 0o777); err != nil {
		t.Fatal(err)
	}
	page := []byte(`<p><b>gras</b><img alt="un point" src="data:image/gif;base64,` + gif + `"></p>`)
	for _, name := range []string{filepath.Join(in, "a.html"), filepath.Join(dir, "in", "b.html")} {
		if err := os.WriteFile(name, page, 0o666); err != nil {
			t.Fatal(err)
		}
	}
	link := regexp.MustCompile(`!\[un point\]\((\S+)\)`)
	check := func(md string) {
		t.Helper()
		b, err := os.ReadFile(md)
		if err != nil {
			t.Fatal(err)
		}
		m := link.FindSubmatch(b)
		if m == nil || !bytes.Contains(b, []byte("**gras**")) {
			t.Fatalf("%s:\n%s", md, b)
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(md), filepath.FromSlash(string(m[1])))); err != nil {
			t.Error(err)
		}
	}
	do := func(want int, args ...string) string {
		t.Helper()
		var out, errs bytes.Buffer
		if got := run(context.Background(), args, strings.NewReader(""), &out, &errs); got != want {
			t.Fatalf("%v: status %d: %s", args, got, errs.String())
		}
		return out.String()
	}
	tree := filepath.Join(dir, "tree")
	do(0, "-format", "markdown", "-images", "files", "-dir", tree, filepath.Join(dir, "in"))
	check(filepath.Join(tree, "sub", "a.html.md"))
	check(filepath.Join(tree, "b.html.md"))
	if es, _ := os.ReadDir(filepath.Join(tree, "images")); len(es) != 1 {
		t.Errorf("%d files of one picture", len(es))
	}
	md := filepath.Join(dir, "out.md")
	do(0, "-format", "markdown", "-images", "files", "-o", md, filepath.Join(in, "a.html"))
	check(md)
	do(2, "-format", "markdown", "-images", "files", filepath.Join(in, "a.html"))
	js := do(0, "-images-dir", filepath.Join(dir, "p"), filepath.Join(in, "a.html"))
	if !strings.Contains(js, `"src":`) || strings.Contains(js, `"data":`) {
		t.Error(js)
	}

	// Nothing saved: no link to nothing. The options for the text of before.
	for _, c := range []struct{ arg, want string }{
		{"-images=meta", "**gras**\n\n<!-- image -->\nun point\n\n"},
		{"-emphasis=false", "gras\n\n<!-- image -->\nun point\n\n"},
		{"-spans=false", "gras\n\n<!-- image -->\nun point\n\n"},
	} {
		if got := do(0, "-format", "markdown", c.arg, filepath.Join(in, "a.html")); got != c.want {
			t.Errorf("%s: %q, want %q", c.arg, got, c.want)
		}
	}
	// JSON has spans only when asked.
	if js := do(0, filepath.Join(in, "a.html")); strings.Contains(js, `"spans":`) {
		t.Error("JSON has spans without -spans")
	}
}

// A document whose pictures cannot be saved fails by itself and is not
// written; the folder is not made for one that has none.
func TestPictureThatCannotBeSaved(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"a.html": `<p>a</p><img src="data:image/gif;base64,R0lGODlhAQABAAAAACH5BAEAAAAALAAAAAABAAEAAAIBRAA7">`,
		"b.html": "<p>b</p>",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	// No directory can be made below a file.
	var out, errs bytes.Buffer
	args := []string{"-format", "markdown", "-images-dir", filepath.Join(dir, "pics"), filepath.Join(dir, "b.html")}
	if got := run(context.Background(), args, nil, &out, &errs); got != 0 || out.String() != "b\n\n" {
		t.Fatalf("status %d, %q, %s", got, out.String(), errs.String())
	}
	if _, err := os.Lstat(filepath.Join(dir, "pics")); err == nil {
		t.Error("a folder was made for no picture")
	}
	if err := os.Symlink(filepath.Join(dir, "gone", "away"), filepath.Join(dir, "pics")); err != nil {
		t.Skip("no symbolic links here:", err)
	}
	out.Reset()
	errs.Reset()
	args = []string{"-j", "1", "-format", "markdown", "-images-dir", filepath.Join(dir, "pics"), filepath.Join(dir, "a.html"), filepath.Join(dir, "b.html")}
	if got := run(context.Background(), args, nil, &out, &errs); got != 1 || strings.Contains(out.String(), "image") || !strings.Contains(out.String(), "b\n") || !strings.Contains(errs.String(), "a picture cannot be saved") {
		t.Errorf("status %d, %q, %s", got, out.String(), errs.String())
	}
}

// The HTML of an Outlook message shows a picture attached to the message,
// also where the message holds its HTML within an RTF body.
func TestPictureInOutlookMessage(t *testing.T) {
	for _, name := range []string{"picture-html.msg", "picture-rtf.msg"} {
		var out, errs bytes.Buffer
		dir := t.TempDir()
		args := []string{"-format", "markdown", "-images-dir", dir, filepath.Join("testdata", name)}
		if got := run(context.Background(), args, nil, &out, &errs); got != 0 {
			t.Fatalf("%s: status %d, %s", name, got, errs.String())
		}
		files, err := os.ReadDir(dir)
		if err != nil || len(files) != 1 || filepath.Ext(files[0].Name()) != ".gif" {
			t.Fatalf("%s: files %v, %v", name, files, err)
		}
		// The attached picture, then the one the HTML shows.
		if md := out.String(); strings.Count(md, "/"+files[0].Name()+")") != 2 || !strings.Contains(md, "![the logo](") {
			t.Errorf("%s: %s", name, md)
		}
	}
}

// A picture beside a page is a link from wherever the Markdown is; one that
// is not there, or that is not below the page's folder, is none, and
// neither is any of a page that has no folder.
func TestPicturesBesidePage(t *testing.T) {
	dir := t.TempDir()
	site := filepath.Join(dir, "in", "site")
	if err := os.MkdirAll(filepath.Join(site, "img"), 0o777); err != nil {
		t.Fatal(err)
	}
	const body = `<img alt=1 src="img/a%20b.png?v=1"><img alt=2 src=gone.png><img alt=3 src=../hors.png><img alt=4 src=/img/a.png><img alt=5 src=//h.example/a.png>`
	const mail = "From: a@example.org\r\nSubject: s\r\nMIME-Version: 1.0\r\nContent-Type: text/html\r\n\r\n" + body
	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	for _, name := range []string{"page.html", "img/a b.png"} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(w, body)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"in/site/page.html": body, "in/site/mail.eml": mail, "in/site/site.zip": archive.String(),
		"in/site/img/a b.png": "x", "in/hors.png": "x",
	} {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(text), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	do := func(stdin string, args ...string) string {
		t.Helper()
		var out, errs bytes.Buffer
		if got := run(context.Background(), args, strings.NewReader(stdin), &out, &errs); got != 0 {
			t.Fatalf("%v: status %d: %s", args, got, errs.String())
		}
		return out.String()
	}
	links := func(md string) string {
		t.Helper()
		if !strings.Contains(md, "![5](https://h.example/a.png)") {
			t.Errorf("the picture of the web is no link: %s", md)
		}
		for _, no := range []string{"![2]", "![3]", "![4]"} {
			if strings.Contains(md, no) {
				t.Errorf("%s is a link: %s", no, md)
			}
		}
		_, after, _ := strings.Cut(md, "![1](")
		link, _, _ := strings.Cut(after, ")")
		return link
	}
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	page := filepath.Join("in", "site", "page.html")
	const here = "in/site/img/a%20b.png"
	for _, args := range [][]string{{page}, {"-images=data", page}, {"-images-dir=p", page}} {
		if got := links(do("", append([]string{"-format=markdown"}, args...)...)); got != here {
			t.Errorf("%v: %q", args, got)
		}
	}
	if got := links(do("", "-format=markdown", "-envelope", page)); got != here {
		t.Errorf("-envelope: %q", got)
	}
	if err := os.Mkdir("md", 0o777); err != nil {
		t.Fatal(err)
	}
	do("", "-format=markdown", "-o", filepath.Join("md", "p.md"), page)
	if got := links(read(filepath.Join("md", "p.md"))); got != "../"+here {
		t.Errorf("-o: %q", got)
	}
	do("", "-quiet", "-format=markdown", "-dir", "tree", "in")
	if got := links(read(filepath.Join("tree", "site", "page.html.md"))); got != "../../"+here {
		t.Errorf("-dir: %q", got)
	}
	// None where the page has no folder.
	for what, md := range map[string]string{
		"standard input": do(body, "-format=markdown", "-"),
		"a message":      do("", "-format=markdown", filepath.Join("in", "site", "mail.eml")),
		"an archive":     do("", "-quiet", "-format=markdown", filepath.Join("in", "site", "site.zip")),
	} {
		if got := links(md); got != "" {
			t.Errorf("%s: %q", what, got)
		}
	}
	if js := do("", page); !strings.Contains(js, `"img/a%20b.png?v=1"`) || strings.Count(js, `"src":`) != 1 {
		t.Errorf("JSON: %s", js)
	}
}
