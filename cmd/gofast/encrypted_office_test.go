// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestEncryptedOfficeByBytes: an encrypted workbook is opened with its
// password when nothing but its bytes says what it is: on standard
// input (as the Python and Node packages give bytes) and under a name
// with no extension. Without the password it is "password required",
// not "unsupported".
func TestEncryptedOfficeByBytes(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("testdata", "encrypted.xlsx"))
	if err != nil {
		t.Fatal(err)
	}
	noExt := filepath.Join(t.TempDir(), "workbook")
	os.WriteFile(noExt, b, 0o644)
	t.Setenv("GOFAST_TEST_PASSWORD", "s3cret")
	t.Setenv("GOFAST_TEST_WRONG", "wrong")
	for _, in := range []struct{ what, stdin, arg string }{{"standard input", string(b), "-"}, {"no extension", "", noExt}} {
		kind := func(args ...string) string {
			t.Helper()
			out, errs, _ := runCmd(t, in.stdin, append(append([]string{"-envelope", "-quiet"}, args...), in.arg)...)
			es := envelopes(t, out)
			if len(es) != 1 {
				t.Fatalf("%s %q: %q %s", in.what, args, out, errs)
			}
			if es[0].Error != nil {
				return es[0].Error.Kind
			}
			return "read as " + es[0].Document.Source.Format
		}
		if k := kind(); k != "password_required" {
			t.Errorf("%s, no password: %s", in.what, k)
		}
		if k := kind("-password-env", "GOFAST_TEST_PASSWORD"); k != "read as xlsx" {
			t.Errorf("%s, the password: %s", in.what, k)
		}
		if k := kind("-password-env", "GOFAST_TEST_WRONG"); k != "wrong_password" {
			t.Errorf("%s, a wrong password: %s", in.what, k)
		}
	}
}
