package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// helpDiffers are the flags this command shares with a library's command
// and describes in other words, with the libraries that differ and why.
// Every other shared flag has the same help, word for word.
var helpDiffers = map[string]struct {
	libraries []string
	why       string
}{
	"cells":             {[]string{"msbin", "ooxml"}, "they read the cells of workbooks; go-fast-odf's word, spreadsheet, covers those and OpenDocument's"},
	"charset":           {[]string{"email", "html", "xml"}, "another thing: theirs is for every input, or for text whose set is recognised too; this one is used only where none is declared or recognised, and its help says so"},
	"format":            {[]string{"pdf"}, "gofastpdf's own words for the same thing; these are those of the seven other commands"},
	"images":            {[]string{"email", "html", "pdf"}, "go-fast-email's and -html's add what holds for their formats alone; gofastpdf has its own words for the same thing"},
	"max-decoded-bytes": {[]string{"email", "html", "msbin", "odf", "ooxml", "pdf", "rtf", "xml"}, "each library counts what its own format expands and has a default of its own"},
	"max-depth":         {[]string{"html"}, "another thing: how deeply elements nest; the help says so"},
	"max-input-bytes":   {[]string{"html", "xml"}, "each library has a default of its own, and here the flag bounds archive members, standard input and pipes too"},
	"o":                 {[]string{"pdf"}, "gofastpdf's own words for the same thing; these are those of the seven other commands"},
	"password":          {[]string{"email", "pdf"}, "a message is not encrypted with a password, only files in it; gofastpdf has its own words for the same thing"},
	"quiet":             {[]string{"email", "html", "msbin", "odf", "ooxml", "pdf", "rtf", "xml"}, "only this command skips archive members and names a directory with nothing to read"},
	"spans":             {[]string{"email", "pdf"}, "they add what holds for their formats alone"},
	"timeout":           {[]string{"email", "html", "msbin", "odf", "ooxml", "pdf", "rtf", "xml"}, "the same sentence, and after it what a file is in an archive, which only this command opens"},
}

// TestSharedFlagHelp: the flags this command shares with the libraries'
// commands, at the versions go.mod requires, are described in the same
// words, but for those of helpDiffers. The flags for the renderers and
// -key are go-fast-core's own in every command.
func TestSharedFlagHelp(t *testing.T) {
	own := flagHelp(t, ".")
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Path}} {{.Dir}}", "all").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	differ := map[string][]string{}
	compared := 0
	for line := range strings.Lines(string(out)) {
		module, dir, _ := strings.Cut(strings.TrimSpace(line), " ")
		library, ok := strings.CutPrefix(module, "github.com/go-fast-docs/go-fast-")
		if !ok || library == "core" {
			continue
		}
		compared++
		for name, help := range flagHelp(t, filepath.Join(dir, "cmd", "gofast"+library)) {
			mine, shared := own[name]
			if !shared || mine == help {
				continue
			}
			differ[name] = append(differ[name], library)
			if !slices.Contains(helpDiffers[name].libraries, library) {
				t.Errorf("-%s: %q\ngofast%s: %q", name, mine, library, help)
			}
		}
	}
	if compared != 8 {
		t.Errorf("%d libraries compared, want 8", compared)
	}
	for name, d := range helpDiffers {
		slices.Sort(differ[name])
		if !slices.Equal(differ[name], d.libraries) {
			t.Errorf("-%s differs from the help of %v, not %v: correct helpDiffers", name, differ[name], d.libraries)
		}
	}
	// The sentence of -timeout is every command's; more follows it here.
	if !strings.HasPrefix(own["timeout"], timeoutHelp) {
		t.Errorf("-timeout: %q", own["timeout"])
	}
	for name, want := range map[string]string{
		"max-decoded-bytes": "decompressed bytes read from a file and the files embedded in it",
		"max-input-bytes":   "size of a file read",
		"max-depth":         "The -max-depth of gofasthtml is another thing",
		"charset":           "the -charset of gofasthtml and gofastxml is another thing",
	} {
		if !strings.Contains(own[name], want) {
			t.Errorf("-%s: %q\nwant: %q", name, own[name], want)
		}
	}
}

// flagHelp reads the help of each flag a command defines from its source.
func flagHelp(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	consts := map[string]ast.Expr{}
	var files []*ast.File
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, e.Name()), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
		ast.Inspect(f, func(n ast.Node) bool {
			if s, ok := n.(*ast.ValueSpec); ok && len(s.Names) == len(s.Values) {
				for i, name := range s.Names {
					consts[name.Name] = s.Values[i]
				}
			}
			return true
		})
	}
	var text func(e ast.Expr) (string, error)
	text = func(e ast.Expr) (string, error) {
		switch e := e.(type) {
		case *ast.BasicLit:
			return strconv.Unquote(e.Value)
		case *ast.BinaryExpr:
			x, err := text(e.X)
			if err != nil {
				return "", err
			}
			y, err := text(e.Y)
			return x + y, err
		case *ast.Ident:
			if v, ok := consts[e.Name]; ok {
				return text(v)
			}
		}
		return "", fmt.Errorf("%T is not a string this test reads", e)
	}
	help := map[string]string{}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			method, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if x, ok := method.X.(*ast.Ident); !ok || x.Name != "flags" {
				return true
			}
			at := 0 // the argument that is the name; the help is the last
			switch method.Sel.Name {
			case "Bool", "Duration", "Float64", "Int", "Int64", "String", "Uint", "Uint64":
			case "Var", "Func", "BoolFunc":
				if method.Sel.Name == "Var" {
					at = 1
				}
			default:
				return true
			}
			name, err := text(call.Args[at])
			if err != nil {
				t.Fatalf("%s: a flag's name: %v", dir, err)
			}
			if help[name], err = text(call.Args[len(call.Args)-1]); err != nil {
				t.Fatalf("%s: the help of -%s: %v", dir, name, err)
			}
			return true
		})
	}
	if len(help) < 5 {
		t.Fatalf("%s: %d flags found", dir, len(help))
	}
	return help
}
