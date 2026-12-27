// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

// Command gofast extracts documents of every format the go-fast libraries
// read (PDF, XPS and OpenXPS; Word, Excel, PowerPoint and Visio, 2007 and
// later and 97-2003; OpenDocument; RTF; email, calendars and contact
// lists; HTML, XHTML, Markdown, text, EPUB, CSV, TSV, Jupyter notebooks,
// JSON, YAML, saved web pages (MHTML) and subtitles; XML of any schema)
// into their shared document model and prints them as JSON, Markdown or plain text. It opens
// zip, tar and gzip archives, and reads many files in parallel.
//
//	gofast [flags] file-or-directory...
//
// A directory stands for the files in it and below it whose extension is
// one of those formats or an archive's (.zip, .tar, .tgz, .gz); symbolic
// links in it are not followed. One with no such file is said so, and is
// not a failure. A file
// named on the command line is read whatever its name: its format is
// decided by its extension when that is one of those formats (an Office
// 97-2003 extension by the bytes), and otherwise by its bytes. "-" is
// standard input, decided by its bytes alone.
//
// Each file of an archive is a document of its own, named by the archive
// and its path inside it ("data.zip/reports/q3.pdf"); archives inside
// archives are opened too, down to -max-depth. Embedded documents (a PDF
// attached to a message, a workbook in a presentation, a zip attached to a
// message) are read by whichever library reads their format, and come
// with the document that holds them.
//
// When the inputs come to one file that is not an archive (one file
// named, or a directory that holds one), the JSON is indented; otherwise,
// and for standard input, each document is one line (JSON Lines), in the
// order of the inputs and of the members in each archive, whatever order
// the workers finish in.
// -dir writes each document to a file of its own instead, in a tree
// that mirrors the inputs. Only documents go to standard output:
// everything said about them goes to standard error, and the exit status
// is 1 if any input or member could not be read. A member of an archive
// that no library reads (a picture, other binary data) is skipped, with
// a note: that is not a failure.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"math"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/go-fast-docs/go-fast"
	gofastcore "github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/imagefile"
	gofastxml "github.com/go-fast-docs/go-fast-xml"
	"github.com/go-fast-docs/go-fast/internal/memberclock"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	// After the first interrupt, the next one ends the process at once.
	context.AfterFunc(ctx, stop)
	os.Exit(run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// config is what the flags set.
type config struct {
	format    string
	output    string
	dir       string
	jobs      int
	jobsSet   bool          // -j was given
	timeout   time.Duration // how long one file may take; 0: no limit
	quiet     bool
	opts      gofastcore.Options
	render    gofastcore.RenderOptions
	separate  bool             // -children=separate
	pictures  *imagefile.Saver // -images files; nil without
	envelope  bool             // -envelope
	extractor *gofast.Extractor
	maxDepth  int
	maxMemory int64
	maxInput  int64 // bytes of standard input or a pipe read into memory
}

// run is the command: it reads args and writes documents to stdout and
// messages to stderr, and returns the exit status.
func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("gofast", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var (
		format      = flags.String("format", "json", "what to print: json, markdown, html or text")
		output      = flags.String("o", "", "write to this file instead of standard output")
		dir         = flags.String("dir", "", "write each document to a file of its own in this directory, in a tree that mirrors the inputs (name.ext.json, .md, .html or .txt)")
		jobs        = flags.Int("j", runtime.NumCPU(), "files read at once; with more than one, each is read by one worker. Without -j, one file alone that is not an archive (a gzip file is one) or a mailbox is read with all the processors its library can use")
		cells       = flags.Bool("cells", false, "report what the cells of a spreadsheet hold besides what they show: formulas, types and stored values")
		rounded     = flags.Bool("rounded", false, "write numbers of a spreadsheet and of charts as the document shows them, rounded by their formats, and not with every digit they are stored with")
		password    = flags.String("password", "", "password of an encrypted file, and of encrypted files embedded in it")
		passwordEnv = flags.String("password-env", "", "the name of an environment variable that holds the password, which keeps it off the command line, where other users of the machine can see it")
		charset     = flags.String("charset", "", "the character set (shift_jis, gbk, windows-1250, ...) of text that declares none and whose set is not recognised from its bytes: such text files are refused without it, and text in messages has U+FFFD. It never overrides a set the input declares or one recognised from its bytes; the -charset of gofasthtml and gofastxml is another thing, the encoding of every input, which does")
		maxInput    = flags.Int64("max-input-bytes", 0, "size of a file read, or of an archive member (0: each library's default; -1: no limit); also the bound on standard input and pipes, which are read into memory (0: 1 GiB)")
		maxDecoded  = flags.Int64("max-decoded-bytes", 0, "decompressed bytes read from a file and the files embedded in it; each library counts what its format expands (0: each library's default; -1: no limit)")
		maxText     = flags.Int64("max-text-bytes", 0, "bytes of text a document and the files embedded in it may hold (0: the default, 256 MiB and 8 times the size of the file; -1: no limit)")
		maxDepth    = flags.Int("max-depth", 0, "how deeply archives inside archives, and embedded documents, are followed (0: the default, 4). The -max-depth of gofasthtml is another thing, how deeply elements may nest, which this command leaves at its default")
		maxMember   = flags.Int64("max-member-bytes", 0, "bytes of one archive member decompressed (0: the default, 1 GiB; -1: no limit)")
		maxArchive  = flags.Int64("max-archive-bytes", 0, "bytes decompressed from one archive and the archives in it (0: the default, 64 GiB; -1: no limit)")
		maxMemory   = flags.Int64("max-memory-bytes", 0, "bytes of decompressed archive members held at once by all the workers together (0: the default, 4 GiB; -1: no limit); one member larger than it is still read, alone")
		xmlAttrs    = flags.Bool("xml-attributes", true, "in XML read generically (no profile fits), make each attribute a note; -xml-attributes=false leaves them out, for data-style XML")
		timeout     = gofastcore.AddTimeoutFlag(flags, "An archive's member is a file. The wait for standard input or a pipe does not count")
		envelope    = flags.Bool("envelope", false, "for programs: write a JSON line for each document and each failure, in order, naming the path given: {\"path\":...,\"document\":{...}} (with -format markdown, html or text, \"markdown\", \"html\" or \"text\" and a string), {\"path\":...,\"error\":{\"kind\":...,\"message\":...}}, or {\"path\":...,\"skipped\":...} for what gave no document and is not a failure (an archive member no library reads, a tar hard link to a member read under its own name, a directory with no file of a known format); messages still go to standard error")
		quiet       = flags.Bool("quiet", false, "say nothing about files that were read or skipped; failures are still reported, and a directory with no file of a known format is still named")
		showVersion = flags.Bool("version", false, "print the version and exit")
	)
	var xmlProfiles fileList
	flags.Var(&xmlProfiles, "xml-profile", "a go-fast-xml profile file (JSON, see go-fast-xml's PROFILE_FORMAT.md), tried before the built-in profiles and chosen, as they are, by the root element; may be given more than once")
	gofastcore.AddSpansFlag(flags, "")
	pictures := imagefile.AddFlags(flags, "with -dir, the folder is images in it")
	renderFlags := gofastcore.AddRenderFlags(flags)
	keys := gofastcore.AddKeyFlag(flags)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: gofast [flags] file-or-directory...")
		fmt.Fprintln(stderr, "Extracts files of every go-fast format, and the files in zip, tar and gzip archives. A directory stands for the files in it and below it.")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *showVersion {
		fmt.Fprintln(stdout, "gofast", moduleVersion())
		return 0
	}
	fail := func(format string, args ...any) int {
		fmt.Fprintf(stderr, "gofast: "+format+"\n", args...)
		return 2
	}
	if flags.NArg() == 0 {
		flags.Usage()
		return 2
	}
	if extensions[*format] == "" {
		return fail("unknown format %q: json, markdown, html or text", *format)
	}
	if *output != "" && *dir != "" {
		return fail("-o and -dir cannot be used together")
	}
	if *envelope && *dir != "" {
		return fail("-envelope and -dir cannot be used together")
	}
	if *jobs < 1 {
		return fail("-j wants at least 1")
	}
	if *timeout < 0 {
		return fail("-timeout wants 0 (no limit) or more, not %v", *timeout)
	}
	if *passwordEnv != "" {
		if *password != "" {
			return fail("-password and -password-env cannot be used together")
		}
		v, ok := os.LookupEnv(*passwordEnv)
		if !ok {
			return fail("-password-env: %s is not set", *passwordEnv)
		}
		*password = v
	}
	c := &config{format: *format, output: *output, dir: *dir, jobs: *jobs, timeout: *timeout, quiet: *quiet, envelope: *envelope, maxDepth: *maxDepth,
		maxMemory: *maxMemory, maxInput: *maxInput,
		extractor: &gofast.Extractor{MaxMemberBytes: *maxMember, MaxArchiveBytes: *maxArchive, Charset: *charset}}
	if c.maxMemory == 0 {
		c.maxMemory = 4 << 30
	}
	if !*xmlAttrs {
		c.extractor.XMLAttributes = gofastxml.AttributesNone
	}
	for _, name := range xmlProfiles {
		p, err := loadProfile(name)
		if err != nil {
			return fail("-xml-profile %s: %v", name, err)
		}
		c.extractor.XMLProfiles = append(c.extractor.XMLProfiles, p)
	}
	var err error
	if c.opts.Images, c.pictures, err = pictures.Output(imagefile.Target{Format: *format, File: *output, Dir: *dir}, renderFlags); err != nil {
		return fail("%v", err)
	}
	c.opts.Spans, c.opts.Cells, c.opts.Rounded, c.opts.Password, c.opts.Keys = renderFlags.Spans(*format), *cells, *rounded, *password, keys.Keys()
	c.opts.Limits = gofastcore.Limits{MaxInputBytes: *maxInput, MaxDecodedBytes: *maxDecoded, MaxTextBytes: *maxText,
		MaxDepth: *maxDepth}
	c.opts.Child = c.extractor.Child
	if c.jobs > 1 {
		// The files are read in parallel: a library that would also
		// read the pages of one in parallel reads them one at a time,
		// but where there is one file only (oneFile).
		c.opts.Workers = 1
	}
	renderFlags.Apply(&c.render)
	c.separate = renderFlags.Separate()
	if c.format == "json" || c.render.Children || c.separate {
		// Where -children=false leaves the embedded files out, the text drawn
		// in the pictures that stand for them is given.
		c.opts.ChildReads = c.extractor.ChildReads(&c.opts)
	}
	flags.Visit(func(f *flag.Flag) { c.jobsSet = c.jobsSet || f.Name == "j" })

	inputs, status := collect(flags.Args(), stderr, c.envelope)
	if len(inputs) == 0 {
		return max(status, 1)
	}
	if s := c.process(ctx, inputs, stdin, stdout, stderr); s > status {
		status = s
	}
	return status
}

// input is a file to read: named on the command line or found in a
// directory named there.
type input struct {
	path string // as given, or found
	rel  string // its path under -dir: slash-separated
	std  bool   // standard input
	err  error  // with -envelope, what kept the path from being read
	note string // a directory that stands for no file: what is said of it
}

// collect makes the list of inputs.
func collect(args []string, stderr io.Writer, envelope bool) ([]input, int) {
	var inputs []input
	status := 0
	// With -envelope a path that cannot be read is an input that is its
	// error, so that its line stands in order with the others.
	failed := func(path string, err error) {
		if envelope {
			inputs = append(inputs, input{path: path, err: err})
			return
		}
		fmt.Fprintf(stderr, "gofast: %v\n", err)
		status = 1
	}
	for _, arg := range args {
		if arg == "-" {
			inputs = append(inputs, input{path: "-", rel: "stdin", std: true})
			continue
		}
		info, err := os.Stat(arg)
		if err != nil {
			failed(arg, err)
			continue
		}
		if !info.IsDir() {
			inputs = append(inputs, input{path: arg, rel: filepath.Base(arg)})
			continue
		}
		var found []input
		unread := false // something in it could not be listed
		err = filepath.WalkDir(arg, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				unread = true
				if envelope {
					found = append(found, input{path: p, err: err})
					return nil
				}
				fmt.Fprintf(stderr, "gofast: %v\n", err)
				status = 1
				return nil
			}
			// Office keeps a lock file named "~$..." beside an open file.
			// Only regular files: a symbolic link is not followed, to a
			// file or to a directory, so that a directory never stands
			// for a file outside it, or for one file twice.
			if d.Type().IsRegular() && gofast.KnownExtension(d.Name()) && !strings.HasPrefix(d.Name(), "~$") {
				rel, err := filepath.Rel(arg, p)
				if err != nil {
					rel = filepath.Base(p)
				}
				found = append(found, input{path: p, rel: filepath.ToSlash(rel)})
			}
			return nil
		})
		if err != nil {
			unread = true
			failed(arg, err)
		}
		if len(found) == 0 && !unread {
			// Nothing to read is said, in the directory's turn; it is not a
			// failure of reading.
			found = append(found, input{path: arg, note: "no file of a known format in " + arg})
		}
		sort.Slice(found, func(i, j int) bool { return found[i].path < found[j].path })
		inputs = append(inputs, found...)
	}
	return inputs, status
}

