package main

import (
	"strings"
	"testing"
)

// TestSharedFlagHelp: the flags this command shares with the libraries'
// commands are described in the libraries' words, and the two whose
// meaning differs from a library's flag of the same name say so.
func TestSharedFlagHelp(t *testing.T) {
	_, help, status := runCmd(t, "", "-h")
	if status != 0 {
		t.Fatalf("-h: status %d", status)
	}
	text := func(flag string) string {
		t.Helper()
		i := strings.Index(help, "\n  -"+flag)
		if i < 0 {
			t.Fatalf("no -%s in the help", flag)
		}
		body, _, _ := strings.Cut(help[i+1:], "\n  -")
		return body
	}
	for flag, want := range map[string]string{
		// go-fast-html, -msbin, -odf, -ooxml and -rtf, word for word.
		"spans": "report bold, italic and the like, and links, as spans",
		// go-fast-msbin, word for word; -odf and -ooxml but for the last clause.
		"images": "pictures: meta (a block for each, with its place, size and alternative text), data (their bytes too) or none (no block for a picture; its alternative text is kept as a note)",
		// go-fast-msbin and -ooxml, word for word.
		"password": "password of an encrypted file, and of encrypted files embedded in it",
		// Every go-fast command, word for word.
		"timeout": "the longest one file may take, with the files embedded in it; one that takes longer fails, and the next is read (0: no limit)",
		// go-fast-odf and -ooxml: "decompressed bytes read from a file".
		"max-decoded-bytes": "decompressed bytes read from a file",
		// go-fast-html: "size of a file read".
		"max-input-bytes": "size of a file read",
		// Not the flag of the same name of gofasthtml (and gofastxml).
		"max-depth": "The -max-depth of gofasthtml is another thing",
		"charset":   "the -charset of gofasthtml and gofastxml is another thing",
	} {
		if got := text(flag); !strings.Contains(got, want) {
			t.Errorf("-%s: %q\nwant: %q", flag, got, want)
		}
	}
}
