// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofast_test

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/go-fast-docs/go-fast"
	"github.com/go-fast-docs/go-fast-core"
)

// Any input: its format is found from its bytes and its name.
func ExampleExtractor_Extract() {
	const file = "name,price\npen,2\nink,7\n"
	var e gofast.Extractor
	doc, err := e.Extract(context.Background(), strings.NewReader(file), int64(len(file)),
		&gofastcore.Options{Name: "prices.csv"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(doc.Source.Format)
	fmt.Println(doc.Markdown())
	// Output:
	// csv
	// ## prices
	//
	// |  |  |
	// | --- | --- |
	// | name | price |
	// | pen | 2 |
	// | ink | 7 |
}