// task is one document to read, or one thing to report in its place.
type task struct {
	seq     int
	display string // the name messages give it
	name    string // Source.Name
	rel     string // its path under -dir
	file    string // the file it is, "" for standard input and what an archive holds
	kind    gofast.Kind
	r       io.ReaderAt
	size    int64
	done    func() // when the task is finished with r
	// unpacked is how long the member took to unpack, which is part of
	// the time it may take (-timeout).
	unpacked time.Duration
	err      error // the task is this error, reported in its place
	// repaired is what was assumed to read the member (gofast.Member's
	// Repaired): the document says so with the warning input.repaired.
	repaired string
	note     string // the task is this note, reported in its place: something skipped, which is not a failure
	alone    bool   // nothing else is read: its library may use all the processors
	input    bool   // the note is of an input (a directory with nothing to read), said whole and under -quiet too
}

// result is a task read.
type result struct {
	task
	doc *gofastcore.Document
	err error
}

// process reads the inputs with c.jobs workers and writes the documents
// in order, and returns the exit status.
func (c *config) process(ctx context.Context, inputs []input, stdin io.Reader, stdout, stderr io.Writer) int {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	start := time.Now()

	// One file that is not an archive, and not standard input: its JSON
	// is indented.
	single := len(inputs) == 1 && !inputs[0].std && inputs[0].note == "" && c.dir == ""
	if single {
		if k, ok := kindOfFile(inputs[0].path); !ok || k.IsArchive() {
			single = false
		}
	}

	// The output is opened before anything is read: a file that cannot
	// be written (-o in a directory that does not exist) ends the run
	// here, not after every input was read for nothing. A file made
	// here that nothing is written to is removed at the end.
	w := newWriter(c, stdout, stderr, single)
	defer w.close()
	if w.err != nil {
		fmt.Fprintf(stderr, "gofast: writing: %v\n", w.err)
		return 1
	}

	window := make(chan struct{}, 4*c.jobs) // tasks between the producer and the writer
	tasks := make(chan task)
	results := make(chan result, c.jobs)
	mem := newMemory(ctx, c.maxMemory)

	go c.produce(ctx, inputs, stdin, tasks, window, mem)

	var wg sync.WaitGroup
	for range c.jobs {
		wg.Go(func() {
			for t := range tasks {
				results <- c.extract(ctx, t)
			}
		})
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	pending := map[int]result{}
	next := 0
	for r := range results {
		pending[r.seq] = r
		for {
			r, ok := pending[next]
			if !ok {
				break
			}
			delete(pending, next)
			next++
			w.write(r)
			<-window
		}
	}
	if ctx.Err() != nil {
		fmt.Fprintln(stderr, "gofast: interrupted")
		w.status = 1
	}
	if err := w.close(); err != nil {
		fmt.Fprintf(stderr, "gofast: writing: %v\n", err)
		return 1
	}
	if !c.quiet {
		skipped := ""
		if w.skipped > 0 {
			skipped = fmt.Sprintf(", %d skipped", w.skipped)
		}
		// The Python and Node packages read this line, and "gofast:
		// interrupted" directly before it, to tell a run that came to its
		// end from one that was ended (_complete and complete there).
		documents := "documents"
		if w.documents == 1 {
			documents = "document"
		}
		fmt.Fprintf(stderr, "gofast: %d %s, %d not read%s, in %.1fs\n", w.documents, documents, w.failures, skipped, time.Since(start).Seconds())
	}
	return w.status
}

// kindOfFile detects the kind of a file named on the command line.
func kindOfFile(p string) (gofast.Kind, bool) {
	f, err := os.Open(p)
	if err != nil {
		return gofast.Kind{}, false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return gofast.Kind{}, false
	}
	return gofast.Detect(p, "", f, st.Size()), true
}

// oneFile reports whether inputs hold one file to read and no more,
// standard input and the only file of a directory included.
func oneFile(inputs []input) bool {
	n := 0
	for _, in := range inputs {
		if in.err == nil && in.note == "" {
			n++
		}
	}
	return n == 1
}

// mailbox reports whether r, which is of kind k, is a mailbox, as
// go-fast-email tells one: it holds many messages, as an archive holds
// many files.
func mailbox(k gofast.Kind, r io.ReaderAt) bool {
	var head [5]byte
	n, _ := r.ReadAt(head[:], 0)
	return k.Library == gofast.LibEmail && string(head[:n]) == "From "
}

// produce turns the inputs into tasks, in order: a file is one task, an
// archive one task for each of its members.
func (c *config) produce(ctx context.Context, inputs []input, stdin io.Reader, tasks chan<- task, window chan struct{}, mem *memory) {
	defer close(tasks)
	alone := !c.jobsSet && oneFile(inputs)
	seq := 0
	send := func(t task) bool {
		select {
		case window <- struct{}{}:
		case <-ctx.Done():
			if t.done != nil {
				t.done()
			}
			return false
		}
		t.seq = seq
		seq++
		select {
		case tasks <- t:
			return true
		case <-ctx.Done():
			// The writer waits for every sequence number it was given.
			if t.done != nil {
				t.done()
			}
			t.err, t.r, t.done = ctx.Err(), nil, nil
			tasks <- t
			return false
		}
	}
	for _, in := range inputs {
		if ctx.Err() != nil {
			return
		}
		if in.err != nil {
			if !send(task{display: in.path, err: in.err}) {
				return
			}
			continue
		}
		if in.note != "" {
			if !send(task{display: in.path, note: in.note, input: true}) {
				return
			}
			continue
		}
		r, size, closeFn, err := open(in, stdin, c.maxInput)
		if err != nil {
			if !send(task{display: in.path, err: err}) {
				return
			}
			continue
		}
		k := gofast.Detect(in.path, "", r, size)
		if in.std {
			k = gofast.Detect("", "", r, size)
		}
		name := filepath.Base(in.path)
		if !k.IsArchive() {
			file := in.path
			if in.std {
				file = ""
			}
			if !send(task{display: in.path, name: name, rel: in.rel, file: file, kind: k, r: r, size: size, done: closeFn, alone: alone && !mailbox(k, r)}) {
				return
			}
			continue
		}
		// The archive's file stays open until its last member is read.
		refs := &refCount{close: closeFn}
		refs.add()
		// Unpacking a member is part of the time it may take: the walk
		// leaves out one that passes it there (memberclock).
		wctx, clock := ctx, (*memberclock.Clock)(nil)
		if c.timeout > 0 {
			clock = &memberclock.Clock{Limit: c.timeout, Err: &gofastcore.TimeoutError{Limit: c.timeout}}
			wctx = memberclock.With(ctx, clock)
		}
		err = c.extractor.Walk(wctx, k, in.path, r, size, gofast.WalkOptions{MaxDepth: c.maxDepth, Hold: mem.hold},
			func(m gofast.Member) error {
				release := m.Release
				mk := gofast.Detect(m.Path, "", m.R, m.Size)
				if mk.Library == "" {
					// A member no library reads (a picture in a zip of a
					// site) is skipped, with a note: nothing that could be
					// read is lost, so it is no failure.
					if release != nil {
						release()
					}
					if !send(task{display: in.path + "/" + m.Path, note: noLibrary}) {
						return ctx.Err()
					}
					return nil
				}
				refs.add()
				ok := send(task{display: in.path + "/" + m.Path, name: name + "/" + m.Path, rel: in.rel + "/" + m.Path,
					kind: mk, r: m.R, size: m.Size, repaired: m.Repaired, unpacked: clock.Used(), done: func() {
						if release != nil {
							release()
						}
						refs.done()
					}})
				if !ok {
					return ctx.Err()
				}
				return nil
			},
			func(s gofast.Skipped) {
				// What was assumed of its name is said with the reason:
				// there is no document to carry the warning.
				reason := s.Reason
				if s.Repaired != "" {
					reason += " (" + s.Repaired + ")"
				}
				t := task{display: in.path + "/" + s.Path, err: &notRead{reason: reason, kind: s.Err}}
				if clock != nil && s.Err == clock.Err {
					t.err = s.Err
				}
				if s.Note {
					t.err, t.note = nil, reason
				}
				send(t)
			})
		refs.done()
		if err != nil && ctx.Err() == nil {
			if !send(task{display: in.path, err: err}) {
				return
			}
		}
	}
}

// noLibrary is the note for an archive member that no library reads:
// what Detect gives the zero Kind for, which is binary input (images,
// audio, executables).
const noLibrary = "binary data, which no library reads"

// notRead is the error of an archive member that was not read. It wraps
// the error of go-fast-core that says what kind of reason it is
// (gofast.Skipped.Err), if any, so that -envelope names the kind as it
// does for a file a library refuses.
type notRead struct {
	reason string
	kind   error
}

func (e *notRead) Error() string { return "not read: " + e.reason }
func (e *notRead) Unwrap() error { return e.kind }

// open opens an input for reading at any offset: a regular file in
// place; standard input, a pipe or a device read into memory, up to
// maxInput bytes (0: 1 GiB; negative: no bound).
func open(in input, stdin io.Reader, maxInput int64) (io.ReaderAt, int64, func(), error) {
	limit := maxInput
	switch {
	case limit == 0:
		limit = 1 << 30
	case limit < 0:
		limit = math.MaxInt64 - 1
	}
	readAll := func(r io.Reader) (io.ReaderAt, int64, func(), error) {
		b, err := io.ReadAll(io.LimitReader(r, limit+1))
		if err != nil {
			return nil, 0, nil, err
		}
		if int64(len(b)) > limit {
			return nil, 0, nil, fmt.Errorf("larger than %d bytes, the bound on input read into memory (-max-input-bytes): %w", limit, gofastcore.ErrLimitExceeded)
		}
		return bytesAt(b), int64(len(b)), func() {}, nil
	}
	if in.std {
		return readAll(stdin)
	}
	f, err := os.Open(in.path)
	if err != nil {
		return nil, 0, nil, err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, 0, nil, err
	}
	if !st.Mode().IsRegular() {
		defer f.Close()
		return readAll(f)
	}
	return f, st.Size(), func() { f.Close() }, nil
}

// extractKind is gofast.Extractor.ExtractKind; a variable so that a test
// can see the options a file is read with.
var extractKind = (*gofast.Extractor).ExtractKind

// extract reads one task. The clock of -timeout starts here, when a worker
// takes the file, and not while the file waits for one; a member of an
// archive has used what its unpacking took.
func (c *config) extract(ctx context.Context, t task) (res result) {
	res.task = t
	if t.done != nil {
		defer t.done()
	}
	if t.err != nil || t.note != "" {
		return res
	}
	defer func() {
		// A library that panics on an input fails that input, not the
		// run.
		if p := recover(); p != nil {
			res.doc, res.err = nil, fmt.Errorf("panic: %v", p)
		}
	}()
	o := c.opts
	o.Name = t.name
	if t.alone {
		o.Workers = 0
	}
	fctx, timed := gofastcore.StartFile(ctx, c.timeout, t.unpacked)
	res.doc, res.err = extractKind(c.extractor, fctx, t.kind, "", t.r, t.size, &o)
	if res.err = timed(res.err); res.err != nil {
		res.doc = nil
	}
	if res.doc != nil && t.repaired != "" {
		res.doc.Warn(gofastcore.SeverityWarning, gofastcore.WarnInputRepaired, t.repaired)
	}
	if res.doc != nil && c.format == "json" {
		// A document that cannot be written fails by itself, as one that
		// cannot be read, and nothing of it goes out.
		if err := canWrite(res.doc); err != nil {
			res.doc, res.err = nil, fmt.Errorf("the document cannot be written as JSON: %w", err)
		}
	}
	if res.doc != nil && (c.pictures != nil || (c.format == "markdown" || c.format == "html") && t.file != "") {
		// Before the document waits for its turn, so that what waits holds
		// no pictures; and before it is written, so that it links to none
		// that is not there.
		if err := c.savePictures(res.doc, t); err != nil {
			res.doc, res.err = nil, err
		}
	}
	return res
}

// savePictures saves the pictures of doc, those its output has, and puts
// their addresses in place of their bytes. Those that lie beside a page,
// it gives the way to them from the output.
func (c *config) savePictures(doc *gofastcore.Document, t task) error {
	file, to := "", ""
	if c.output != "" {
		to = filepath.Dir(c.output)
	}
	if c.dir != "" {
		var err error
		if file, err = outputPath(c.dir, t.rel, extensions[c.format]); err != nil {
			return err
		}
		to = filepath.Dir(file)
	}
	if (c.format == "markdown" || c.format == "html") && t.file != "" {
		if err := imagefile.Beside(doc, t.file, to); err != nil {
			return err
		}
	}
	return c.pictures.Save(doc, file)
}

// refCount closes an archive's file when its members are all read.
type refCount struct {
	n     atomic.Int64
	close func()
}

func (r *refCount) add() { r.n.Add(1) }
func (r *refCount) done() {
	if r.n.Add(-1) == 0 && r.close != nil {
		r.close()
	}
}

// memory bounds the bytes of decompressed members held at once.
type memory struct {
	ctx  context.Context
	mu   sync.Mutex
	cond *sync.Cond
	used int64
	cap  int64
}

func newMemory(ctx context.Context, limit int64) *memory {
	m := &memory{ctx: ctx, cap: limit}
	m.cond = sync.NewCond(&m.mu)
	// A cancelled run wakes whoever waits.
	context.AfterFunc(ctx, func() {
		m.mu.Lock()
		m.cond.Broadcast()
		m.mu.Unlock()
	})
	return m
}

// hold waits until n bytes fit beside what others hold (own is what the
// caller itself holds, which it cannot give back while it waits), takes
// them, and returns the function that gives them back. More than the
// bound is taken when nothing else is held, so a large member is read
// alone. It gives up when the run is cancelled.
func (m *memory) hold(n, own int64) (func(), error) {
	if m.cap < 0 {
		return func() {}, nil
	}
	m.mu.Lock()
	for m.used-own > 0 && m.used > m.cap-min(n, m.cap) && m.ctx.Err() == nil {
		m.cond.Wait()
	}
	if err := m.ctx.Err(); err != nil {
		m.mu.Unlock()
		return nil, err
	}
	m.used += n
	m.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			m.mu.Lock()
			m.used -= n
			m.cond.Broadcast()
			m.mu.Unlock()
		})
	}, nil
}

