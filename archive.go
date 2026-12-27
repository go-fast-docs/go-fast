// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofast

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"compress/flate"
	"compress/gzip"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"path"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	gofastcore "github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/charset"
	"github.com/go-fast-docs/go-fast-core/inflate"
	"github.com/go-fast-docs/go-fast-core/ziprecover"

	"github.com/go-fast-docs/go-fast/internal/memberclock"
)

// Defaults of the bounds on archives.
const (
	// DefaultMaxMemberBytes bounds the decompressed size of one archive
	// member, which is held in memory to be read (a member stored
	// uncompressed in a zip or plain tar file is read in place).
	DefaultMaxMemberBytes = 1 << 30
	// DefaultMaxArchiveBytes bounds the bytes decompressed from one
	// archive and the archives inside it, the defence against an archive
	// that decompresses to far more than any real one.
	DefaultMaxArchiveBytes = 64 << 30
	// DefaultMaxArchiveMembers bounds the members of an archive read as
	// one document with the members as its children (an archive embedded
	// in a document, or Extract), read or left out. The command reads
	// each member of an archive it is given as a document of its own,
	// with no such bound.
	//
	// It is 10,000 where go-fast-odf, go-fast-rtf, go-fast-msbin and
	// go-fast-pdf list at most 4,096 children: theirs are objects embedded
	// in one document, and an archive's members are documents in their
	// own right, which an ordinary archive holds by the thousand. It is
	// go-fast-xml's bound on the documents one file hands over
	// (gofastxml.MaxChildren).
	DefaultMaxArchiveMembers = 10000
)

// maxGzipHeld bounds a gzip file that is read into memory to be
// decompressed with inflate, about twice as fast as compress/gzip, which
// reads a larger one. It is held while the file is walked, and counted
// by WalkOptions.Hold as a member is. A gzip file inside an archive is in
// memory already, and is decompressed with inflate whatever its size.
const maxGzipHeld = 1 << 30

// deflateRatio bounds how many bytes deflate can make of one: 1,032 at
// most. A member said to be larger than its compressed size allows is
// not believed, and no more than the size allowed is set aside for it.
const deflateRatio = 1032

// Member is one file in an archive.
type Member struct {
	// Path is the member's name in the archive, slash-separated, with no
	// leading slash, "." or ".." element, and no control character. A
	// name the archive does not give in UTF-8 is read from the archive's
	// own Unicode form of it when it has one (a zip's Info-ZIP Unicode
	// Path field), and otherwise as code page 437: see Repaired.
	Path string
	// Size is the member's size, decompressed.
	Size int64
	// R reads the member's bytes.
	R io.ReaderAt
	// Release, when not nil, is called once the member's bytes are no
	// longer needed: it gives back what WalkOptions.Hold accounted for
	// them, and for an archive the member is in that was held for it.
	Release func()
	// Repaired, when not empty, says what was assumed or lost in reading
	// the member: that its name is not UTF-8 and was read as code page
	// 437 (a zip member) or as windows-1252 (a tar member), or that the gzip file it is the one file of is damaged and
	// these are the bytes decompressed before the damage. It is the
	// message of the warning input.repaired that the member's document is
	// to carry (the command and Extract add it).
	Repaired string

	held int64 // what Hold accounted for the bytes
}

// Skipped is a member that was not read, and why.
type Skipped struct {
	Path   string
	Reason string
	// Limit says that a bound of this package left it out (as opposed to
	// a member that cannot be read: encrypted, compressed with a method
	// not supported, damaged).
	Limit bool
	// Note says that nothing is missing: the member is another name for
	// one that is read (a tar hard link).
	Note bool
	// Err is the error of go-fast-core that says what kind of reason it
	// is, for errors.Is: gofastcore.ErrLimitExceeded when Limit is set,
	// gofastcore.ErrUnsupported for an encrypted member (no password
	// opens it: the encryption of zip members is not read),
	// gofastcore.ErrMalformed for a damaged one (or a damaged archive
	// inside the archive). It is nil for any other reason, and for a Note.
	Err error
	// Repaired, when not empty, says what was assumed of the member's
	// name, which is not UTF-8, to give Path: what Member.Repaired says
	// of a member that is read.
	Repaired string
}

// encryptedMember is Skipped.Reason for an encrypted zip member.
const encryptedMember = "encrypted: the encryption of zip members is not read"

// ErrArchive wraps an archive that cannot be read at all, or is damaged
// from some member on. It wraps gofastcore.ErrMalformed.
var ErrArchive error = &kindError{"gofast: archive cannot be read", gofastcore.ErrMalformed}

// kindError is an error of this package that wraps the error of
// go-fast-core that says what kind it is, so that errors.Is tells it as
// it tells a library's; its message is its own.
type kindError struct {
	msg  string
	kind error
}

