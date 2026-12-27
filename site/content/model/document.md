---
title: Document and parts
weight: 1
description: The fields of a document, its source, metadata, outline, parts and embedded documents.
---

## Document

| Field | Type | Meaning |
|---|---|---|
| `schema_version` | string | The version of this form. |
| `source` | object | What was read: [Source](#source). |
| `metadata` | object | What the file says of itself: [Metadata](#metadata). |
| `outline` | array | The file's own table of contents: [Outline](#outline). |
| `parts` | array | The content: [Parts](#parts). Always there. |
| `children` | array | Embedded documents: [Children](#children). |
| `warnings` | array | [Warnings](../warnings/) about the file as a whole. |

## Source

```json {filename="message.eml: source"}
{"format": "eml", "name": "message.eml", "mime": "message/rfc822", "size": 8817}
```

| Field | Type | Meaning |
|---|---|---|
| `format` | string | The kind of file: `pdf`, `docx`, `eml` and so on. Left out only for an embedded document that was listed and not read. |
| `name` | string | The name of the file, attachment or archive member. |
| `mime` | string | The media type, where it is known. |
| `size` | number | The size in bytes. |
| `origin` | object | For an embedded document, where it stands in the document that holds it: [Children](#children). |

## Metadata

Metadata is what the file states. Nothing is guessed from the content, and dates are not corrected.

```json {filename="report.docx: metadata"}
{
  "title": "Annual report 2025",
  "authors": ["Harbour Street Library"],
  "language": "en-GB",
  "created": "2026-01-12T09:30:00Z"
}
```

| Field | Type | Meaning |
|---|---|---|
| `title` | string | The title. |
| `authors` | array of strings | One entry for each author that the file names. A format with a single field for all authors, such as PDF, gives that field as one entry. |
| `subject` | string | The subject. |
| `keywords` | array of strings | The keywords, by the same rule as `authors`. |
| `language` | string | The language, such as `en` or `pt-BR`. |
| `created`, `modified` | string | Dates, in the form of RFC 3339. |
| `application` | string | The program that made the file. |
| `encrypted` | boolean | `true` if the file was encrypted, and was opened. |
| `extra` | object of strings | What only this format has, such as the `from` and `to` of a message. The names are in lower case. |

## Outline

The outline is the table of contents that the file carries: the bookmarks of a PDF file, or the navigation of an e-book. A file without one has no `outline`.

```json {filename="report.pdf: outline"}
[
  {"title": "Visitors", "level": 1, "part": 1, "y": 142},
  {"title": "Plans for 2026", "level": 1, "part": 2, "y": 102}
]
```

| Field | Type | Meaning |
|---|---|---|
| `title` | string | The text of the entry. |
| `level` | number | How deep it stands, from 1. |
| `part` | number | The `number` of the part that it leads to. |
| `y` | number | How far down that part, in the units of its `height`. |

## Parts

A part is the natural unit of the format:

| `kind` | In |
|---|---|
| `page` | PDF, XPS |
| `sheet` | spreadsheets, CSV |
| `slide` | presentations |
| `chapter` | e-books |
| `message` | mail; a mailbox has one for each message |
| `body` | formats that have no such unit: Word, OpenDocument text, RTF, web pages, Markdown, plain text |
| `stored` | any format: what the file keeps and shows nowhere, such as the code of a macro. It is the last part: [Hidden and stored content](../hidden/) |

A Word document is one `body`, because the file does not hold its pages. They are made anew by each program that lays it out.

| Field | Type | Meaning |
|---|---|---|
| `kind` | string | One of the kinds above. |
| `number` | number | Its place in the file, from 1. |
| `name` | string | What people call it: the name of the sheet, the title of the slide, or the label of a page where that is not its number. |
| `path` | string | The file inside the package that it was read from, such as `word/document.xml`. |
| `width`, `height` | number | The size of a page or slide, for the [places](../places/) of its blocks. |
| `display` | string | Set if the file declares the whole part [hidden](../hidden/). |
| `blocks` | array | The content, in reading order: [Blocks](../blocks/). Always there. |
| `warnings` | array | [Warnings](../warnings/) about this part. |

## Children

A document inside another is read too: an attachment, a workbook in a Word document, a file in a PDF portfolio. Each is a whole document in `children`, with children of its own if it has any. The attachment of [message.eml](../../samples/message.eml) is a workbook:

```json {filename="message.eml: children[0].source"}
{
  "format": "xlsx",
  "name": "visitors.xlsx",
  "mime": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
  "size": 6005,
  "origin": {"part": 1, "loc": {"offset": 585, "length": 8220}}
}
```

The block that stands for an embedded document in its parent, if there is one, has its number in `attrs.child`.

`origin` says where the document stands in its parent:

| Field | Type | Meaning |
|---|---|---|
| `part` | number | The `number` of the part that holds it. Left out if it belongs to no part. |
| `loc` | object | Its [place](../places/) there. |
| `path` | string | With `-children=separate`: its number among the children, such as `2`, or `2.1` for a child of a child. |
| `parent` | string | With `-children=separate`: the name of the document that holds it. |

`-children=separate` writes each embedded document after its parent, as a document of its own. This suits an index in which every attachment is an entry.