// writer writes documents in order.
type writer struct {
	c         *config
	stderr    io.Writer
	out       *bufio.Writer
	file      *outFile // -o
	single    bool
	written   int
	documents int
	failures  int
	skipped   int // notes: what gave no document and is not a failure
	status    int
	paths     map[string]string // files written under -dir: by pathKey, the path as written
	closed    bool
	err       error
	html      *gofastcore.HTMLStream  // -format html to one output
	jsonOpts  *gofastcore.JSONOptions // indented for one input, else (or with -children=separate) one line per document
}

func newWriter(c *config, stdout, stderr io.Writer, single bool) *writer {
	w := &writer{c: c, stderr: stderr, single: single, paths: map[string]string{}}
	if single && !c.separate && !c.envelope {
		w.jsonOpts = &gofastcore.JSONOptions{Indent: "  "}
	}
	switch {
	case c.dir != "":
	case c.output != "":
		f, err := createOut(c.output)
		if err != nil {
			w.err = err
			return w
		}
		w.file, w.out = f, bufio.NewWriter(f)
	default:
		w.out = bufio.NewWriter(stdout)
	}
	if c.format == "html" && w.out != nil && !c.envelope {
		w.html = gofastcore.NewHTMLStream(w.out, &c.render, single && !c.separate)
	}
	return w
}