func (e *kindError) Error() string { return e.msg }
func (e *kindError) Unwrap() error { return e.kind }

// archiveWalker reads the members of archives within bounds that hold
// for the whole walk, nested archives included.
type archiveWalker struct {
	ctx context.Context
	// maxMember bounds one member decompressed; left is what may still be
	// decompressed in this walk.
	maxMember int64
	left      int64
	// hold accounts for bytes about to be held in memory; own is what
	// the walk itself holds at the moment (the archives it is inside).
	hold func(n, own int64) (func(), error)
	own  int64
	// counting: members are given to fn without their bytes (R nil),
	// to be counted, and none is decompressed but as the walk must.
	counting bool
	// clock is the time a member may take, unpacking and reading, when
	// the command sets one; nil otherwise.
	clock *memberclock.Clock
}

// late says that a member passed the time it may take while it was
// unpacked, if err, the error of its unpacking, is that.
func (w *archiveWalker) late(name string, err error) (Skipped, bool) {
	if w.clock == nil || w.clock.Err == nil || !errors.Is(err, w.clock.Err) {
		return Skipped{}, false
	}
	return Skipped{Path: name, Reason: w.clock.Err.Error(), Limit: true, Err: w.clock.Err}, true
}

// errBudget stops a walk whose decompression bound is reached.
var errBudget = errors.New("the bound on bytes decompressed from the archive was reached")

// errHold wraps an error from WalkOptions.Hold, which stops the walk.
var errHold = errors.New("gofast: holding a member's bytes")

// stops reports whether an error from reading a member ends the walk:
// the decompression bound, Hold refusing, or the walk cancelled.
func (w *archiveWalker) stops(err error) bool {
	return errors.Is(err, errBudget) || errors.Is(err, errHold) || w.ctx.Err() != nil
}

// walk calls fn for every regular file of the archive r, in the order the
// archive stores them, and skip for every member left out. fn owns each
// member and calls its Release. A nested archive is a member like any
// other: the caller decides whether to open it.
func (w *archiveWalker) walk(format string, r io.ReaderAt, size int64, gzName string,
	fn func(Member) error, skip func(Skipped)) error {
	switch format {
	case "zip":
		return w.walkZip(r, size, fn, skip)
	case "tar":
		return w.walkTar(io.NewSectionReader(r, 0, size), true, fn, skip)
	case "gzip":
		return w.walkGzip(r, size, gzName, fn, skip)
	}
	return fmt.Errorf("gofast: archive format %q: %w", format, ErrArchive)
}

func (w *archiveWalker) walkZip(r io.ReaderAt, size int64, fn func(Member) error, skip func(Skipped)) error {
	// go-fast-core's ziprecover reads the directory, or, for a zip cut
	// short, finds the members by their own headers; deflated members are
	// read with go-fast-core's inflate. Finding where members end is
	// bounded by what the walk may still decompress.
	z, rec, err := ziprecover.Open(r, size, ziprecover.Limits{MaxDecodedBytes: max(w.left, 1)})
	switch {
	case errors.Is(err, ziprecover.ErrBudget):
		return errBudget
	case err != nil:
		return fmt.Errorf("gofast: zip: %v: %w", err, ErrArchive)
	}
	if err := overlapping(z.File); err != nil {
		return err
	}
	for _, f := range z.File {
		if err := w.ctx.Err(); err != nil {
			return err
		}
		w.clock.Reset()
		mode := f.Mode()
		if f.FileInfo().IsDir() || mode&^0o777 != 0 && !mode.IsRegular() {
			continue
		}
		raw, assumed := zipName(f.Name, f.Extra)
		// A member left out says what was assumed of its name, as one
		// that is read does.
		skip := func(s Skipped) {
			s.Repaired = assumed
			skip(s)
		}
		name, ok := memberPath(raw)
		if !ok {
			skip(Skipped{Path: cleanName(raw), Reason: "its name is not a path inside the archive"})
			continue
		}
		if f.Flags&1 != 0 {
			// No password opens it here: the encryption of zip members
			// is not read, as go-fast-ooxml says of a package's.
			skip(Skipped{Path: name, Reason: encryptedMember, Err: gofastcore.ErrUnsupported})
			continue
		}
		var m Member
		switch {
		case w.counting:
			m = Member{Path: name, Size: int64(min(f.UncompressedSize64, math.MaxInt64))}
		case f.Method == zip.Store && f.CompressedSize64 == f.UncompressedSize64:
			off, err := f.DataOffset()
			if err != nil || off < 0 || off > size || f.UncompressedSize64 > uint64(size-off) {
				skip(Skipped{Path: name, Reason: "damaged", Err: gofastcore.ErrMalformed})
				continue
			}
			m = Member{Path: name, Size: int64(f.UncompressedSize64), R: io.NewSectionReader(r, off, int64(f.UncompressedSize64))}
		default:
			if f.CompressedSize64 > uint64(size) {
				skip(Skipped{Path: name, Reason: "damaged", Err: gofastcore.ErrMalformed})
				continue
			}
			if f.UncompressedSize64 > uint64(w.maxMember) {
				skip(Skipped{Path: name, Reason: fmt.Sprintf("larger than %d bytes decompressed", w.maxMember), Limit: true, Err: gofastcore.ErrLimitExceeded})
				continue
			}
			// No more than deflate can make of the compressed bytes is
			// believed: a member said to be larger is damaged.
			if f.Method == zip.Deflate && f.UncompressedSize64 > f.CompressedSize64*deflateRatio+1024 {
				skip(Skipped{Path: name, Reason: "damaged: its size is more than its compressed size allows", Err: gofastcore.ErrMalformed})
				continue
			}
			rc, err := f.Open()
			if err != nil {
				reason, kind := "damaged", gofastcore.ErrMalformed
				if errors.Is(err, zip.ErrAlgorithm) {
					reason, kind = fmt.Sprintf("compressed with a method not supported (%d)", f.Method), nil
				}
				skip(Skipped{Path: name, Reason: reason, Err: kind})
				continue
			}
			var rerr error
			m, rerr = w.read(name, rc, int64(f.UncompressedSize64), int64(f.UncompressedSize64), true)
			rc.Close()
			if w.stops(rerr) {
				return rerr
			}
			if s, ok := w.late(name, rerr); ok {
				skip(s)
				continue
			}
			if rerr != nil {
				s := Skipped{Path: name, Reason: rerr.Error(), Err: gofastcore.ErrMalformed}
				if errors.Is(rerr, errMember) {
					s.Limit, s.Err = true, gofastcore.ErrLimitExceeded
				}
				skip(s)
				continue
			}
		}
		m.Repaired = assumed
		if err := fn(m); err != nil {
			return err
		}
	}
	if rec != nil {
		// The members found were read; that the rest is lost, and which
		// member breaks off, is said as a damaged archive's is.
		return fmt.Errorf("gofast: zip: %s: %w", rec.Message(cleanName), ErrArchive)
	}
	return nil
}

