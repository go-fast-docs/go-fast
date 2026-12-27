// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"archive/tar"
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

// TestStdinTarOfPDFs: a plain tar of two PDFs on standard input
// (tar c *.pdf | gofast -) is two documents, not the last PDF alone.
func TestStdinTarOfPDFs(t *testing.T) {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	for _, f := range [][2]string{{"one.pdf", "First document"}, {"two.pdf", "Second document"}} {
		pdf := minimalPDF(f[1])
		w.WriteHeader(&tar.Header{Name: f[0], Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(pdf))})
		w.Write(pdf)
	}
	w.Close()
	out, errs, status := runCmd(t, b.String(), "-")
	ds := docs(t, out)
	if status != 0 || len(ds) != 2 {
		t.Fatalf("status %d, %d documents\n%s", status, len(ds), errs)
	}
	for i, want := range []string{"First document", "Second document"} {
		if ds[i].Source.Format != "pdf" || !strings.Contains(ds[i].Text(), want) {
			t.Errorf("document %d: format %s, text %q", i, ds[i].Source.Format, ds[i].Text())
		}
	}
	if !strings.Contains(errs, "2 documents, 0 not read") {
		t.Errorf("summary: %s", errs)
	}
}
