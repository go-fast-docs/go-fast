// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

// Command gogofast is the worker of bench.py for go-fast: it reads every file
// of a list in one process, WORKERS at a time, each with one worker of its
// own, as pytools.py does with the Python tools. MODE is what is asked for:
//
//	markdown  what gofast -format markdown writes with its default flags
//	text      what gofast -format text writes, as the tools that give text alone
//	all       the JSON with the data of the pictures, and formatting
//
//	gogofast MODE LIST OUTDIR WORKERS [TEXTDIR]
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	gofast "github.com/go-fast-docs/go-fast"
	gofastcore "github.com/go-fast-docs/go-fast-core"
)

type result struct {
	I     int     `json:"i"`
	S     float64 `json:"s"`
	Err   *string `json:"err"`
	Chars int     `json:"chars"`
	Blank bool    `json:"blank"`
}

func main() {
	mode, args := os.Args[1], os.Args[1:]
	list, err := os.ReadFile(args[1])
	check(err)
	out := args[2]
	workers, err := strconv.Atoi(args[3])
	check(err)
	textDir := ""
	if len(args) > 4 {
		textDir = args[4]
		check(os.MkdirAll(textDir, 0o755))
	}
	check(os.MkdirAll(out, 0o755))
	files := strings.Split(strings.TrimSpace(string(list)), "\n")
	x := &gofast.Extractor{}
	res := make([]result, len(files))
	var next atomic.Int64
	var wg sync.WaitGroup
	start := time.Now()
	for range workers {
		wg.Go(func() {
			for {
				i := int(next.Add(1)) - 1
				if i >= len(files) {
					return
				}
				res[i] = read(x, mode, i, files[i], textDir)
			}
		})
	}
	wg.Wait()
	s := time.Since(start).Seconds()
	var lines bytes.Buffer
	enc := json.NewEncoder(&lines)
	for _, r := range res {
		check(enc.Encode(r))
	}
	check(os.WriteFile(filepath.Join(out, "results.jsonl"), lines.Bytes(), 0o644))
	run, err := json.Marshal(map[string]any{"tool": "go-fast", "files": len(files), "workers": workers, "read_s": s})
	check(err)
	check(os.WriteFile(filepath.Join(out, "run.json"), run, 0o644))
}

func read(x *gofast.Extractor, mode string, i int, path, textDir string) result {
	b, err := os.ReadFile(path)
	check(err)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	t := time.Now()
	var text strings.Builder
	o := &gofastcore.Options{Workers: 1, Name: filepath.Base(path), Spans: mode != "text", Child: x.Child} // as the command sets them
	if mode == "all" {
		o.Images = gofastcore.ImagesData
	}
	if mode == "rounded" {
		o.Rounded = true
	}
	if mode == "cells" { // what each cell holds beside what it shows
		o.Cells = true
	}
	o.ChildReads = x.ChildReads(o)
	doc, err := x.Extract(ctx, bytes.NewReader(b), int64(len(b)), o)
	if err == nil {
		// Page headers and footers are written: the other tools give them, and cannot leave them out.
		opts := &gofastcore.RenderOptions{Children: true, Furniture: true}
		if mode == "visible" { // what the file marks hidden is left out, as some of the other tools do
			opts.ExcludeDisplay = gofastcore.DisplayHidden
		}
		switch mode {
		case "markdown", "visible", "rounded":
			err = doc.WriteMarkdown(&text, opts)
		case "text":
			err = doc.WriteText(&text, opts)
		case "all", "cells":
			err = json.NewEncoder(&text).Encode(doc)
		default:
			panic("no mode " + mode)
		}
	}
	r := result{I: i, S: time.Since(t).Seconds(), Chars: utf8.RuneCountInString(text.String()), Blank: strings.TrimSpace(text.String()) == ""}
	if err != nil {
		kind := "error"
		if errors.Is(err, context.DeadlineExceeded) {
			kind = "timeout"
		}
		r.Err = &kind
	} else if textDir != "" {
		check(os.WriteFile(filepath.Join(textDir, filepath.Base(path)+".txt"), []byte(text.String()), 0o644))
	}
	return r
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}