// overlapping refuses a zip archive whose members overlap, the
// construction of a zip bomb that decompresses one stream many times
// over (a real archive never shares bytes between members).
func overlapping(files []*zip.File) error {
	type span struct{ start, end int64 }
	spans := make([]span, 0, len(files))
	for _, f := range files {
		off, err := f.DataOffset()
		if err != nil {
			continue
		}
		start := off - 30 - int64(len(f.Name)) // the local header, at least
		spans = append(spans, span{max(start, 0), off + int64(min(f.CompressedSize64, math.MaxInt64/2))})
	}
	slices.SortFunc(spans, func(a, b span) int {
		switch {
		case a.start < b.start:
			return -1
		case a.start > b.start:
			return 1
		}
		return 0
	})
	for i := 1; i < len(spans); i++ {
		if spans[i].start < spans[i-1].end {
			return fmt.Errorf("gofast: zip: members overlap, which only a zip bomb does: %w", ErrArchive)
		}
	}
	return nil
}

// sparse reports whether a tar member is a sparse file, in any of the GNU
// forms: its bytes in the archive are not its content, which has holes
// the archive does not store.
func sparse(h *tar.Header) bool {
	if h.Typeflag == tar.TypeGNUSparse {
		return true
	}
	for k := range h.PAXRecords {
		if strings.HasPrefix(k, "GNU.sparse.") {
			return true
		}
	}
	return false
}

