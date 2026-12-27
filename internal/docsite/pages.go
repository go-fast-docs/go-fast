// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

// Package docsite holds the sample files of the documentation site (the
// folder site) and, in its test, the check that every example of the
// site's pages gives what the page shows.
//
// A fenced code block of a page is checked where its attributes say so:
//
//   - {run=true}: a program (sh, python, js or go), run in a folder that
//     holds the sample files. What it writes to standard output must be
//     the next block marked {output=true}, if there is one before the
//     next program (filename there is the label that a reader sees). A line "..." there stands for any lines.
//   - {filename="report.docx: parts[0].blocks[2]"} on a json block: that
//     value of the JSON of a sample file, read with the flags in args.
//
// go test ./internal/docsite -update writes what is shown anew.
package docsite

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// A block is one fenced code block of a page.
type block struct {
	line       int // of the opening fence, from 1
	lang       string
	attrs      map[string]string
	text       string // without the fences, each line with its newline
	start, end int    // of text in the page
}

var (
	fenceRE = regexp.MustCompile("^```([a-z]+)(?:[ \t]*\\{(.*)\\})?[ \t]*$")
	attrRE  = regexp.MustCompile(`([a-z]+)=(?:"([^"]*)"|([a-z0-9]+))`)
)

// blocks returns the fenced code blocks of a page. A fence inside a
// list or a shortcode may be indented; one that is checked may not be.
func blocks(page string) ([]block, error) {
	var out []block
	var open *block
	pos := 0
	for i, line := range strings.SplitAfter(page, "\n") {
		bare := strings.TrimRight(line, "\n")
		switch {
		case open != nil && bare == "```":
			open.end = pos
			open.text = page[open.start:pos]
			out = append(out, *open)
			open = nil
		case open == nil && strings.HasPrefix(bare, "```"):
			m := fenceRE.FindStringSubmatch(bare)
			if m == nil {
				return nil, fmt.Errorf("line %d: a fence with no language, or one not understood: %s", i+1, bare)
			}
			open = &block{line: i + 1, lang: m[1], attrs: map[string]string{}, start: pos + len(line)}
			for _, a := range attrRE.FindAllStringSubmatch(m[2], -1) {
				open.attrs[a[1]] = a[2] + a[3]
			}
		}
		pos += len(line)
	}
	if open != nil {
		return nil, fmt.Errorf("line %d: a fence that is not closed", open.line)
	}
	return out, nil
}

// matches reports whether got is what a page shows, where a line "..."
// stands for any lines.
func matches(want, got string) bool {
	if !strings.Contains("\n"+want, "\n...\n") {
		return want == got
	}
	pieces := strings.Split("\n"+want, "\n...\n")
	got = "\n" + got
	if !strings.HasPrefix(got, pieces[0]) {
		return false
	}
	got = got[len(pieces[0]):]
	for i, p := range pieces[1:] {
		if i == len(pieces)-2 {
			return p == "" || strings.HasSuffix(got, "\n"+p)
		}
		at := strings.Index(got, "\n"+p+"\n")
		if at < 0 {
			return false
		}
		got = got[at+1+len(p):]
	}
	return true
}

// pick returns the value at a path such as parts[0].blocks[2] of a JSON
// document.
func pick(doc []byte, path string) (json.RawMessage, error) {
	v := json.RawMessage(doc)
	for step := range strings.FieldsFuncSeq(path, func(r rune) bool { return r == '.' || r == '[' || r == ']' }) {
		if i, err := strconv.Atoi(step); err == nil {
			var list []json.RawMessage
			if err := json.Unmarshal(v, &list); err != nil || i >= len(list) {
				return nil, fmt.Errorf("%s: no element %d", path, i)
			}
			v = list[i]
			continue
		}
		var object map[string]json.RawMessage
		if err := json.Unmarshal(v, &object); err != nil || object[step] == nil {
			return nil, fmt.Errorf("%s: no field %q", path, step)
		}
		v = object[step]
	}
	return v, nil
}

// width is the longest line layout makes of a value that could be split.
const width = 84

// layout writes a JSON value for a reader: a value that fits on a line is
// on one, and any other has a line for each of its members.
func layout(v json.RawMessage) (string, error) {
	var b strings.Builder
	if err := write(&b, v, "", 0); err != nil {
		return "", err
	}
	b.WriteByte('\n')
	return b.String(), nil
}

func write(b *strings.Builder, v json.RawMessage, indent string, used int) error {
	var one bytes.Buffer
	if err := json.Compact(&one, v); err != nil {
		return err
	}
	line := spaced(one.String())
	if c := line[0]; len(indent)+used+len(line) <= width || c != '{' && c != '[' {
		b.WriteString(line)
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(v))
	open, err := dec.Token()
	if err != nil {
		return err
	}
	inner := indent + "  "
	fmt.Fprintf(b, "%v\n", open)
	for i := 0; dec.More(); i++ {
		if i > 0 {
			b.WriteString(",\n")
		}
		b.WriteString(inner)
		n := 0
		if open == json.Delim('{') {
			key, err := dec.Token()
			if err != nil {
				return err
			}
			n, _ = fmt.Fprintf(b, "%q: ", key)
		}
		var m json.RawMessage
		if err := dec.Decode(&m); err != nil {
			return err
		}
		if err := write(b, m, inner, n+1); err != nil {
			return err
		}
	}
	b.WriteString("\n" + indent + string(rune(line[len(line)-1])))
	return nil
}

// spaced puts a space after each comma and colon of compact JSON that is
// not in a string.
func spaced(s string) string {
	var b strings.Builder
	quoted := false
	for i := 0; i < len(s); i++ {
		b.WriteByte(s[i])
		switch {
		case quoted && s[i] == '\\':
			i++
			b.WriteByte(s[i])
		case s[i] == '"':
			quoted = !quoted
		case !quoted && (s[i] == ',' || s[i] == ':'):
			b.WriteByte(' ')
		}
	}
	return b.String()
}
