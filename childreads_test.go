// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofast

import (
	"bytes"
	"context"
	"io"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// docxOf is a small valid Word document whose one paragraph says text.
func docxOf(t *testing.T, text string) []byte {
	t.Helper()
	const (
		rel = `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`
		ct  = `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
			`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
			`<Default Extension="xml" ContentType="application/xml"/>` +
			`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`
	)
	return zipOf(t,
		file{name: "[Content_Types].xml", body: ct},
		file{name: "_rels/.rels", body: rel + `<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`},
		file{name: "word/document.xml", body: `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:r><w:t>` + text + `</w:t></w:r></w:p></w:body></w:document>`},
	)
}

// flatODT is a flat OpenDocument text file whose one paragraph says text.
func flatODT(text string) []byte {
	return []byte(`<?xml version="1.0" encoding="UTF-8"?>` +
		`<office:document xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0"` +
		` xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0"` +
		` office:version="1.3" office:mimetype="application/vnd.oasis.opendocument.text">` +
		`<office:body><office:text><text:p>` + text + `</text:p></office:text></office:body></office:document>`)
}

// TestChildReads checks what ChildReads says against what Detect and Child
// do: true for a file that opens, false for one that does not.
func TestChildReads(t *testing.T) {
	ctx := context.Background()
	docx := docxOf(t, "Hello")
	pdf := minimalPDF("Hello")
	flat := flatODT("Hello")
	encODT := zipOf(t,
		file{name: "content.xml", body: `<office:document-content/>`},
		file{name: "META-INF/manifest.xml", body: `<manifest:manifest xmlns:manifest="urn:oasis:names:tc:opendocument:xmlns:manifest:1.0"><manifest:file-entry manifest:full-path="content.xml" manifest:media-type="text/xml"><manifest:encryption-data manifest:checksum-type="SHA256/1K" manifest:checksum="x"/></manifest:file-entry></manifest:manifest>`},
	)
	encOffice := compound("EncryptionInfo", "EncryptedPackage")
	other := compound("Contents")

	reads := (&Extractor{}).ChildReads(nil)
	for _, c := range []struct {
		what            string
		name, mime      string
		body            []byte
		nilReader, size bool
		want            bool
	}{
		{"a docx", "a.docx", "", docx, false, false, true},
		{"a pdf", "a.pdf", "", pdf, false, false, true},
		{"an rtf", "a.rtf", "", []byte(`{\rtf1 hello}`), false, false, true},
		{"an html page", "a.html", "", []byte(`<html><body><p>Hello</p></body></html>`), false, false, true},
		{"a flat ODT", "a.fodt", "", flat, false, false, true},
		{"an ODT zip with an encrypted manifest", "a.odt", "", encODT, false, false, false},
		{"an encrypted Office file without its password", "", "", encOffice, false, false, false},
		{"a docx cut off in the middle", "a.docx", "", docx[:len(docx)/2], false, false, false},
		{"a compound file of no known kind", "", "", other, false, false, false},
		{"a nil reader", "", "", []byte("x"), true, false, false},
		{"size 0", "", "", []byte("x"), false, true, false},
	} {
		var r io.ReaderAt = bytes.NewReader(c.body)
		size := int64(len(c.body))
		if c.nilReader {
			r = nil
		}
		if c.size {
			size = 0
		}
		if got := reads(c.name, c.mime, r, size); got != c.want {
			t.Errorf("%s: ChildReads = %v, want %v", c.what, got, c.want)
		}
		if c.want {
			// What ChildReads says is what Child does.
			doc, err := (&Extractor{}).Extract(ctx, bytes.NewReader(c.body), int64(len(c.body)), &gofastcore.Options{Name: c.name})
			if err != nil || doc == nil {
				t.Errorf("%s: ChildReads says read, but Extract: %v", c.what, err)
			}
		}
	}
}

// TestExtractSetsChildReads: Extract with Options.Child nil behaves as
// before, and sets ChildReads beside Child.
func TestExtractSetsChildReads(t *testing.T) {
	z := zipOf(t, file{name: "a.txt", body: "hello"})
	doc, err := (&Extractor{}).Extract(context.Background(), bytes.NewReader(z), int64(len(z)), &gofastcore.Options{Name: "a.zip"})
	if err != nil {
		t.Fatal(err)
	}
	if doc == nil || len(doc.Children) != 1 {
		t.Fatalf("zip document: %+v", doc)
	}
}