// walkTar reads a tar stream. inPlace says that src is the archive file
// itself (not decompressed), whose members can be read where they are.
func (w *archiveWalker) walkTar(src io.Reader, inPlace bool, fn func(Member) error, skip func(Skipped)) error {
	tr := tar.NewReader(src)
	sr, _ := src.(*io.SectionReader)
	seen := map[string]bool{} // regular members, for hard links to them
	for {
		if err := w.ctx.Err(); err != nil {
			return err
		}
		w.clock.Reset()
		// In a compressed tar the next member is reached by decompressing
		// what is left of the one before, also of one that was left out:
		// that is in no member's time.
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			if w.stops(err) {
				return err
			}
			return fmt.Errorf("gofast: tar: %v: %w", err, ErrArchive)
		}
		rawName, assumed := tarName(h.Name)
		skip := func(s Skipped) {
			s.Repaired = assumed
			skip(s)
		}
		if h.Typeflag == tar.TypeLink {
			if name, ok := memberPath(rawName); ok {
				linkName, _ := tarName(h.Linkname)
				target, _ := memberPath(linkName)
				if seen[target] {
					skip(Skipped{Path: name, Reason: fmt.Sprintf("a hard link to %s, which is read under that name", target), Note: true})
				} else {
					skip(Skipped{Path: name, Reason: fmt.Sprintf("a hard link to %s, which is not in the archive before it", target)})
				}
			}
			continue
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeGNUSparse {
			continue
		}
		name, ok := memberPath(rawName)
		if !ok {
			skip(Skipped{Path: cleanName(rawName), Reason: "its name is not a path inside the archive"})
			continue
		}
		if !w.counting {
			// Past the bound on members nothing more is kept of them.
			seen[name] = true
		}
		if sparse(h) {
			skip(Skipped{Path: name, Reason: "a sparse file, which is not read"})
			continue
		}
		if h.Size < 0 {
			skip(Skipped{Path: name, Reason: "damaged", Err: gofastcore.ErrMalformed})
			continue
		}
		var m Member
		switch {
		case w.counting:
			m = Member{Path: name, Size: h.Size}
		case inPlace && sr != nil:
			off, err := sr.Seek(0, io.SeekCurrent)
			if err != nil || h.Size > sr.Size()-off {
				skip(Skipped{Path: name, Reason: "damaged", Err: gofastcore.ErrMalformed})
				continue
			}
			m = Member{Path: name, Size: h.Size, R: io.NewSectionReader(sr, off, h.Size)}
		default:
			if h.Size > w.maxMember {
				skip(Skipped{Path: name, Reason: fmt.Sprintf("larger than %d bytes decompressed", w.maxMember), Limit: true, Err: gofastcore.ErrLimitExceeded})
				continue
			}
			// The stream is taken from the bound as it is read.
			var rerr error
			m, rerr = w.read(name, tr, h.Size, h.Size, false)
			if w.stops(rerr) {
				return rerr
			}
			if s, ok := w.late(name, rerr); ok {
				skip(s)
				continue
			}
			if rerr != nil {
				return fmt.Errorf("gofast: tar: %v: %w", rerr, ErrArchive)
			}
		}
		m.Repaired = assumed
		if err := fn(m); err != nil {
			return err
		}
	}
}

// walkGzip reads a gzip file: a tar archive inside it is walked as one,
// and anything else is its one member, named by the gzip header or by the
// file's name without .gz.
func (w *archiveWalker) walkGzip(r io.ReaderAt, size int64, name string, fn func(Member) error, skip func(Skipped)) error {
	zr, err := gzip.NewReader(io.NewSectionReader(r, 0, size))
	if err != nil {
		return fmt.Errorf("gofast: gzip: %v: %w", err, ErrArchive)
	}
	defer zr.Close()
	// zr has read the header, for the name. The data is decompressed
	// with go-fast-core's inflate when it is in memory, or small enough
	// to be read into it (maxGzipHeld).
	var stream io.Reader = zr
	if b, ok := r.(bytesReaderAt); ok && int64(len(b)) >= size {
		stream = inflate.NewGzipReader(b[:size], 1<<62)
	} else if size <= maxGzipHeld {
		if w.hold != nil {
			release, err := w.hold(size, w.own)
			if err != nil {
				return fmt.Errorf("%w: %w", errHold, err)
			}
			defer release()
		}
		// The walk holds it until it is out of the file: what it
		// waits for must not wait for this.
		w.own += size
		defer func() { w.own -= size }()
		src := make([]byte, size)
		if n, _ := r.ReadAt(src, 0); int64(n) == size {
			stream = inflate.NewGzipReader(src, 1<<62)
		}
	}
	br := bufio.NewReaderSize(&budgetReader{r: stream, w: w}, 64<<10)
	head, _ := br.Peek(262)
	inner := innerName(name, zr.Header.Name)
	if len(head) >= 262 && string(head[257:262]) == "ustar" || strings.HasSuffix(strings.ToLower(inner), ".tar") {
		return w.walkTar(br, false, fn, skip)
	}
	if w.counting {
		return fn(Member{Path: inner})
	}
	// The stream says nothing of its size: what is read of it is held.
	m, err := w.readStream(inner, br, size)
	if s, ok := w.late(inner, err); ok {
		skip(s)
		return nil
	}
	switch {
	case err == nil:
		return fn(m)
	case w.stops(err) || errors.Is(err, errMember) || m.Size == 0:
		if m.Release != nil {
			m.Release()
		}
	}
	switch {
	case w.stops(err):
		return err
	case errors.Is(err, errMember):
		skip(Skipped{Path: inner, Reason: err.Error(), Limit: true, Err: gofastcore.ErrLimitExceeded})
		return nil
	case m.Size == 0:
		return fmt.Errorf("gofast: gzip: %v: %w", err, ErrArchive)
	}
	// A gzip file cut short, with a checksum that does not match, or
	// with bytes after its end that are no gzip data: what was
	// decompressed before the damage is the member, which says so, and
	// the file is then reported damaged, as a zip cut short is after the
	// members found in it.
	damage := gzipDamage(err)
	m.Repaired = fmt.Sprintf("the gzip file it is in is damaged (%s): this is what was decompressed before the damage, %d bytes", damage, m.Size)
	if err := fn(m); err != nil {
		return err
	}
	return partialError{fmt.Errorf("gofast: gzip: %s (%v); the %d bytes decompressed before the damage were read, as %s: %w",
		damage, err, m.Size, inner, ErrArchive)}
}

