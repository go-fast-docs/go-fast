// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

// Command samples writes the sample files of the documentation to a
// folder, for the site to offer them:
//
//	go run ./internal/docsite/samples site/static/samples
package main

import (
	"fmt"
	"os"

	"github.com/go-fast-docs/go-fast/internal/docsite"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: samples DIR")
		os.Exit(2)
	}
	if err := docsite.WriteSamples(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "samples:", err)
		os.Exit(1)
	}
}
