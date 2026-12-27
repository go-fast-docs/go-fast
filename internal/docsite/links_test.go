// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package docsite

import (
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	linkRE    = regexp.MustCompile(`\]\(([^)\s]+)\)|link="([^"]+)"`)
	headingRE = regexp.MustCompile(`(?m)^#{2,6} (.+)$`)
)

// TestLinks follows each link between the pages of the site, with its
// anchor, and to the sample files.
func TestLinks(t *testing.T) {
	pages := map[string]map[string]bool{} // address: anchors
	links := map[string][]string{}        // address: links
	err := filepath.WalkDir(content, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		name, _ := filepath.Rel(content, p)
		address := "/" + strings.TrimSuffix(strings.TrimSuffix(filepath.ToSlash(name), ".md"), "_index")
		if !strings.HasSuffix(address, "/") {
			address += "/"
		}
		text := string(b)
		all, err := blocks(text)
		if err != nil {
			return err
		}
		for i := len(all) - 1; i >= 0; i-- { // what stands in code is no link
			text = text[:all[i].start] + text[all[i].end:]
		}
		pages[address] = map[string]bool{"": true}
		for _, m := range headingRE.FindAllStringSubmatch(text, -1) {
			pages[address][slug(m[1])] = true
		}
		for _, m := range linkRE.FindAllStringSubmatch(text, -1) {
			links[address] = append(links[address], m[1]+m[2])
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	samples := Samples()
	for from, list := range links {
		for _, l := range list {
			u, err := url.Parse(l)
			if err != nil {
				t.Errorf("%s: %v", from, err)
				continue
			}
			if u.Host != "" {
				continue
			}
			to := from
			if u.Path != "" {
				to = path.Join(from, u.Path)
				if name, ok := strings.CutPrefix(to, "/samples/"); ok {
					if samples[name] == nil {
						t.Errorf("%s: %s is no sample file", from, l)
					}
					continue
				}
				to = strings.TrimSuffix(to, "/") + "/"
			}
			if anchors, ok := pages[to]; !ok {
				t.Errorf("%s: %s leads to no page", from, l)
			} else if !anchors[u.Fragment] {
				t.Errorf("%s: %s leads to no heading", from, l)
			}
		}
	}
}

// slug is the anchor of a heading: the one it names, {#so}, or else the one
// Hugo gives it.
func slug(heading string) string {
	if _, own, ok := strings.Cut(heading, " {#"); ok {
		return strings.TrimSuffix(own, "}")
	}
	var b strings.Builder
	for _, r := range strings.ToLower(heading) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r == '-', r == '_', r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		}
	}
	return b.String()
}
