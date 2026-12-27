// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"io"
	"math"
	"time"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// canWrite returns the error go-fast-core's WriteJSON would give for doc,
// which is written a piece at a time: after its first bytes went out it is
// too late to find that the document has a time JSON does not hold, a
// number that is not finite or a kind that is none. A document that
// writable does not vouch for is written to nowhere, to find out.
func canWrite(doc *gofastcore.Document) error {
	if writable(doc, 0) {
		return nil
	}
	return doc.WriteJSON(io.Discard, nil)
}

// writable reports whether nothing in doc can fail to be written. What can
// is its times, its numbers that are not whole, and the enums that have no
// text for some value; a test goes through the model for anything else of
// those types. depth is how deep in other documents doc is: one among its
// own children never ends.
func writable(doc *gofastcore.Document, depth int) bool {
	if depth > 100 || !holds(doc.Metadata.Created) || !holds(doc.Metadata.Modified) || !known(doc.Warnings) ||
		doc.Source.Origin != nil && !finite(&doc.Source.Origin.Loc) {
		return false
	}
	for i := range doc.Outline {
		if math.IsNaN(doc.Outline[i].Y * 0) {
			return false
		}
	}
	var name [32]byte              // on the stack, where a function for all enums would not keep it
	good := gofastcore.KindInvalid // or the kind of the block before, which has a text
	for i := range doc.Parts {
		p := &doc.Parts[i]
		if _, err := p.Kind.AppendText(name[:0]); err != nil {
			return false
		}
		if math.IsNaN(p.Width*0+p.Height*0) || !known(p.Warnings) {
			return false
		}
		for k := range p.Blocks {
			b := &p.Blocks[k]
			if b.Kind != good || good == gofastcore.KindInvalid {
				if _, err := b.Kind.AppendText(name[:0]); err != nil {
					return false
				}
				good = b.Kind
			}
			if !finite(&b.Loc) || b.Table != nil && !writableTable(b.Table) {
				return false
			}
			if b.Image != nil && b.Image.Crop != nil {
				if c := b.Image.Crop; math.IsNaN(c.Left*0 + c.Top*0 + c.Right*0 + c.Bottom*0) {
					return false
				}
			}
		}
	}
	for _, child := range doc.Children {
		if child != nil && !writable(child, depth+1) {
			return false
		}
	}
	return true
}

func writableTable(t *gofastcore.Table) bool {
	for _, locs := range [][]gofastcore.Location{t.RowLocs, t.ColLocs} {
		for i := range locs {
			if !finite(&locs[i]) {
				return false
			}
		}
	}
	var name [32]byte
	var good gofastcore.CellType
	for i := range t.Cells {
		if kind := t.Cells[i].Type; i == 0 || kind != good {
			if _, err := kind.AppendText(name[:0]); err != nil {
				return false
			}
			good = kind
		}
	}
	return true
}

// holds reports whether JSON holds t.
func holds(t time.Time) bool {
	var b [64]byte
	_, err := t.AppendText(b[:0])
	return err == nil
}

// known reports whether each of ws has a severity there is.
func known(ws []gofastcore.Warning) bool {
	var name [32]byte
	for i := range ws {
		if _, err := ws[i].Severity.AppendText(name[:0]); err != nil {
			return false
		}
	}
	return true
}

// finite reports whether the numbers of the box of l are: infinity and
// NaN, and nothing else, give NaN here.
func finite(l *gofastcore.Location) bool {
	return !math.IsNaN(l.BBox.X0*0 + l.BBox.Y0*0 + l.BBox.X1*0 + l.BBox.Y1*0)
}
