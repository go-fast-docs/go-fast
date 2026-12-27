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

// TestUnreadType checks that the error for an embedded document no library
// reads names its media type where it has one, and has no empty brackets
// where it has none, as the member of an archive.
func TestUnreadType(t *testing.T) {
	data := []byte("\x00\x01\x02\x03")
	for mimeType, want := range map[string]string{
		"":          `gofast: no library reads "object4": gofastcore: unsupported input`,
		"image/png": `gofast: no library reads "object4" (image/png): gofastcore: unsupported input`,
	} {
		_, err := (&Extractor{}).Child(context.Background(), "object4", mimeType, bytes.NewReader(data), int64(len(data)), nil)
		if !errors.Is(err, gofastcore.ErrUnsupported) || err.Error() != want {
			t.Errorf("media type %q: %v, want %s", mimeType, err, want)
		}
	}
}
