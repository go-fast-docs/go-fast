package docsite

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	gofast "github.com/go-fast-docs/go-fast"
)

// TestFileTypes holds the table of file types on the home page to what
// Detect does: every extension it names is read, and every extension the
// program knows (the tables of detect.go) is in it.
func TestFileTypes(t *testing.T) {
	root := filepath.Join("..", "..")
	page, err := os.ReadFile(filepath.Join(root, "site", "content", "_index.md"))
	if err != nil {
		t.Fatal(err)
	}
	code, err := os.ReadFile(filepath.Join(root, "detect.go"))
	if err != nil {
		t.Fatal(err)
	}

	shown := map[string]bool{}
	for _, m := range regexp.MustCompile("`(\\.[a-z]+)`").FindAllSubmatch(page, -1) {
		shown[string(m[1])] = true
	}
	// Both tables of detect.go: by extension, and Office 97 to 2003.
	known := map[string]bool{}
	for _, m := range regexp.MustCompile(`"(\.[a-z]+)": *(?:\{Lib|true)`).FindAllSubmatch(code, -1) {
		known[string(m[1])] = true
	}
	if len(shown) < 80 || len(known) < 80 {
		t.Fatalf("%d extensions on the page and %d in detect.go: the tables were not found", len(shown), len(known))
	}
	for ext := range known {
		if !shown[ext] {
			t.Errorf("%s is read, and the home page does not say so", ext)
		}
	}
	for ext := range shown {
		if !known[ext] {
			t.Errorf("the home page names %s, which detect.go does not know", ext)
		}
		if k := gofast.Detect("a"+ext, "", nil, 0); k == (gofast.Kind{}) && !known[ext] {
			t.Errorf("%s goes to no library", ext)
		}
	}
}
