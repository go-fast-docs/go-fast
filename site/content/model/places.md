---
title: Places and citations
weight: 5
description: Where a block stands in its file, and how to cite it.
---

Every block that has a place in the file says so in `loc`. With it, an answer that was built from a document can show the page, the cells or the paragraph it came from.

What `loc` holds depends on the format, because each has its own way to say where something is:

| Format | What a place is |
|---|---|
| PDF, XPS, slides | a box on the page or slide: `bbox` |
| Spreadsheets | a range of cells: `range` |
| Word, OpenDocument text, web pages, Markdown, RTF, mail, XML | bytes in the file: `offset` and `length` |
| Word 97 to 2003 | characters in the text: `chars` and `chars_length` |

The page, sheet or slide itself is the part that the block is in, by its `number` and `name`.

## A box on a page

```json {filename="report.pdf: parts[0].blocks[2]"}
{
  "kind": "paragraph",
  "text": "The library had 18,240 visitors in 2025, more than in any year before. Most of them came on Saturdays, and one in three was a child.",
  "origin": "inferred",
  "loc": {"bbox": {"x0": 72, "y0": 177.2, "x1": 447.4, "y1": 202.2}}
}
```

`x0` and `y0` are the top left corner, `x1` and `y1` the bottom right one. They are counted from the top left corner of the page, in the units of the part's `width` and `height`. For PDF that is the point, 1/72 inch.

To mark the block on a picture of the page, multiply by the width of the picture divided by the `width` of the part.

## A range of cells

```json {filename="visitors.xlsx: parts[0].blocks[0].loc"}
{"range": "A1:C4"}
```

## Bytes in a file

```json {filename="notice.html: parts[0].blocks[1]"}
{
  "kind": "paragraph",
  "text": "We are open from Tuesday to Saturday, 10:00 to 18:00.",
  "loc": {"offset": 105, "length": 87, "anchor": "week"}
}
```

The bytes from 105 on, 87 of them, are the element that the block was made from:

```sh {run=true}
tail -c +106 notice.html | head -c 87
```

```html {output=true filename="Output"}
<p id="week">We are open from <strong>Tuesday to Saturday</strong>, 10:00 to 18:00.</p>
```

A Word document is a zip file with XML files inside. There the bytes are those of the file named in `path`, or in the `path` of the part if `loc` has none.

## Fields of a place

| Field | Type | Meaning |
|---|---|---|
| `bbox` | object | A box on the page: `x0`, `y0`, `x1`, `y1`. |
| `range` | string | A range of cells, such as `A1:C4`. |
| `page` | number | For a Word or OpenDocument text: the page that the block was on when the file was last saved, where the file records it. Another program can break the pages elsewhere. |
| `page_label` | string | The page as a reader cites it, such as `xii`, where the file states it: the labels of a PDF file, or the pages of the printed edition of an e-book. |
| `path` | string | The file inside the package that the bytes are in, where it is not the `path` of the part. |
| `offset`, `length` | number | The bytes. No `offset` means 0. |
| `chars`, `chars_length` | number | The characters. No `chars` means 0. |
| `anchor` | string | A name that the file itself gives the block, such as the `id` of an HTML element. |
| `element` | string | The path of the XML element, such as `article/body/sec/p`. |

## Keep the place in Markdown

If you cut the Markdown into pieces for a search index, `-loc-markers` writes the place of each block on a line before it:

```sh {run=true}
gofast -format markdown -loc-markers report.pdf | head -n 8
```

```markdown {output=true filename="Output"}
<!-- loc page 1 bbox=72,102.8,289.39,126.8 -->

# Annual report 2025

<!-- loc page 1 bbox=72,149.2,130.69,165.2 -->

# Visitors
```

A renderer does not show these lines, and your program can read them.