// write writes one result: a document, or what went wrong with it.
func (w *writer) write(r result) {
	if r.err == nil && r.task.err != nil {
		r.err = r.task.err
	}
	if r.note != "" {
		w.skipped++
		switch {
		case r.input:
			// Said even under -quiet: without it a run given only such
			// a directory would end with no word and no document.
			fmt.Fprintf(w.stderr, "gofast: %s\n", r.note)
		case !w.c.quiet:
			fmt.Fprintf(w.stderr, "%s: %s\n", r.display, r.note)
		}
		if w.c.envelope && w.err == nil {
			w.err = w.envelopeLine(r.display, "skipped", gofastcore.AppendJSONString(nil, r.note, nil))
			w.mark()
		}
		return
	}
	if r.err != nil {
		if !errors.Is(r.err, context.Canceled) {
			fmt.Fprintf(w.stderr, "%s: %v\n", r.display, r.err)
			if w.c.envelope && w.err == nil {
				b := append([]byte(nil), `{"kind":`...)
				b = gofastcore.AppendJSONString(b, errorKind(r.err), nil)
				b = append(b, `,"message":`...)
				b = gofastcore.AppendJSONString(b, r.err.Error(), nil)
				w.err = w.envelopeLine(r.display, "error", append(b, '}'))
				w.mark()
			}
		}
		w.failures++
		w.status = 1
		return
	}
	if w.err != nil {
		return
	}
	if !w.c.quiet {
		if note := r.doc.Remarks("-max-archive-bytes=Extractor.MaxArchiveBytes", "-max-decoded-bytes", "-max-text-bytes"); note != "" {
			fmt.Fprintf(w.stderr, "%s: %s\n", r.display, note)
		}
	}
	if w.c.dir != "" {
		if err := w.writeFile(r); err != nil {
			fmt.Fprintf(w.stderr, "%s: %v\n", r.display, err)
			w.failures++
			w.status = 1
			return
		}
		w.documents++
		return
	}
	w.err = w.render(w.out, r, true)
	if w.mark(); w.err != nil {
		return
	}
	w.documents++
	w.written++
}

