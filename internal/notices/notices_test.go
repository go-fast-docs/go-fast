// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

// Package notices holds THIRD-PARTY-NOTICES, which goes with every built
// program, to the libraries that go.mod pins: a program holds data and
// code of others, whose terms ask for their notice beside it.
package notices

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "write THIRD-PARTY-NOTICES anew")

const intro = `The gofast program is built from go-fast, the go-fast libraries and the
standard library of Go. This file has the notices of the libraries, each as
it stands in the version that this program is built with, and the licence
of Go. It is written by: go test ./internal/notices -update
`

func rule(b *bytes.Buffer, title string) {
	b.WriteString("\n" + strings.Repeat("=", 72) + "\n" + title + "\n" + strings.Repeat("=", 72) + "\n\n")
}

// notices gives what the file is to say for the versions in go.mod.
func notices(t *testing.T) []byte {
	t.Helper()
	cmd := exec.Command("go", "mod", "download", "-json")
	// A workspace has other versions than a release is built with.
	cmd.Env = append(os.Environ(), "GOWORK=off")
	cmd.Dir = filepath.Join("..", "..")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go mod download: %v", err)
	}
	var b bytes.Buffer
	b.WriteString(intro)
	n := 0
	for dec := json.NewDecoder(bytes.NewReader(out)); dec.More(); {
		var m struct{ Path, Version, Dir string }
		if err := dec.Decode(&m); err != nil {
			t.Fatal(err)
		}
		n++
		rule(&b, m.Path+" "+m.Version)
		files, err := filepath.Glob(filepath.Join(m.Dir, "LICENSE-*"))
		if err != nil {
			t.Fatal(err)
		}
		for i, f := range append([]string{filepath.Join(m.Dir, "NOTICE")}, files...) {
			text, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if i > 0 {
				b.WriteString("\n" + strings.Repeat("-", 72) + "\n" + filepath.Base(f) + "\n\n")
			}
			b.Write(bytes.TrimSpace(text))
			b.WriteString("\n")
		}
	}
	if n != 9 {
		t.Errorf("%d modules, want the nine libraries", n)
	}
	rule(&b, "Go (the standard library and the runtime)")
	text, err := os.ReadFile(filepath.Join("testdata", "go-licence.txt"))
	if err != nil {
		t.Fatal(err)
	}
	b.Write(text)
	return b.Bytes()
}

func TestThirdPartyNotices(t *testing.T) {
	want := notices(t)
	path := filepath.Join("..", "..", "THIRD-PARTY-NOTICES")
	if *update {
		if err := os.WriteFile(path, want, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bytes.ReplaceAll(got, []byte("\r\n"), []byte("\n")), bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))) {
		t.Error("THIRD-PARTY-NOTICES is not that of the versions in go.mod; run: go test ./internal/notices -update")
	}
}
