---
title: Blocks
weight: 2
description: Every kind of block, with an example, and every field a block can have.
---

A block is a piece of content that stands by itself, such as a paragraph or a table. It is never a piece of a line, and never cut because it is long.

## Kinds

| `kind` | What it is |
|---|---|
| `heading` | A heading, with its `level` from 1 to 6. |
| `paragraph` | A paragraph. |
| `list_item` | One item of a list. |
| `table` | A table: [Tables and cells](../tables/). |
| `image` | A picture: [Pictures](../pictures/). |
| `code` | Text that the file declares as code, exactly as it was written. |
| `quote` | A quotation. |
| `caption` | The caption of a table, a picture or a chart. |
| `footnote` | The text of a footnote or endnote. |
| `formula` | A formula, as LaTeX or text. |
| `note` | Something added to the content: a comment, a speaker's note, a text that was deleted. |
| `header`, `footer` | What is repeated at the top or bottom of the pages. |
| `thematic_break` | A break between two topics, such as `<hr>` in a web page. It has no text. |

### Heading

```json {filename="report.docx: parts[0].blocks[1]"}
{
  "kind": "heading",
  "level": 1,
  "text": "Visitors",
  "loc": {"offset": 552, "length": 105}
}
```

The number of a numbered heading is in `marker`: `"marker": "2.3"` and `"text": "Scope"` for *2.3 Scope*. A format with more than six levels has the real one in `attrs.level`.

### List item

```json {filename="report.docx: parts[0].blocks[8]"}
{
  "kind": "list_item",
  "level": 1,
  "text": "Lend tools and musical instruments",
  "ordered": true,
  "marker": "2.",
  "loc": {"offset": 2805, "length": 194}
}
```

Every item is a block. `level` says how deep it stands in the list, from 1. `marker` is the label that a reader sees, so a reference in the text to "item 2" or "clause 4.2" can be followed.

### Footnote

A footnote follows the block that refers to it. `marker` is its number or sign:

```json {filename="report.docx: parts[0].blocks[3]"}
{
  "kind": "footnote",
  "text": "Counted at the door; events in the courtyard are not included.",
  "marker": "1",
  "loc": {"path": "word/footnotes.xml", "offset": 433, "length": 150}
}
```

### Caption

```json {filename="notice.html: parts[0].blocks[2]"}
{"kind": "caption", "text": "Reading room", "loc": {"offset": 201, "length": 31}}
```

### Note

`attrs.type` says what kind of note it is. This is a word that somebody deleted from a Word document with tracked changes on. The paragraph before it has the text as it is with the changes accepted:

```json {filename="report.docx: parts[0].blocks[10]"}
{
  "kind": "note",
  "text": "March",
  "loc": {"offset": 3124, "length": 138},
  "attrs": {
    "author": "M. Lindqvist",
    "date": "2026-01-09T10:00:00Z",
    "type": "deletion"
  }
}
```

| `attrs.type` | What the text is |
|---|---|
| `comment` | A comment of a reviewer. |
| `deletion` | Text removed by a tracked change. |
| `speaker` | The speaker's notes of a slide. |
| `choices` | The values that a drop-down list offers, one for each line. |
| `attribute` | Text that a web page or XML file keeps in an attribute, such as `title`. |
| `picture_text` | The text drawn in a Windows drawing (WMF or EMF). |
| `headers` | The lines at the top of a message that a mail program does not show. |
| `field` | The instruction behind a field whose result is in the text. |
| `mime_preamble`, `mime_epilogue` | Text before and after the parts of a message. |

A comment and a deletion also have `author` and `date`, where the file gives them.

## Fields of a block

| Field | Type | Meaning |
|---|---|---|
| `kind` | string | One of the kinds above. |
| `level` | number | The level of a heading. The depth of a list item or a quotation. |
| `text` | string | The text. Left out for a table, a break, and a picture without a description. |
| `origin` | string | `inferred` if the kind was worked out from the layout: [Declared or inferred](#declared-or-inferred). |
| `display` | string | Set if the file declares the block [hidden](../hidden/), or a part of it. |
| `continued` | boolean | `true` if the block goes on from the last one of its kind in the part before: a paragraph that runs over two pages. |
| `ordered` | boolean | `true` for an item of a numbered list. |
| `marker` | string | The label in front of the block: `1.`, `(a)`, `2.3`. It is not in `text`. |
| `language` | string | The programming language of a `code` block, where the file names it. |
| `spans` | array | [Formatting and links](../spans/) within the text. |
| `table` | object | The table of a `table` block: [Tables and cells](../tables/). |
| `image` | object | The picture of an `image` block: [Pictures](../pictures/). |
| `loc` | object | Where the block stands in the file: [Places and citations](../places/). |
| `attrs` | object of strings | Facts that have no field of their own, such as `type` and `author` of a note. |

## Declared or inferred

A Word document says that a paragraph is a heading. Most PDF files do not: they say where each letter stands and how large it is. `origin` keeps the two apart. This heading was recognised from its size and place on the page:

```json {filename="report.pdf: parts[0].blocks[0]"}
{
  "kind": "heading",
  "level": 1,
  "text": "Annual report 2025",
  "origin": "inferred",
  "loc": {"bbox": {"x0": 72, "y0": 102.8, "x1": 289.39, "y1": 126.8}}
}
```

- No `origin` means that the file declares what the block is.
- `inferred` means that it was worked out from the layout. It is right most of the time, and not always.

There is no score between 0 and 1, because such a number would claim more than is known.
