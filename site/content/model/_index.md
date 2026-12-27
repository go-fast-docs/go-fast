---
title: Document model
weight: 2
cascade:
  type: docs
description: The JSON that gofast gives for every kind of file, and how to read it.
---

Every file, whatever its kind, becomes a **document** of the same form. A document has **parts**: the pages of a PDF file, the sheets of a workbook, the slides of a presentation. A part has **blocks**: headings, paragraphs, list items, tables, pictures, notes. A program that reads this form reads every format.

```text
document
├── source       the file: its format, name and size
├── metadata     title, authors, dates, language
├── outline      the file's own table of contents
├── parts        pages, sheets, slides, chapters, messages, or one body
│   ├── blocks       the content, in reading order
│   └── warnings     what went wrong in this part
├── children     embedded documents, such as attachments: each a whole document
└── warnings     what went wrong for the file as a whole
```

## A whole document

This is all that `gofast` gives for a small web page, [notice.html](../samples/notice.html):

```sh {run=true}
gofast notice.html
```

```json {output=true filename="Output"}
{
  "schema_version": "0.5",
  "source": {
    "format": "html",
    "name": "notice.html",
    "mime": "text/html",
    "size": 426
  },
  "metadata": {
    "title": "Opening hours",
    "language": "en"
  },
  "parts": [
    {
      "kind": "body",
      "number": 1,
      "blocks": [
        {
          "kind": "heading",
          "level": 1,
          "text": "Opening hours",
          "loc": {
            "offset": 82,
            "length": 22
          }
        },
        {
          "kind": "paragraph",
          "text": "We are open from Tuesday to Saturday, 10:00 to 18:00.",
          "loc": {
            "offset": 105,
            "length": 87,
            "anchor": "week"
          }
        },
        {
          "kind": "caption",
          "text": "Reading room",
          "loc": {
            "offset": 201,
            "length": 31
          }
        },
        {
          "kind": "table",
          "table": {
            "header_rows": 1,
            "rows": [
              [
                "Day",
                "Hours"
              ],
              [
                "Tuesday",
                "10:00 to 20:00"
              ]
            ],
            "row_locs": [
              {
                "offset": 233,
                "length": 35
              },
              {
                "offset": 269,
                "length": 48
              }
            ]
          },
          "loc": {
            "offset": 193,
            "length": 133
          }
        },
        {
          "kind": "paragraph",
          "text": "Draft: closed on 2 May.",
          "display": "hidden",
          "loc": {
            "offset": 327,
            "length": 37
          }
        },
        {
          "kind": "note",
          "text": "Check the holidays before printing.",
          "loc": {
            "offset": 365,
            "length": 44
          },
          "attrs": {
            "stored": "markup_comment"
          }
        }
      ]
    }
  ]
}
```

## Rules for a program that reads it

- **A field that has nothing to say is left out.** No `level` means that the block has none, and no `warnings` means that there are none. Only `parts`, `blocks` and `rows` are always there, as `[]` when they are empty.
- **Skip what you do not know.** A later version can add fields and kinds. Read a block of an unknown kind as a paragraph.
- **`schema_version` changes when a field goes away or its meaning changes**, not when one is added. It is `0.5` now.
- **Text is Unicode, in reading order**, with one space where a line was only wrapped. A `\n` is a line break that the author made.
- **The same file and the same options give the same document**, on every system and with any number of workers.

## The pages of this section

{{< cards >}}
{{< card link="document/" title="Document and parts" subtitle="Source, metadata, outline, parts and embedded documents." >}}
{{< card link="blocks/" title="Blocks" subtitle="Each kind of block, with an example." >}}
{{< card link="tables/" title="Tables and cells" subtitle="Rows, headers, merged cells, formulas and values." >}}
{{< card link="pictures/" title="Pictures" subtitle="What is said of a picture, and how to get its bytes." >}}
{{< card link="places/" title="Places and citations" subtitle="Where a block stands in the file." >}}
{{< card link="spans/" title="Formatting and links" subtitle="Bold, italic and links within a text." >}}
{{< card link="hidden/" title="Hidden and stored content" subtitle="What a file holds and does not show." >}}
{{< card link="warnings/" title="Warnings" subtitle="What was left out or repaired." >}}
{{< /cards >}}