// mark has the file of -o hold what was written, up to here whole, unless
// there was an error: a run that is killed leaves the documents before.
func (w *writer) mark() {
	if w.file == nil || w.err != nil {
		return
	}
	if w.err = w.out.Flush(); w.err == nil {
		w.file.whole = w.file.size
	}
}

// render writes a document in the chosen format; between says whether to
// separate it from the documents before it in one stream. With
// -children=separate its embedded documents, at any depth, follow it as
// documents of their own, each traced to its place (Source.Origin): a
// JSON line each, and in text and Markdown after a blank line, the first
// line naming the child and its parent.
func (w *writer) render(out *bufio.Writer, r result, between bool) error {
	if w.c.envelope {
		docs := []*gofastcore.Document{r.doc}
		if w.c.separate {
			docs = r.doc.Separate()
		}
		for _, d := range docs {
			if err := w.envelopeDocument(r.display, d); err != nil {
				return err
			}
		}
		return nil
	}
	if w.c.format == "html" {
		return w.renderHTML(out, r, between)
	}
	if !w.c.separate {
		return w.renderOne(out, r.doc, r.display, between)
	}
	for i, d := range r.doc.Separate() {
		if i > 0 && w.c.format != "json" {
			if _, err := fmt.Fprintln(out); err != nil {
				return err
			}
		}
		if err := w.renderOne(out, d, r.display, between && i == 0); err != nil {
			return err
		}
	}
	return nil
}

