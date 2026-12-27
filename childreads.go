// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofast

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"

	gofastcore "github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb"
	gofastmsbin "github.com/go-fast-docs/go-fast-msbin"
	gofastooxml "github.com/go-fast-docs/go-fast-ooxml"
	gofastpdf "github.com/go-fast-docs/go-fast-pdf"
)

// lookBytes bounds what is decompressed of an embedded file to tell whether it
// is read (ChildReads), as each file that is shown is looked at, and then read
// on the limit of the document.
const lookBytes = 256 << 10

// ChildReads returns the gofastcore.ChildReadsFunc that goes with Child:
// whether Child reads an embedded file, told by Detect and a look at what
// the file says of itself. Only the Password, Keys and Limits of opts are
// used, those Child is called with. A file that does not open within lookBytes
// counts as not read: the text of its picture is then given twice and not lost.
func (e *Extractor) ChildReads(opts *gofastcore.Options) gofastcore.ChildReadsFunc {
	o := &gofastcore.Options{}
	if opts != nil {
		o.Password, o.Keys, o.Limits = opts.Password, opts.Keys, opts.Limits
	}
	if limit := o.Limits.MaxDecodedBytes; limit <= 0 || limit > lookBytes {
		o.Limits.MaxDecodedBytes = lookBytes
	}
	return func(name, mimeType string, r io.ReaderAt, size int64) bool {
		if r == nil || size <= 0 {
			return false
		}
		// What opens is read. Of the formats whose library has no Open, those
		// that can be encrypted or that Detect may give another file are
		// looked at; the others are read whatever they hold.
		var f io.Closer
		var err error
		switch Detect(name, mimeType, r, size).Library {
		case LibPDF:
			f, err = gofastpdf.OpenReaderAt(r, size, o)
		case LibOOXML:
			f, err = gofastooxml.OpenReaderAt(r, size, o)
		case LibMSBin:
			f, err = gofastmsbin.OpenReaderAt(r, size, o)
		case LibODF:
			return readsODF(r, size)
		case LibRTF:
			return strings.HasPrefix(strings.TrimLeft(strings.TrimPrefix(start(r, size), "\xEF\xBB\xBF"), " \t\r\n"), `{\rtf`)
		case LibEmail:
			// Detect gives email every compound file that is no Office file.
			if !isCompoundFile(r) {
				return true
			}
			c, err := cfb.OpenDirectory(r, size)
			return err == nil && c.Has("__properties_version1.0")
		case LibHTML, LibXML, LibArchive:
			return !strings.HasPrefix(start(r, size), "\xD0\xCF\x11\xE0")
		default:
			return false
		}
		if err != nil {
			return false
		}
		f.Close()
		return true
	}
}

// start returns the first 64 bytes of a file.
func start(r io.ReaderAt, size int64) string {
	b := make([]byte, min(size, 64))
	n, _ := r.ReadAt(b, 0)
	return string(b[:n])
}

// readsODF reports whether an OpenDocument file can be read: a flat file, or
// a package with a content.xml whose manifest names no encryption. Whether
// the password opens an encrypted one is not tried.
func readsODF(r io.ReaderAt, size int64) bool {
	if !strings.HasPrefix(start(r, size), "PK") {
		return true
	}
	z, err := zip.NewReader(r, size)
	if err != nil {
		return false
	}
	content := false
	for _, f := range z.File {
		switch f.Name {
		case "content.xml":
			content = true
		case "META-INF/manifest.xml":
			m, err := f.Open()
			if err != nil {
				return false
			}
			b, err := io.ReadAll(io.LimitReader(m, lookBytes+1))
			m.Close()
			if err != nil || len(b) > lookBytes || bytes.Contains(b, []byte("encryption-data")) {
				return false
			}
		}
	}
	return content
}
