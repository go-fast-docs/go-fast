// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofast

import (
	"bytes"
	"context"
	"errors"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// TestDetectEncryptedOffice: a compound file that go-fast-msbin's Detect
// does not name and that is the envelope of an encrypted Office document
// of 2007 or later (the streams EncryptionInfo and EncryptedPackage) is
// go-fast-ooxml's by its bytes: with no name that decides, and under an
// Office 97-2003 name. Another compound file goes where it went.
func TestDetectEncryptedOffice(t *testing.T) {
	enc := compound("EncryptionInfo", "EncryptedPackage")
	for _, name := range []string{"", "report", "report.bin", "report.doc", "book.xls", "deck.ppt"} {
		if got := Detect(name, "", bytes.NewReader(enc), int64(len(enc))); got != (Kind{LibOOXML, ""}) {
			t.Errorf("an encrypted Office document named %q: %+v", name, got)
		}
	}
	if got := Detect("x", "application/octet-stream", bytes.NewReader(enc), int64(len(enc))); got != (Kind{LibOOXML, ""}) {
		t.Errorf("as an attachment of a generic type: %+v", got)
	}
	for _, c := range []struct {
		what string
		body []byte
		want Kind
	}{
		{"a Word 97-2003 file", compound("WordDocument", "1Table"), Kind{LibMSBin, "doc"}},
		{"an envelope with no EncryptionInfo", compound("EncryptedPackage"), Kind{LibEmail, ""}},
		{"another compound file", compound("Contents"), Kind{LibEmail, ""}},
	} {
		if got := Detect("", "", bytes.NewReader(c.body), int64(len(c.body))); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.what, got, c.want)
		}
	}
	// go-fast-ooxml reads it and says what it lacks; before, go-fast-email
	// refused it as a compound file that is neither a message nor Office.
	_, err := (&Extractor{}).Extract(context.Background(), bytes.NewReader(enc), int64(len(enc)), &gofastcore.Options{})
	if err == nil || errors.Is(err, gofastcore.ErrUnsupported) && bytes.Contains([]byte(err.Error()), []byte("neither an Outlook message")) {
		t.Errorf("Extract: %v", err)
	}
}
