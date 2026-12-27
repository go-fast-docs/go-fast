// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// zipBytes is a zip of deflated members.
func zipBytes(t *testing.T, files ...[2]string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, f := range files {
		w, err := z.Create(f[0])
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(f[1]))
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// TestEnvelopeKindsOfArchives: what this command itself refuses is named
// by kind as what a library refuses is: its bounds limit_exceeded, a
// damaged archive malformed, an encrypted member unsupported (no password opens it).
func TestEnvelopeKindsOfArchives(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, b []byte) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	text := strings.Repeat("some text to decompress\n", 400) // 9,600 bytes
	lim := write("lim.zip", zipBytes(t, [2]string{"a.txt", text}, [2]string{"b.txt", text}, [2]string{"c.txt", text}))
	deep := write("deep.zip", zipBytes(t, [2]string{"in.zip", string(zipBytes(t, [2]string{"x.txt", "x"}))}))
	whole := zipBytes(t, [2]string{"a.txt", text}, [2]string{"b.txt", text})
	cut := write("cut.zip", whole[:len(whole)*2/3])
	notZip := write("not.zip", []byte("this is not a zip archive"))
	var eb bytes.Buffer
	zw := zip.NewWriter(&eb)
	w, _ := zw.CreateHeader(&zip.FileHeader{Name: "secret.txt", Method: zip.Store, Flags: 1})
	w.Write([]byte("x"))
	zw.Close()
	enc := write("enc.zip", eb.Bytes())

	for _, c := range []struct {
		what, stdin string
		args        []string
		path, kind  string
	}{
		{"the bound on an archive", "", []string{"-max-archive-bytes", "12000", lim}, lim, "limit_exceeded"},
		{"the bound on a member", "", []string{"-max-member-bytes", "100", lim}, lim + "/a.txt", "limit_exceeded"},
		{"the bound on nesting", "", []string{"-max-depth", "1", deep}, deep + "/in.zip", "limit_exceeded"},
		{"the bound on standard input", strings.Repeat("a", 5000), []string{"-max-input-bytes", "100", "-"}, "-", "limit_exceeded"},
		{"a zip cut short", "", []string{cut}, cut, "malformed"},
		{"a zip that is not one", "", []string{notZip}, notZip, "malformed"},
		{"an encrypted member", "", []string{enc}, enc + "/secret.txt", "unsupported"},
	} {
		out, errs, status := runCmd(t, c.stdin, append([]string{"-envelope", "-quiet"}, c.args...)...)
		found := false
		for _, e := range envelopes(t, out) {
			if e.Path == c.path && e.Error != nil {
				found = true
				if e.Error.Kind != c.kind {
					t.Errorf("%s: kind %q, want %q (%s)", c.what, e.Error.Kind, c.kind, e.Error.Message)
				}
			}
		}
		if !found || status != 1 {
			t.Errorf("%s: status %d, no error line for %s\n%s\n%s", c.what, status, c.path, out, errs)
		}
	}
}
