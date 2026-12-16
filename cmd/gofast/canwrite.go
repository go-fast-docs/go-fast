package main

import (
	"io"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// canWrite returns the error go-fast-core's WriteJSON would give for doc,
// which is written a piece at a time: after its first bytes went out it is
// too late to find that the document has a time JSON does not hold, a
// number that is not finite or a kind that is none.
//
// It has WriteJSON write the document to nowhere, some blocks at a time,
// without the text of the blocks and the rows of the tables: strings,
// which can always be written, and nearly all there is to write.
func canWrite(doc *gofastcore.Document) error { return canWriteAt(doc, 0) }

func canWriteAt(doc *gofastcore.Document, depth int) error {
	if depth > 100 {
		return doc.WriteJSON(io.Discard, nil) // which finds a document among its own children
	}
	d := *doc
	d.Parts, d.Children = nil, nil
	if err := d.WriteJSON(io.Discard, nil); err != nil {
		return err
	}
	part := make([]gofastcore.Part, 1)
	d = gofastcore.Document{Parts: part}
	var blocks []gofastcore.Block
	for i := range doc.Parts {
		all := doc.Parts[i].Blocks
		for first := true; first || len(all) > 0; first = false {
			n := min(len(all), 256)
			blocks = append(blocks[:0], all[:n]...)
			all = all[n:]
			for k := range blocks {
				blocks[k].Text = ""
				if t := blocks[k].Table; t != nil {
					bare := *t
					bare.Rows = nil
					blocks[k].Table = &bare
				}
			}
			part[0] = doc.Parts[i]
			part[0].Blocks = blocks
			if err := d.WriteJSON(io.Discard, nil); err != nil {
				return err
			}
		}
	}
	for _, child := range doc.Children {
		if child == nil {
			continue
		}
		if err := canWriteAt(child, depth+1); err != nil {
			return err
		}
	}
	return nil
}