// renderHTML is render for HTML: all that goes to one output is one page,
// and a file of its own holds a page of its own.
func (w *writer) renderHTML(out *bufio.Writer, r result, between bool) error {
	page, docs := w.html, []*gofastcore.Document{r.doc}
	if w.c.separate {
		docs = r.doc.Separate()
	}
	name := r.display
	if !between {
		page, name = gofastcore.NewHTMLStream(out, &w.c.render, len(docs) == 1), ""
	}
	for i, d := range docs {
		if i > 0 {
			name = "" // an embedded document begins with the line that names it
		}
		if err := page.Write(d, name); err != nil {
			return err
		}
	}
	if between {
		return nil
	}
	return page.Close()
}

// renderOne writes one document; between says whether to separate it,
// under its display name, from the documents before it in one stream.
func (w *writer) renderOne(out *bufio.Writer, doc *gofastcore.Document, display string, between bool) error {
	switch w.c.format {
	case "json":
		if err := doc.WriteJSON(out, w.jsonOpts); err != nil {
			return err
		}
		return out.WriteByte('\n')
	case "markdown":
		if between && !w.single {
			if w.written > 0 {
				fmt.Fprintln(out)
			}
			fmt.Fprintf(out, "<!-- %s -->\n\n", strings.ReplaceAll(display, "--", "- -"))
		}
		if err := doc.WriteMarkdown(out, &w.c.render); err != nil {
			return err
		}
		_, err := fmt.Fprintln(out)
		return err
	default:
		if between && !w.single {
			if w.written > 0 {
				fmt.Fprintln(out)
			}
			fmt.Fprintf(out, "==> %s <==\n", display)
		}
		if err := doc.WriteText(out, &w.c.render); err != nil {
			return err
		}
		_, err := fmt.Fprintln(out)
		return err
	}
}

