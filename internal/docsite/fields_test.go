// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package docsite

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// TestFieldsDescribed holds the pages of the document model to the model:
// each JSON field of each type has a row in the tables of the section that
// describes the type, and no row names a field that is not there.
func TestFieldsDescribed(t *testing.T) {
	for _, c := range []struct {
		page, section string
		value         any
	}{
		{"document.md", "Document", gofastcore.Document{}},
		{"document.md", "Source", gofastcore.Source{}},
		{"document.md", "Metadata", gofastcore.Metadata{}},
		{"document.md", "Outline", gofastcore.OutlineItem{}},
		{"document.md", "Parts", gofastcore.Part{}},
		{"document.md", "Children", gofastcore.ChildPlace{}},
		{"blocks.md", "Fields of a block", gofastcore.Block{}},
		{"tables.md", "Fields of a table", gofastcore.Table{}},
		{"tables.md", "Merged cells", gofastcore.Merge{}},
		{"tables.md", "Formulas, values and links", gofastcore.CellDetail{}},
		{"pictures.md", "Fields of a picture", gofastcore.Image{}},
		{"pictures.md", "Crop", gofastcore.ImageCrop{}},
		{"places.md", "Fields of a place", gofastcore.Location{}},
		{"spans.md", "Fields of a span", gofastcore.Span{}},
		{"warnings.md", "Fields of a warning", gofastcore.Warning{}},
	} {
		want := map[string]bool{}
		for f := range reflect.TypeOf(c.value).Fields() {
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			want[name] = true
		}
		got := rows(section(t, c.page, c.section), "| Field |")
		for name := range want {
			if !got[name] {
				t.Errorf("%s, %q: no row for the field %q", c.page, c.section, name)
			}
		}
		for name := range got {
			if !want[name] {
				t.Errorf("%s, %q: a row for %q, which is no field", c.page, c.section, name)
			}
		}
	}
}

// TestValuesDescribed does the same for the values that a field can have,
// where they are a closed set.
func TestValuesDescribed(t *testing.T) {
	var kinds, parts []string
	for k := gofastcore.Kind(0); k < 255; k++ {
		if k.Valid() {
			kinds = append(kinds, k.String())
		}
		if p := gofastcore.PartKind(k); p.Valid() {
			parts = append(parts, p.String())
		}
	}
	for _, c := range []struct {
		page, section, header string
		values                []string
	}{
		{"blocks.md", "Kinds", "| `kind` |", kinds},
		{"document.md", "Parts", "| `kind` |", parts},
		{"hidden.md", "Stored: `attrs.stored`", "| `attrs.stored` |", gofastcore.StoredKindNames()},
		{"blocks.md", "Kinds", "| `attrs.type` |", []string{
			gofastcore.NoteComment, gofastcore.NoteDeletion, gofastcore.NoteSpeaker, gofastcore.NoteField,
			gofastcore.NoteChoices, gofastcore.NoteAttribute, gofastcore.NoteHeaders, gofastcore.NoteMIMEPreamble,
			gofastcore.NoteMIMEEpilogue, gofastcore.NotePictureText,
		}},
	} {
		got := rows(section(t, c.page, c.section), c.header)
		for _, v := range c.values {
			if !got[v] {
				t.Errorf("%s: no row for %q under %s", c.page, v, c.header)
			}
			delete(got, v)
		}
		for v := range got {
			t.Errorf("%s: a row for %q under %s, which is no value", c.page, v, c.header)
		}
	}
	for _, c := range []struct{ page, value string }{
		{"warnings.md", gofastcore.SeverityInfo.String()}, {"warnings.md", gofastcore.SeverityWarning.String()},
		{"warnings.md", gofastcore.SeverityError.String()}, {"hidden.md", gofastcore.DisplayHidden.String()},
		{"hidden.md", gofastcore.DisplayNoInk.String()}, {"_index.md", gofastcore.SchemaVersion},
	} {
		if !strings.Contains(read(t, c.page), "`"+c.value+"`") {
			t.Errorf("%s does not name `%s`", c.page, c.value)
		}
	}
}

func read(t *testing.T, page string) string {
	b, err := os.ReadFile(filepath.Join(content, "model", page))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// section returns what stands under a heading of level 2 of a page.
func section(t *testing.T, page, title string) string {
	_, rest, ok := strings.Cut(read(t, page), "\n## "+title+"\n")
	if !ok {
		t.Fatalf("%s has no section %q", page, title)
	}
	rest, _, _ = strings.Cut(rest, "\n## ")
	return rest
}

var codeRE = regexp.MustCompile("`([a-z_]+)`")

// rows returns the names, in code, in the first column of the tables of a
// text whose head begins so.
func rows(text, head string) map[string]bool {
	names := map[string]bool{}
	table, in := false, false
	for line := range strings.Lines(text) {
		switch {
		case !strings.HasPrefix(line, "|"):
			table, in = false, false
		case !table: // the first line of one
			table, in = true, strings.HasPrefix(line, head)
		case in:
			first, _, _ := strings.Cut(line[1:], "|")
			for _, m := range codeRE.FindAllStringSubmatch(first, -1) {
				names[m[1]] = true
			}
		}
	}
	return names
}
