// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// png is the start of a PNG picture: binary data, which no library reads.
const png = "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00"

// TestMemberNoLibraryReads: a member of an archive that no library reads
// (a picture in a zip of a site) is skipped with a note. It is not a
// failure: the exit status is 0, the summary counts it apart, and
// -envelope gives it a "skipped" line in its turn. The members that are
// read are the same.
func TestMemberNoLibraryReads(t *testing.T) {
	dir := t.TempDir()
	site := filepath.Join(dir, "site.zip")
	writeZip(t, site, [2]string{"index.html", "<p>Home</p>"}, [2]string{"logo.png", png}, [2]string{"style.css", "p { color: red }"})
	var tb bytes.Buffer
	zw := gzip.NewWriter(&tb)
	tw := tar.NewWriter(zw)
	for _, f := range [][2]string{{"index.html", "<p>Home</p>"}, {"img/logo.png", png}, {"README", "Read me."}} {
		tw.WriteHeader(&tar.Header{Name: f[0], Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(f[1]))})
		tw.Write([]byte(f[1]))
	}
	tw.Close()
	zw.Close()
	tgz := filepath.Join(dir, "site.tar.gz")
	os.WriteFile(tgz, tb.Bytes(), 0o644)

	for _, c := range []struct{ path, picture string }{{site, "logo.png"}, {tgz, "img/logo.png"}} {
		out, errs, status := runCmd(t, "", c.path)
		if status != 0 || len(docs(t, out)) != 2 ||
			!strings.Contains(errs, c.path+"/"+c.picture+": binary data, which no library reads\n") ||
			!strings.Contains(errs, "gofast: 2 documents, 0 not read, 1 skipped, in ") {
			t.Errorf("%s: status %d, %d documents\n%s", c.path, status, len(docs(t, out)), errs)
		}
		// Under -quiet nothing is said of it.
		if _, errs, status := runCmd(t, "", "-quiet", c.path); status != 0 || errs != "" {
			t.Errorf("%s, -quiet: status %d: %s", c.path, status, errs)
		}
	}

	out, errs, status := runCmd(t, "", "-envelope", "-quiet", site)
	es := envelopes(t, out)
	if status != 0 || len(es) != 3 || es[0].Document == nil || es[2].Document == nil ||
		es[1].Path != site+"/logo.png" || es[1].Skipped == nil || *es[1].Skipped != "binary data, which no library reads" || es[1].Error != nil {
		t.Errorf("-envelope: status %d\n%s\n%s", status, out, errs)
	}

	// Beside a member that could not be read, the run still fails; and a
	// file no library reads that is named on the command line is refused,
	// as before.
	bad := filepath.Join(dir, "bad.zip")
	writeZip(t, bad, [2]string{"logo.png", png}, [2]string{"broken.docx", "not a zip"})
	_, errs, status = runCmd(t, "", bad)
	if status != 1 || !strings.Contains(errs, "gofast: 0 documents, 1 not read, 1 skipped, in ") {
		t.Errorf("a failure beside a skipped member: status %d\n%s", status, errs)
	}
	pic := filepath.Join(dir, "logo.png")
	os.WriteFile(pic, []byte(png), 0o644)
	_, errs, status = runCmd(t, "", pic)
	if status != 1 || !strings.Contains(errs, "no library reads") || !strings.Contains(errs, "gofast: 0 documents, 1 not read, in ") {
		t.Errorf("a picture named on the command line: status %d\n%s", status, errs)
	}
}