// envelopeDocument writes doc as one line of -envelope: under
// "document" its JSON, or under "markdown", "html" or "text" its rendering
// as a string.
func (w *writer) envelopeDocument(path string, doc *gofastcore.Document) error {
	if w.c.format == "json" {
		if err := w.envelopeStart(path, "document"); err != nil {
			return err
		}
		if err := doc.WriteJSON(w.out, nil); err != nil {
			return err
		}
		_, err := w.out.WriteString("}\n")
		return err
	}
	var sb strings.Builder
	var err error
	switch w.c.format {
	case "markdown":
		err = doc.WriteMarkdown(&sb, &w.c.render)
	case "html":
		err = doc.WriteHTML(&sb, &w.c.render)
	default:
		err = doc.WriteText(&sb, &w.c.render)
	}
	if err != nil {
		return err
	}
	return w.envelopeLine(path, w.c.format, gofastcore.AppendJSONString(nil, sb.String(), nil))
}

// envelopeLine writes {"path":path,"key":value} and a line end to the
// output.
func (w *writer) envelopeLine(path, key string, value []byte) error {
	if w.out == nil {
		return nil
	}
	if err := w.envelopeStart(path, key); err != nil {
		return err
	}
	_, err := w.out.Write(append(value, '}', '\n'))
	return err
}

// envelopeStart writes what comes before the value of an envelope line.
func (w *writer) envelopeStart(path, key string) error {
	b := append([]byte(nil), `{"path":`...)
	b = gofastcore.AppendJSONString(b, path, nil)
	b = append(b, `,"`...)
	b = append(b, key...)
	_, err := w.out.Write(append(b, `":`...))
	return err
}

// errorKind names what went wrong in an -envelope error, from the errors
// every library returns (go-fast-core's Err values), "not_found" for a
// path that does not exist, and "failed" for any other, such as a file
// that cannot be opened. This command's own bounds (on an archive, on a
// member, on nesting, on standard input) wrap ErrLimitExceeded, a
// damaged archive or member ErrMalformed and an encrypted member
// ErrPasswordRequired, so that they are named as a library's are.
func errorKind(err error) string {
	switch {
	case errors.Is(err, gofastcore.ErrPasswordRequired):
		return "password_required"
	case errors.Is(err, gofastcore.ErrWrongPassword):
		return "wrong_password"
	case errors.Is(err, gofastcore.ErrKeyRequired):
		return "key_required"
	case errors.Is(err, gofastcore.ErrLimitExceeded):
		return "limit_exceeded"
	case errors.Is(err, gofastcore.ErrUnsupported):
		return "unsupported"
	case errors.Is(err, gofastcore.ErrMalformed):
		return "malformed"
	case errors.Is(err, fs.ErrNotExist):
		return "not_found"
	}
	return "failed"
}

var extensions = map[string]string{"json": ".json", "markdown": ".md", "html": ".html", "text": ".txt"}