// partialError is the error of an archive that is damaged and whose one
// member was given as far as it could be read: the error says so itself.
type partialError struct{ error }

func (e partialError) Unwrap() error { return e.error }

// gzipDamage says in plain words what an error of decompressing a gzip
// file is (go-fast-core's inflate, or compress/gzip for a file too large
// to hold).
func gzipDamage(err error) string {
	var corrupt flate.CorruptInputError
	switch {
	case errors.Is(err, inflate.ErrShort), errors.Is(err, io.ErrUnexpectedEOF):
		return "the file is cut short"
	case errors.Is(err, inflate.ErrChecksum), errors.Is(err, gzip.ErrChecksum):
		return "its checksum or its length is not that of what was decompressed"
	case errors.Is(err, inflate.ErrHeader), errors.Is(err, gzip.ErrHeader):
		return "bytes that are no gzip data follow its end"
	case errors.Is(err, inflate.ErrCorrupt), errors.As(err, &corrupt):
		return "its compressed data is damaged"
	}
	return "it cannot be decompressed further"
}

// innerName is the name of the file a gzip file holds: the name its
// header records, else the gzip file's own name without .gz (.tgz is
// .tar).
func innerName(outer, header string) string {
	if n, ok := memberPath(path.Base(strings.ReplaceAll(header, `\`, "/"))); ok && header != "" {
		return n
	}
	base := path.Base(strings.ReplaceAll(outer, `\`, "/"))
	lower := strings.ToLower(base)
	switch {
	case strings.HasSuffix(lower, ".tgz"):
		base = base[:len(base)-4] + ".tar"
	case strings.HasSuffix(lower, ".gz"):
		base = base[:len(base)-3]
	}
	if n, ok := memberPath(base); ok {
		return n
	}
	return "data"
}

// errMember is a member larger than the bound on one member.
var errMember = errors.New("larger than the bound on a member decompressed")

// streamStart bounds the buffer a member of unknown size starts with.
const streamStart = 64 << 20

// readStream reads into memory a member whose size the archive does not
// give (the one file of a gzip file): at most w.maxMember bytes. src
// takes what it reads from the walk's decompression bound itself. When
// src fails, what was read before is returned with its error, for the
// caller to use or release. The
// buffer starts at the size of the compressed file (hint; no more than
// streamStart) and doubles as it fills, and what is held in memory for
// it (WalkOptions.Hold) is the buffer, taken as it grows: never what
// deflate could at most make of the compressed bytes, 1,032 times
// their number, which for a file of 1 MiB is all a walk may hold.
func (w *archiveWalker) readStream(name string, src io.Reader, hint int64) (Member, error) {
	w.clock.Start()
	defer w.clock.Stop()
	limit := min(w.maxMember, math.MaxInt64-1)
	var held int64
	var releases []func()
	release := func() {
		for _, r := range releases {
			r()
		}
	}
	// hold accounts for a buffer of n bytes in all; what the member holds
	// already is its own, which it cannot give back while it waits.
	hold := func(n int64) error {
		if w.hold != nil {
			r, err := w.hold(n-held, w.own+held)
			if err != nil {
				return fmt.Errorf("%w: %w", errHold, err)
			}
			releases = append(releases, r)
		}
		held = n
		return nil
	}
	size := min(max(hint, 512), streamStart, limit+1)
	if err := hold(size); err != nil {
		return Member{}, err
	}
	buf := make([]byte, 0, size)
	for {
		if len(buf) == cap(buf) {
			if int64(len(buf)) > limit {
				release()
				return Member{}, fmt.Errorf("%w (%d bytes)", errMember, limit)
			}
			if err := w.ctx.Err(); err != nil {
				release()
				return Member{}, err
			}
			// One byte past the bound is read, to know that it is passed.
			size = limit + 1
			if int64(cap(buf)) <= size/2 {
				size = 2 * int64(cap(buf))
			}
			if err := hold(size); err != nil {
				release()
				return Member{}, err
			}
			grown := make([]byte, len(buf), size)
			copy(grown, buf)
			buf = grown
		}
		if err := w.clock.Late(); err != nil {
			release()
			return Member{}, err
		}
		n, err := src.Read(buf[len(buf):cap(buf)])
		buf = buf[:len(buf)+n]
		if err == io.EOF {
			break
		}
		if err != nil {
			// What was read before the error is the caller's to give or
			// to release.
			if int64(len(buf)) > limit {
				release()
				return Member{}, fmt.Errorf("%w (%d bytes)", errMember, limit)
			}
			return Member{Path: name, Size: int64(len(buf)), R: bytesReaderAt(buf), Release: release, held: held}, err
		}
	}
	if int64(len(buf)) > limit {
		release()
		return Member{}, fmt.Errorf("%w (%d bytes)", errMember, limit)
	}
	if err := w.ctx.Err(); err != nil {
		release()
		return Member{}, err
	}
	return Member{Path: name, Size: int64(len(buf)), R: bytesReaderAt(buf), Release: release, held: held}, nil
}

// read reads a member into memory: at most w.maxMember bytes, taken from
// the walk's decompression bound when budget is set (otherwise src
// already takes them, as the stream of a tar file in a gzip file does).
// declared is the size the archive gives it; most is the most it can
// plausibly be, which is what is held in memory for it and set aside.
func (w *archiveWalker) read(name string, src io.Reader, declared, most int64, budget bool) (Member, error) {
	w.clock.Start()
	defer w.clock.Stop()
	limit := min(w.maxMember, math.MaxInt64-1)
	held := min(limit, max(most, 0))
	release := func() {}
	if w.hold != nil {
		r, err := w.hold(held, w.own)
		if err != nil {
			return Member{}, fmt.Errorf("%w: %w", errHold, err)
		}
		release = r
	}
	buf := make([]byte, 0, min(held, 64<<20))
	b := bytesWriter{buf: buf}
	n, err := io.Copy(&b, io.LimitReader(&budgetReader{r: timedReader{src, w.clock}, w: w, unbudgeted: !budget}, limit+1))
	switch {
	case err != nil:
	case n > limit:
		err = fmt.Errorf("%w (%d bytes)", errMember, limit)
	case declared >= 0 && n != declared:
		err = errors.New("damaged: its size is not the size the archive gives")
	case w.ctx.Err() != nil:
		err = w.ctx.Err()
	}
	if err != nil {
		release()
		return Member{}, err
	}
	return Member{Path: name, Size: n, R: bytesReaderAt(b.buf), Release: release, held: held}, nil
}

// timedReader reads until the member being unpacked has passed its time.
type timedReader struct {
	r     io.Reader
	clock *memberclock.Clock
}

func (t timedReader) Read(p []byte) (int, error) {
	if err := t.clock.Late(); err != nil {
		return 0, err
	}
	return t.r.Read(p)
}

// budgetReader takes what it reads from the walk's decompression bound,
// unless unbudgeted (when the source already does, as a gzip stream does).
type budgetReader struct {
	r          io.Reader
	w          *archiveWalker
	unbudgeted bool
}

func (b *budgetReader) Read(p []byte) (int, error) {
	if err := b.w.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := b.r.Read(p)
	if !b.unbudgeted {
		if b.w.left -= int64(n); b.w.left < 0 {
			return n, errBudget
		}
	}
	return n, err
}

type bytesWriter struct{ buf []byte }

func (b *bytesWriter) Write(p []byte) (int, error) { b.buf = append(b.buf, p...); return len(p), nil }

// bytesReaderAt reads from a byte slice.
type bytesReaderAt []byte

func (b bytesReaderAt) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 {
		return 0, errors.New("gofast: negative offset")
	}
	if off >= int64(len(b)) {
		return 0, io.EOF
	}
	n := copy(p, b[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

// memberPath cleans a member's name: slash-separated, without a leading
// slash or drive (a letter and a colon before a slash or backslash:
// "C:/"), "." and empty elements, and control characters. A colon
// anywhere else is part of the name ("1:30 notes.txt"). A name with a
// ".." element, or nothing left, is not a path inside the archive.
func memberPath(name string) (string, bool) {
	name = cleanName(strings.ReplaceAll(name, `\`, "/"))
	if len(name) >= 3 && name[1] == ':' && name[2] == '/' &&
		(name[0] >= 'A' && name[0] <= 'Z' || name[0] >= 'a' && name[0] <= 'z') {
		name = name[2:]
	}
	var out []string
	for el := range strings.SplitSeq(name, "/") {
		switch el {
		case "", ".":
			continue
		case "..":
			return "", false
		}
		out = append(out, el)
	}
	if len(out) == 0 {
		return "", false
	}
	return strings.Join(out, "/"), true
}

// nameAssumed is Member.Repaired, and Skipped.Repaired, for a name that
// is not UTF-8 and was read as the encoding named: "code page 437" for a
// zip member, "windows-1252" for a tar member.
func nameAssumed(encoding string) string {
	return "its name in the archive is not UTF-8 and its encoding is not stated; " +
		"it was read as " + encoding + ", which may not be the encoding it was written in"
}

// nameEscaped is added to nameAssumed for a tar member's name with bytes
// that windows-1252 gives no character.
const nameEscaped = "; the bytes that windows-1252 gives no character (0x81, 0x8D, 0x8F, 0x90, 0x9D) are written as %81, %8D, %8F, %90, %9D"

// unicodePathID is the Info-ZIP Unicode Path extra field of a zip
// member: a version byte (1), the CRC-32 of the name in the header, and
// the name in UTF-8.
const unicodePathID = 0x7075

// zipName is a zip member's name as text. A name that is valid UTF-8 is
// itself, whether the archive flags it as UTF-8 or not (macOS writes
// UTF-8 names without the flag). One that is not (a zip written in the
// writer's OEM code page) is the name its Unicode Path field gives
// (extra: the member's extra fields), when there is one and its checksum
// is that of the name; and otherwise the name read as code page 437,
// which the zip format gives for a name without the UTF-8 flag. That
// reading gives every byte from 0x80 a character of its own, so no two
// names become one; but it is a guess (the same bytes are other letters
// in code page 850 for some capitals), and assumed is then the message
// that says so, for Member.Repaired.
func zipName(raw string, extra []byte) (name, assumed string) {
	if utf8.ValidString(raw) {
		return raw, ""
	}
	for len(extra) >= 4 {
		id, n := binary.LittleEndian.Uint16(extra), int(binary.LittleEndian.Uint16(extra[2:]))
		if n > len(extra)-4 {
			break
		}
		field := extra[4 : 4+n]
		extra = extra[4+n:]
		if id != unicodePathID || len(field) < 6 || field[0] != 1 {
			continue
		}
		if u := string(field[5:]); binary.LittleEndian.Uint32(field[1:]) == crc32.ChecksumIEEE([]byte(raw)) && utf8.ValidString(u) {
			return u, ""
		}
	}
	s, _ := charset.DecodeCodePage(437, []byte(raw))
	return s, nameAssumed("code page 437")
}

// tarName is a tar member's name, or the name it links to, as text. A
// name that is valid UTF-8 is itself (a PAX record is UTF-8 already).
// One that is not was written on a system whose locale was not UTF-8,
// and a tar says nothing of it: it is read as windows-1252, which is
// Latin-1 (ISO 8859-1) for every letter of it, the usual such locale;
// code page 437 is the zip format's rule, not a tar's. assumed is then
// the message that says so, for Member.Repaired.
//
// Windows-1252 gives five bytes no character; go-fast-core's decoder
// makes of each the control character of its value, which a member's
// path does not keep (memberPath), so that two names apart only by such
// bytes would become one. Each is written "%" and its two hexadecimal
// digits instead, and assumed says that too: every byte from 0x80 then
// has its own text, and no two names become one.
func tarName(raw string) (name, assumed string) {
	if utf8.ValidString(raw) {
		return raw, ""
	}
	var sb strings.Builder
	escaped := false
	for start := 0; start <= len(raw); {
		end := start
		for end < len(raw) && !undefined1252(raw[end]) {
			end++
		}
		s, _ := charset.DecodeCodePage(1252, []byte(raw[start:end]))
		sb.WriteString(s)
		if end < len(raw) {
			fmt.Fprintf(&sb, "%%%02X", raw[end])
			escaped = true
		}
		start = end + 1
	}
	assumed = nameAssumed("windows-1252")
	if escaped {
		assumed += nameEscaped
	}
	return sb.String(), assumed
}

// undefined1252 reports whether windows-1252 gives the byte no character.
func undefined1252(c byte) bool {
	return c == 0x81 || c == 0x8D || c == 0x8F || c == 0x90 || c == 0x9D
}

// cleanName makes a name valid UTF-8 without control characters.
func cleanName(s string) string {
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, string(utf8.RuneError))
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}

// WalkOptions bounds a walk of an archive.
type WalkOptions struct {
	// MaxDepth bounds how deeply archives inside the archive are opened:
	// 1 opens none. Zero means gofastcore.DefaultMaxDepth.
	MaxDepth int
	// Hold, when not nil, is called with the number of bytes a member
	// (or a gzip file read into memory to be decompressed) will take in
	// memory before they are read, and with own, the bytes
	// the walk itself holds at the moment (the archives it is inside,
	// which it cannot give back before it is out of them). It returns
	// the function that gives the bytes back (part of Member.Release).
	// It may wait, to bound the memory the members being read take
	// together, but not for own; an error stops the walk.
	Hold func(n, own int64) (release func(), err error)
}

// nest ties the bytes of an archive held in memory to its members: they
// are given back when the walk is out of it and every member read in
// place from them is released.
type nest struct {
	mu      sync.Mutex
	n       int
	release func()
}

func (r *nest) add() {
	r.mu.Lock()
	r.n++
	r.mu.Unlock()
}

func (r *nest) done() {
	r.mu.Lock()
	r.n--
	last := r.n == 0
	r.mu.Unlock()
	if last && r.release != nil {
		r.release()
	}
}

// wrap makes a member's release also release its share of the archive
// it is in.
func (r *nest) wrap(release func()) func() {
	r.add()
	var once sync.Once
	return func() {
		once.Do(func() {
			if release != nil {
				release()
			}
			r.done()
		})
	}
}

// Walk calls fn for every file of the archive r (whose Kind is k, as
// Detect gives it, and whose name is name), in the order the archive
// stores them, and skip for every member left out. An archive inside it
// is opened in turn, its members' paths then beginning with its own
// ("a.zip/b.tar/c.pdf"), down to opts.MaxDepth; a deeper one is skipped.
// The bounds of e (MaxMemberBytes, MaxArchiveBytes) hold for the whole
// walk. fn owns each Member: it calls Release, when set, once it no longer
// needs the bytes, and may do so after Walk returns. An error from fn
// stops the walk and is returned; an archive that cannot be read gives an
// error wrapping ErrArchive, after the members before the damage (of a
// gzip file that holds one file: after what was decompressed of that file
// before the damage, as a member whose Repaired says so), and one
// stopped by MaxArchiveBytes an error wrapping ErrLimit. Both wrap the
// error of go-fast-core that names their kind (gofastcore.ErrMalformed,
// gofastcore.ErrLimitExceeded), as Skipped.Err does for a member.
func (e *Extractor) Walk(ctx context.Context, k Kind, name string, r io.ReaderAt, size int64, opts WalkOptions,
	fn func(Member) error, skip func(Skipped)) error {
	if !k.IsArchive() {
		return fmt.Errorf("gofast: %s is not an archive: %w", name, ErrArchive)
	}
	w := &archiveWalker{ctx: ctx, maxMember: resolve(e.MaxMemberBytes, DefaultMaxMemberBytes),
		left: resolve(e.MaxArchiveBytes, DefaultMaxArchiveBytes), hold: opts.Hold, clock: memberclock.From(ctx)}
	if w.clock != nil && w.hold != nil {
		w.hold = func(n, own int64) (func(), error) {
			began := time.Now()
			release, err := opts.Hold(n, own)
			w.clock.Waited(time.Since(began))
			return release, err
		}
	}
	maxDepth := int(resolve(int64(opts.MaxDepth), 4))
	var walk func(k Kind, name, prefix string, r io.ReaderAt, size int64, depth int, parent *nest) error
	walk = func(k Kind, name, prefix string, r io.ReaderAt, size int64, depth int, parent *nest) error {
		err := w.walk(k.Format, r, size, name, func(m Member) error {
			m.Path = prefix + m.Path
			if parent != nil {
				m.Release = parent.wrap(m.Release)
			}
			mk := Detect(m.Path, "", m.R, m.Size)
			if !mk.IsArchive() {
				return fn(m)
			}
			if depth+1 >= maxDepth {
				if m.Release != nil {
					m.Release()
				}
				skip(Skipped{Path: m.Path, Reason: fmt.Sprintf("an archive nested more than %d deep", maxDepth), Limit: true, Err: gofastcore.ErrLimitExceeded})
				return nil
			}
			inner := &nest{n: 1, release: m.Release}
			w.own += m.held
			err := walk(mk, m.Path, m.Path+"/", m.R, m.Size, depth+1, inner)
			w.own -= m.held
			inner.done()
			if errors.Is(err, ErrArchive) {
				// A damaged archive inside: what was read of it stands.
				skip(Skipped{Path: m.Path, Reason: err.Error(), Err: gofastcore.ErrMalformed})
				return nil
			}
			return err
		}, func(s Skipped) {
			s.Path = prefix + s.Path
			skip(s)
		})
		if errors.Is(err, errBudget) {
			return fmt.Errorf("gofast: %s: %v (%d bytes): %w", name, errBudget, resolve(e.MaxArchiveBytes, DefaultMaxArchiveBytes), ErrLimit)
		}
		return err
	}
	return walk(k, name, "", r, size, 0, nil)
}

// ErrLimit wraps a walk stopped by MaxArchiveBytes. It wraps
// gofastcore.ErrLimitExceeded.
var ErrLimit error = &kindError{"gofast: archive bound reached", gofastcore.ErrLimitExceeded}

// resolve applies the Limits convention: zero is def, negative no bound.
func resolve(v, def int64) int64 {
	switch {
	case v == 0:
		return def
	case v < 0:
		return math.MaxInt64
	}
	return v
}
