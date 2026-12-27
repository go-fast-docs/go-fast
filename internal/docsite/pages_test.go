// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package docsite

import (
	"bytes"
	"context"
	"flag"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

var update = flag.Bool("update", false, "write what the examples give into the pages")

const content = "../../site/content"

// TestExamples runs the examples of every page (see the package's
// documentation). A program whose interpreter is not installed is
// skipped, unless DOCSITE_REQUIRE is set, as it is where the site is
// built.
func TestExamples(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the examples are written for a Unix shell")
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	if out, err := exec.Command("go", "build", "-o", filepath.Join(bin, "gofast"), "github.com/go-fast-docs/go-fast/cmd/gofast").CombinedOutput(); err != nil {
		t.Fatalf("building gofast: %v\n%s", err, out)
	}
	env := append(os.Environ(),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GOFAST_BINARY="+filepath.Join(bin, "gofast"),
		"PYTHONPATH="+filepath.Join(root, "python", "src"),
		"PYTHONDONTWRITEBYTECODE=1")
	checked := 0
	err = filepath.WalkDir(content, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".md" {
			return err
		}
		name, _ := filepath.Rel(content, path)
		t.Run(filepath.ToSlash(name), func(t *testing.T) {
			checked += checkPage(t, path, root, env)
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked == 0 {
		t.Error("no example was checked")
	}
}

// checkPage checks the examples of one page, in a folder of its own, and
// returns how many there were.
func checkPage(t *testing.T, path, root string, env []string) int {
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	all, err := blocks(page)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := WriteSamples(dir); err != nil {
		t.Fatal(err)
	}
	// A workbook encrypted with the password "s3cret", which is not made
	// here: the test file of the command.
	secret, err := os.ReadFile(filepath.Join(root, "cmd", "gofast", "testdata", "encrypted.xlsx"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "encrypted.xlsx"), secret, 0o644); err != nil {
		t.Fatal(err)
	}
	// The npm package is found as it is where npm installed it.
	modules := filepath.Join(dir, "node_modules")
	if err := os.Mkdir(modules, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "npm", "go-fast-docs"), filepath.Join(modules, "go-fast-docs")); err != nil {
		t.Fatal(err)
	}
	type change struct {
		block
		text string
	}
	var changes []change
	compare := func(b block, got string) {
		got = strings.TrimRight(got, "\n") + "\n" // blank lines at the end are not shown
		switch {
		case matches(b.text, got):
		case *update && !strings.Contains("\n"+b.text, "\n...\n"):
			changes = append(changes, change{b, got})
		default:
			t.Errorf("line %d shows\n%s\nand the example gives\n%s", b.line, b.text, got)
		}
	}
	checked := 0
	var given string // by the last program
	ran := false
	for _, b := range all {
		name, value, isValue := strings.Cut(b.attrs["filename"], ": ")
		switch {
		case b.attrs["run"] == "true":
			given, ran = run(t, b, dir, root, env)
			checked++
		case b.attrs["output"] == "true":
			if ran {
				compare(b, given)
			}
		case b.lang == "json" && isValue:
			cmd := exec.Command(filepath.Join(filepath.Dir(gofastOf(env)), "gofast"), append(append([]string{"-quiet"}, strings.Fields(b.attrs["args"])...), name)...)
			cmd.Dir = dir
			doc, err := cmd.Output()
			if err != nil {
				t.Errorf("line %d: %v", b.line, err)
				continue
			}
			v, err := pick(doc, value)
			if err != nil {
				t.Errorf("line %d: %v", b.line, err)
				continue
			}
			got, err := layout(v)
			if err != nil {
				t.Fatal(err)
			}
			compare(b, got)
			checked++
		}
	}
	for i := len(changes) - 1; i >= 0; i-- {
		page = page[:changes[i].start] + changes[i].text + page[changes[i].end:]
	}
	if len(changes) > 0 {
		if err := os.WriteFile(path, []byte(page), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return checked
}

func gofastOf(env []string) string {
	for _, e := range env {
		if v, ok := strings.CutPrefix(e, "GOFAST_BINARY="); ok {
			return v
		}
	}
	return ""
}

// run runs a program of a page and returns what it wrote to standard
// output, and whether it ran.
func run(t *testing.T, b block, dir, root string, env []string) (string, bool) {
	var tool, file string
	switch b.lang {
	case "sh":
		tool, file = "sh", "example.sh"
	case "python":
		tool, file = "python3", "example.py"
	case "js":
		tool, file = "node", "example.mjs"
	case "go":
		tool, file = "go", "example.go"
	default:
		t.Fatalf("line %d: no way to run %s", b.line, b.lang)
	}
	_, err := exec.LookPath(tool)
	if err == nil && b.lang == "sh" && strings.Contains(b.text, "| jq ") {
		_, err = exec.LookPath("jq")
	}
	if err != nil {
		if os.Getenv("DOCSITE_REQUIRE") != "" {
			t.Fatalf("line %d: %v", b.line, err)
		}
		t.Logf("line %d not run: %v", b.line, err)
		return "", false
	}
	program := b.text
	args := []string{file}
	if b.lang == "sh" {
		program = "set -e\n" + program
	}
	if b.lang == "go" {
		// Built in this module, for its dependencies, and run in dir.
		args = []string{"-c", `cd "$1" && go build -o "$2/example" "$2/example.go" && cd "$2" && ./example`, "sh", root, dir}
		tool = "sh"
	}
	if err := os.WriteFile(filepath.Join(dir, file), []byte(program), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Dir, cmd.Env = dir, env
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Errorf("line %d: %v\n%s", b.line, err, stderr.Bytes())
		return "", false
	}
	return stdout.String(), true
}

func TestMatches(t *testing.T) {
	for _, c := range []struct {
		want, got string
		ok        bool
	}{
		{"a\nb\n", "a\nb\n", true},
		{"a\n", "a\nb\n", false},
		{"a\n...\n", "a\nb\nc\n", true},
		{"a\n...\nc\n", "a\nb\nc\n", true},
		{"a\n...\nd\n", "a\nb\nc\n", false},
		{"...\nb\n...\nd\n", "a\nb\nc\nd\n", true},
		{"x\n...\n", "a\nb\n", false},
	} {
		if ok := matches(c.want, c.got); ok != c.ok {
			t.Errorf("matches(%q, %q) = %v", c.want, c.got, ok)
		}
	}
}
