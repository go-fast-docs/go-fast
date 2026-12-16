package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
)

// outFile is a file of -o or -dir. What is written goes to a file beside
// it, which takes its name once all of it is written (commit), so that an
// error while writing, a full disk included, leaves no cut document: what
// was there before stays as it was (abort).
//
// What cannot be replaced so is written to directly: what is no regular
// file (a pipe, /dev/null), and a file whose directory takes no new one.
type outFile struct {
	f       *os.File
	path    string // where it is to be
	temp    string // where it is written, "" if directly
	existed bool   // a file was there, which may be replaced
}

func createOut(name string) (*outFile, error) {
	o := &outFile{path: name}
	mode := fs.FileMode(0o666) // less the umask
	// A file that is there must be one that may be written.
	switch f, err := os.OpenFile(name, os.O_WRONLY, 0); {
	case err == nil:
		info, err := f.Stat()
		if err != nil {
			f.Close()
			return nil, err
		}
		if !info.Mode().IsRegular() {
			o.f = f
			return o, nil
		}
		f.Close()
		o.existed, mode = true, info.Mode().Perm()
		// Of a symbolic link, the file it leads to is replaced.
		if real, err := filepath.EvalSymlinks(name); err == nil {
			o.path = real
		}
	case !errors.Is(err, fs.ErrNotExist):
		return nil, err
	}
	var err error
	for range 100 {
		o.temp = filepath.Join(filepath.Dir(o.path), fmt.Sprintf(".gofast-%08x.tmp", rand.Uint32()))
		if o.f, err = os.OpenFile(o.temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode); !errors.Is(err, fs.ErrExist) {
			break
		}
	}
	if err == nil {
		if o.existed {
			o.f.Chmod(mode) // what the umask took
		}
		return o, nil
	}
	o.temp = ""
	if o.existed {
		o.f, err = os.OpenFile(o.path, os.O_WRONLY|os.O_TRUNC, 0)
	}
	if err != nil {
		var p *fs.PathError
		if errors.As(err, &p) {
			p.Path = name // not the name of the file beside it
		}
		return nil, err
	}
	return o, nil
}

func (o *outFile) Write(b []byte) (int, error) { return writeOut(o.f, b) }

// writeOut writes to a file. A test puts a full disk in its place.
var writeOut = func(f *os.File, b []byte) (int, error) { return f.Write(b) }

// commit puts the file in its place. If it cannot, it does as abort and
// returns why.
func (o *outFile) commit() error {
	if err := o.f.Close(); err != nil {
		o.remove()
		return err
	}
	if o.temp == "" {
		return nil
	}
	err := os.Rename(o.temp, o.path)
	if err != nil && o.existed {
		// A file that can be written and not replaced, as one mounted by
		// itself into a container.
		err = copyOut(o.temp, o.path)
		os.Remove(o.temp)
	} else if err != nil {
		os.Remove(o.temp)
	}
	return err
}

// abort gives up what was written.
func (o *outFile) abort() {
	o.f.Close()
	o.remove()
}

func (o *outFile) remove() {
	if o.temp != "" {
		os.Remove(o.temp)
	} else if o.existed {
		os.Truncate(o.path, 0) // written directly: no part of a document stays
	}
}

func copyOut(from, to string) error {
	src, err := os.Open(from)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.OpenFile(to, os.O_WRONLY|os.O_TRUNC, 0)
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, src)
	if e := dst.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Truncate(to, 0)
	}
	return err
}
