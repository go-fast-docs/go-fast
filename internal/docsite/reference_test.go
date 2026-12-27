// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package docsite

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	gofastemail "github.com/go-fast-docs/go-fast-email"
	gofasthtml "github.com/go-fast-docs/go-fast-html"
	gofastmsbin "github.com/go-fast-docs/go-fast-msbin"
	gofastodf "github.com/go-fast-docs/go-fast-odf"
	gofastooxml "github.com/go-fast-docs/go-fast-ooxml"
	gofastpdf "github.com/go-fast-docs/go-fast-pdf"
	gofastrtf "github.com/go-fast-docs/go-fast-rtf"
	gofastxml "github.com/go-fast-docs/go-fast-xml"
)

// reference returns a page of the site's reference.
func reference(t *testing.T, name string) string {
	b, err := os.ReadFile(filepath.Join("..", "..", "site", "content", "reference", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// firstCells returns what stands in code in the first cell of the rows of
// a page's tables.
func firstCells(page string) map[string]bool {
	out := map[string]bool{}
	for line := range strings.Lines(page) {
		cell, _, ok := strings.Cut(strings.TrimPrefix(line, "| "), " |")
		if !ok || !strings.HasPrefix(line, "| `") {
			continue
		}
		for _, m := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(cell, -1) {
			out[m[1]] = true
		}
	}
	return out
}

// same reports what is in one of two sets and not in the other.
func same(t *testing.T, what string, shown, real map[string]bool) {
	if len(real) == 0 {
		t.Fatalf("%s: none found in the code", what)
	}
	for k := range real {
		if !shown[k] {
			t.Errorf("%s: %s is missing from the page", what, k)
		}
	}
	for k := range shown {
		if !real[k] {
			t.Errorf("%s: the page has %s, which does not exist", what, k)
		}
	}
}

// TestOptions holds the page of options to the command's own list.
func TestOptions(t *testing.T) {
	cmd := exec.Command("go", "run", "./cmd/gofast", "-h")
	cmd.Dir = filepath.Join("..", "..")
	help, _ := cmd.CombinedOutput() // -h may end with a status of its own
	flags := map[string]bool{"-h": true}
	for _, m := range regexp.MustCompile(`(?m)^  (-[a-z-]+)`).FindAllSubmatch(help, -1) {
		flags[string(m[1])] = true
	}
	if len(flags) < 30 {
		t.Fatalf("%d options in the output of gofast -h:\n%s", len(flags), help)
	}
	same(t, "option", firstCells(reference(t, "options.md")), flags)
}

// TestWarningCodes holds the page of warnings to the codes that the
// libraries declare.
func TestWarningCodes(t *testing.T) {
	list := exec.Command("go", "list", "-m", "-f", "{{.Path}} {{.Dir}}", "all")
	list.Dir = filepath.Join("..", "..")
	out, err := list.Output()
	if err != nil {
		t.Fatal(err)
	}
	// A constant named Warn..., and those of go-fast-ooxml's package warn.
	named := regexp.MustCompile(`(?m)^\s*(?:const )?Warn\w+\s*=\s*"([a-z0-9]+\.[a-z0-9_]+)"`)
	inWarn := regexp.MustCompile(`(?m)^\s*\w+\s*=\s*"([a-z0-9]+\.[a-z0-9_]+)"`)
	codes := map[string]bool{}
	modules := 0
	for line := range strings.Lines(string(out)) {
		path, dir, _ := strings.Cut(strings.TrimSpace(line), " ")
		if !strings.HasPrefix(path, "github.com/go-fast-docs/go-fast-") {
			continue
		}
		modules++
		err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || filepath.Ext(p) != ".go" || strings.HasSuffix(p, "_test.go") {
				return err
			}
			src, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			re := named
			if filepath.Base(filepath.Dir(p)) == "warn" {
				re = inWarn
			}
			for _, m := range re.FindAllSubmatch(src, -1) {
				codes[string(m[1])] = true
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if modules != 9 {
		t.Fatalf("%d libraries, want 9:\n%s", modules, out)
	}
	shown := firstCells(reference(t, "warnings.md"))
	delete(shown, "code") // the heading of the column
	same(t, "warning", shown, codes)
}

// TestDefaultLimits holds the table of limits by format to the constants
// of the libraries.
func TestDefaultLimits(t *testing.T) {
	size := func(n int64) string {
		if n%(1<<30) == 0 {
			return fmt.Sprintf("%d GiB", n>>30)
		}
		return fmt.Sprintf("%d MiB", n>>20)
	}
	page := reference(t, "limits.md")
	for _, l := range []struct {
		files          string
		input, decoded int64
	}{
		{"PDF, XPS", gofastpdf.DefaultMaxInputBytes, gofastpdf.DefaultMaxDecodedBytes},
		{"Word, Excel, PowerPoint, Visio, 2007 and later", gofastooxml.DefaultMaxInputBytes, gofastooxml.DefaultMaxDecodedBytes},
		{"Word, Excel, PowerPoint, before 2007", gofastmsbin.DefaultMaxInputBytes, gofastmsbin.DefaultMaxDecodedBytes},
		{"OpenDocument", gofastodf.DefaultMaxInputBytes, gofastodf.DefaultMaxDecodedBytes},
		{"RTF", gofastrtf.DefaultMaxInputBytes, gofastrtf.DefaultMaxDecodedBytes},
		{"Mail", gofastemail.DefaultMaxInputBytes, gofastemail.DefaultMaxDecodedBytes},
		{"HTML, Markdown, text, EPUB, CSV, JSON and YAML", gofasthtml.DefaultMaxInputBytes, gofasthtml.DefaultMaxDecodedBytes},
		{"XML", gofastxml.DefaultMaxInputBytes, gofastxml.DefaultMaxDecodedBytes},
	} {
		row := fmt.Sprintf("| %s | %s | %s |", l.files, size(l.input), size(l.decoded))
		if !strings.Contains(page, row) {
			t.Errorf("limits.md has no row %q", row)
		}
	}
}

// TestErrorNames holds the names of the errors to the packages.
func TestErrorNames(t *testing.T) {
	read := func(path ...string) string {
		b, err := os.ReadFile(filepath.Join(append([]string{"..", ".."}, path...)...))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	find := func(src, re string) []string {
		var out []string
		for _, m := range regexp.MustCompile(re).FindAllStringSubmatch(src, -1) {
			out = append(out, m[1])
		}
		return out
	}
	py := find(read("python", "src", "gofast", "__init__.py"), `(?m)^class (\w+)\(ExtractError`)
	js := find(read("npm", "go-fast-docs", "index.d.ts"), `export class (\w+) extends ExtractError`)
	if len(py) != 7 || len(js) != 7 {
		t.Fatalf("errors of the packages: %q, %q", py, js)
	}
	errs, pyPage, jsPage := reference(t, "errors.md"), reference(t, "python.md"), reference(t, "nodejs.md")
	for _, name := range slices.Concat(py, js) {
		page := pyPage
		if strings.HasSuffix(name, "Error") {
			page = jsPage
		}
		if !strings.Contains(errs, "`"+name+"`") || !strings.Contains(page, "`"+name+"`") {
			t.Errorf("%s is missing from errors.md or from the page of its package", name)
		}
	}
}
