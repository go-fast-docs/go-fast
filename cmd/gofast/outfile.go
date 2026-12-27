// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
)

// writeOut writes to a file. A test puts a full disk in its place.
var writeOut = func(f *os.File, b []byte) (int, error) { return f.Write(b) }

// outFile is the file of -o, which holds whole documents and nothing
// else: after an error while writing, a full disk included, it is cut back
// to the end of the last whole one.
type outFile struct {
	f       *os.File
	created bool  // the file was not there before this run
	size    int64 // bytes written
	whole   int64 // those of whole documents, and of whole lines of -envelope
}

func createOut(name string) (*outFile, error) {
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	created := err == nil
	if errors.Is(err, fs.ErrExist) {
		// For writing only: with a pipe open for reading too, as os.Create
		// has it, the command would wait for ever on itself once the
		// pipe's reader had gone.
		f, err = os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o666)
	}
	if err != nil {
		return nil, err
	}
	return &outFile{f: f, created: created}, nil
}

func (o *outFile) Write(b []byte) (int, error) {
	n, err := writeOut(o.f, b)
	o.size += int64(n)
	return n, err
}

// close cuts off what is not whole and closes the file. One that this run
// made and wrote no document to is removed: no empty file is left where
// there was none.
func (o *outFile) close() error {
	var err error
	if o.size > o.whole {
		if info, e := o.f.Stat(); e == nil && info.Mode().IsRegular() { // not a pipe, or /dev/null
			err = o.f.Truncate(o.whole)
		}
	}
	if e := o.f.Close(); err == nil {
		err = e
	}
	if o.created && o.whole == 0 {
		os.Remove(o.f.Name())
	}
	return err
}

// docFile is a file of -dir, which holds one document. A new one is
// written beside its place, under another name, and takes its own once it
// is whole. One that is there is written to directly, as another in its
// place would not have its owner, its other names (hard links) or its
// access control list.
type docFile struct {
	f          *os.File
	path, temp string // temp is "" for a file that was there
}

func createDoc(name string) (*docFile, error) {
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_TRUNC, 0)
	if !errors.Is(err, fs.ErrNotExist) {
		return &docFile{f: f, path: name}, err
	}
	d := &docFile{path: name}
	for range 100 {
		d.temp = filepath.Join(filepath.Dir(name), fmt.Sprintf(".gofast-%08x.tmp", rand.Uint32()))
		if d.f, err = os.OpenFile(d.temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666); !errors.Is(err, fs.ErrExist) {
			break
		}
	}
	if p := (*fs.PathError)(nil); errors.As(err, &p) {
		p.Path = name // not the name of the file beside it
	}
	return d, err
}

func (d *docFile) Write(b []byte) (int, error) { return writeOut(d.f, b) }

// close ends the file: whole, or after the error err, with no part of the
// document in it. A file that was there is then empty.
func (d *docFile) close(err error) error {
	if err != nil && d.temp == "" {
		d.f.Truncate(0)
	}
	if e := d.f.Close(); err == nil {
		err = e
	}
	if d.temp == "" {
		return err
	}
	if err == nil {
		err = os.Rename(d.temp, d.path)
	}
	if err != nil {
		os.Remove(d.temp)
	}
	return err
}