// writeFile writes a document to its file under -dir.
func (w *writer) writeFile(r result) error {
	p, err := outputPath(w.c.dir, r.rel, extensions[w.c.format])
	if err != nil {
		return err
	}
	// Why the file is not the one the document's name gives, if it is
	// not: said once the file is written.
	var why []string
	if shortened(r.rel) {
		why = append(why, fmt.Sprintf("its name is longer than a file's may be (%d bytes are kept of each name, with a mark of the whole)", maxElement))
	}
	// Two documents may come to one file: the same name under two
	// directories given, one archive given twice, a member's name twice
	// in an archive; and names that differ only in case are one file on
	// Windows and macOS. The second gets a number.
	if first, taken := w.paths[pathKey(p)]; taken {
		same := "another document's file has the same name"
		if first != p {
			same += " but for case"
		}
		for i := 2; ; i++ {
			q := strings.TrimSuffix(p, extensions[w.c.format]) + fmt.Sprintf("~%d", i) + extensions[w.c.format]
			if _, taken := w.paths[pathKey(q)]; !taken {
				p = q
				break
			}
		}
		why = append(why, same)
	}
	w.paths[pathKey(p)] = p
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := createDoc(p)
	if err != nil {
		return err
	}
	bw := bufio.NewWriter(f)
	err = w.render(bw, r, false)
	if e := bw.Flush(); err == nil {
		err = e
	}
	if err := f.close(err); err != nil {
		return err
	}
	if len(why) > 0 {
		fmt.Fprintf(w.stderr, "%s: written to %s, as %s\n", r.display, p, strings.Join(why, ", and "))
	}
	return nil
}

// maxElement is the longest name, in bytes, that outputPath gives a
// directory or a file before the extension: file systems take 255 bytes
// (or 255 UTF-16 units) for a name, and the extension and a number
// ("~2") come after it. A zip member's name may be 65,535 bytes.
const maxElement = 200

// shortened reports whether outputPath shortens an element of rel.
func shortened(rel string) bool {
	for el := range strings.SplitSeq(filepath.ToSlash(rel), "/") {
		if len(el) > maxElement {
			return true
		}
	}
	return false
}

// shorten cuts a name longer than maxElement bytes to that length: its
// start, cut between characters, then "~" and the CRC-32 of the whole
// name in hexadecimal, so that two long names with one start stay two
// files.
func shorten(el string) string {
	if len(el) <= maxElement {
		return el
	}
	cut := maxElement - 9
	for cut > 0 && !utf8.RuneStart(el[cut]) {
		cut--
	}
	return fmt.Sprintf("%s~%08x", el[:cut], crc32.ChecksumIEEE([]byte(el)))
}

// outputPath is the file a document whose path under -dir is rel is
// written to: inside dir whatever rel says, with names every system can
// create (no characters Windows forbids, no trailing dot or space, no
// device name such as CON or NUL, no name longer than maxElement bytes).
func outputPath(dir, rel, ext string) (string, error) {
	var parts []string
	for el := range strings.SplitSeq(filepath.ToSlash(rel), "/") {
		switch el {
		case "", ".":
			continue
		case "..":
			el = "_"
		}
		el = strings.Map(func(r rune) rune {
			if r < 0x20 || r == 0x7f || strings.ContainsRune(`<>:"\|?*`, r) {
				return '_'
			}
			return r
		}, el)
		if t := strings.TrimRight(el, ". "); t != el {
			el = t + "_"
		}
		if reserved(el) {
			el = "_" + el
		}
		parts = append(parts, shorten(el))
	}
	if len(parts) == 0 {
		parts = []string{"document"}
	}
	p := filepath.Join(append([]string{dir}, parts...)...) + ext
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	absP, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	if r, err := filepath.Rel(absDir, absP); err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%s is outside %s", path.Clean(rel), dir)
	}
	return p, nil
}

// pathKey is what makes two output files one: their names, without
// case where the file system ignores it.
func pathKey(p string) string {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		return strings.ToLower(p)
	}
	return p
}

// reserved reports whether a name is a Windows device name, with or
// without an extension.
func reserved(name string) bool {
	base, _, _ := strings.Cut(strings.ToUpper(name), ".")
	switch base {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	return len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) && base[3] >= '1' && base[3] <= '9'
}

// close flushes and closes the output; it may be called more than once.
func (w *writer) close() error {
	if w.closed {
		return w.err
	}
	w.closed = true
	if w.html != nil && w.err == nil {
		w.err = w.html.Close()
		w.mark()
	}
	if w.out != nil {
		if err := w.out.Flush(); err != nil && w.err == nil {
			w.err = err
		}
	}
	if w.file != nil {
		if err := w.file.close(); err != nil && w.err == nil {
			w.err = err
		}
	}
	return w.err
}

// bytesAt reads from a byte slice.
type bytesAt []byte

func (b bytesAt) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 {
		return 0, errors.New("negative offset")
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

// moduleVersion is the version this command was built from.
func moduleVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

// fileList is a flag that may be given more than once.
type fileList []string

func (f *fileList) String() string { return strings.Join(*f, ",") }

func (f *fileList) Set(v string) error {
	*f = append(*f, v)
	return nil
}

// loadProfile reads a go-fast-xml profile file.
func loadProfile(name string) (*gofastxml.Profile, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return gofastxml.LoadProfile(f)
}
