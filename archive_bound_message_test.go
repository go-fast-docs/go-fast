// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofast

import (
	"bytes"
	"context"
	"strings"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// TestArchiveBoundMessage: an archive read as one document that is cut by
// Extractor.MaxArchiveBytes says so; it named Limits.MaxDecodedBytes,
// which the caller had not set. Cut by Limits.MaxDecodedBytes, it says
// that, in core's words, as before.
func TestArchiveBoundMessage(t *testing.T) {
	text := strings.Repeat("some text to decompress\n", 400) // 9,600 bytes
	z := zipOf(t, file{name: "a.txt", body: text}, file{name: "b.txt", body: text}, file{name: "c.txt", body: text})
	limit := func(e *Extractor, limits gofastcore.Limits) string {
		t.Helper()
		doc, err := e.Extract(context.Background(), bytes.NewReader(z), int64(len(z)), &gofastcore.Options{Name: "l.zip", Limits: limits})
		if err != nil {
			t.Fatal(err)
		}
		if len(doc.Warnings) != 1 || doc.Warnings[0].Code != gofastcore.WarnLimitExceeded || doc.Warnings[0].Severity != gofastcore.SeverityError {
			t.Fatalf("warnings %+v", doc.Warnings)
		}
		return doc.Warnings[0].Message
	}
	want := "the bound on bytes decompressed from an archive and the archives in it (Extractor.MaxArchiveBytes, 12000 bytes) was reached; the rest of the archive was not read"
	if got := limit(&Extractor{MaxArchiveBytes: 12000}, gofastcore.Limits{}); got != want {
		t.Errorf("cut by MaxArchiveBytes:\n got %q\nwant %q", got, want)
	}
	want = gofastcore.DecodeLimitMessage("the rest of the archive was not read")
	if got := limit(&Extractor{}, gofastcore.Limits{MaxDecodedBytes: 12000}); got != want {
		t.Errorf("cut by MaxDecodedBytes:\n got %q\nwant %q", got, want)
	}
	if got := limit(&Extractor{MaxArchiveBytes: 1 << 20}, gofastcore.Limits{MaxDecodedBytes: 12000}); got != want {
		t.Errorf("cut by MaxDecodedBytes, under MaxArchiveBytes:\n got %q\nwant %q", got, want)
	}
}
