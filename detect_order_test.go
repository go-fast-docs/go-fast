// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofast

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// minimalPDF is a one-page PDF whose page says text.
func minimalPDF(text string) []byte {
	var b bytes.Buffer
	var offsets []int
	obj := func(s string) {
		offsets = append(offsets, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", len(offsets), s)
	}
	b.WriteString("%PDF-1.4\n")
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	obj("<< /Type /Pages /Kids [3 0 R] /Count 1 >>")
	obj("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>")
	stream := "BT /F1 12 Tf 72 720 Td (" + text + ") Tj ET"
	obj(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream))
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, o := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	return b.Bytes()
}

// TestDetectSignaturesBeforePDF: an input that begins with another
// format's signature is that format, though "%PDF-" stands in its first
// 1 KiB (an archive whose first member is a PDF stored as it is); a PDF
// with a few bytes before its header is still a PDF.
func TestDetectSignaturesBeforePDF(t *testing.T) {
	pdf := string(minimalPDF("One"))
	odp := zipOf(t, file{name: "mimetype", body: "application/vnd.oasis.opendocument.presentation", store: true},
		file{name: "Object 1/chart.pdf", body: pdf, store: true}, file{name: "content.xml", body: "<office:document-content/>"})
	bundle := zipOf(t, file{name: "a.pdf", body: pdf, store: true}, file{name: "b.pdf", body: pdf, store: true})
	tarball := tarOf(t, file{name: "a.pdf", body: pdf}, file{name: "b.pdf", body: pdf})
	for _, b := range [][]byte{odp, bundle, tarball} {
		if i := bytes.Index(b, []byte("%PDF-1.")); i < 0 || i >= 1024 {
			t.Fatalf("the test's archive has %%PDF- at %d, not in its first 1 KiB", i)
		}
	}
	for _, c := range []struct {
		what string
		body []byte
		want Kind
	}{
		{"an OpenDocument file with an early stored PDF", odp, Kind{LibODF, ""}},
		{"a stored zip of PDFs", bundle, Kind{LibArchive, "zip"}},
		{"a tar of PDFs", tarball, Kind{LibArchive, "tar"}},
		{"gzip", append([]byte{0x1f, 0x8b, 8, 0}, pdf...), Kind{LibArchive, "gzip"}},
		{"RTF", []byte(`{\rtf1 %PDF-1.4 }`), Kind{LibRTF, ""}},
		{"a PDF", []byte(pdf), Kind{LibPDF, ""}},
		{"a PDF after 1 byte", []byte("'" + pdf), Kind{LibPDF, ""}},
		{"a PDF after 2 bytes", []byte("%P" + pdf), Kind{LibPDF, ""}},
		{"a PDF after 5 bytes", []byte("\n\n\r\n " + pdf), Kind{LibPDF, ""}},
		{"a PDF after header lines", []byte("From: a@example.org\nSubject: s\n\n" + pdf), Kind{LibPDF, ""}},
	} {
		// No name decides: standard input, a member with no known extension.
		for _, name := range []string{"", "bundle"} {
			if got := Detect(name, "", bytes.NewReader(c.body), int64(len(c.body))); got != c.want {
				t.Errorf("%s, named %q: %+v, want %+v", c.what, name, got, c.want)
			}
		}
	}
	// The members of such an archive are found.
	got, skipped, err := walkAll(t, &Extractor{}, Kind{LibArchive, "tar"}, "", tarball, WalkOptions{})
	if err != nil || len(got) != 2 || len(skipped) != 0 || !strings.HasPrefix(got[0], "a.pdf=%PDF-") {
		t.Errorf("tar of PDFs: %d members, %v %v", len(got), skipped, err)
	}
}

// TestDetectPackageDeclaredXML: a whole document embedded in a Word
// document has the media type of a document's main part, which ends in
// +xml; its bytes are a zip archive, so it is not go-fast-xml's. The main
// part itself is, and so is any other XML declared so.
func TestDetectPackageDeclaredXML(t *testing.T) {
	const mainPart = "application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"
	docx := zipOf(t, file{name: "[Content_Types].xml", body: "<Types/>"}, file{name: "word/document.xml", body: "<w:document/>"})
	part := []byte(`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"/>`)
	for _, c := range []struct {
		name string
		body []byte
		want Kind
	}{
		{"afchunk.docx", docx, Kind{LibOOXML, ""}},
		{"", docx, Kind{LibOOXML, ""}},
		{"", zipOf(t, file{name: "a.txt", body: "a"}), Kind{LibArchive, "zip"}},
		{"", part, Kind{LibXML, ""}},
		{"document.docx", part, Kind{LibXML, ""}},
	} {
		if got := Detect(c.name, mainPart, bytes.NewReader(c.body), int64(len(c.body))); got != c.want {
			t.Errorf("%q, %d bytes: %+v, want %+v", c.name, len(c.body), got, c.want)
		}
	}
	if got := Detect("", mainPart, nil, 0); got != (Kind{LibXML, ""}) {
		t.Errorf("no bytes: %+v", got)
	}
}
