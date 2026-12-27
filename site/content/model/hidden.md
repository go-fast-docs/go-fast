---
title: Hidden and stored content
weight: 7
description: Content that a file holds and does not show, how it is marked, and how to leave it out.
---

A file can hold more than it shows: a hidden row, a paragraph switched off, a comment in the HTML, the code of a macro. go-fast gives all of it and marks it, so that you decide what to use.

## Hidden: `display`

This paragraph of [notice.html](../../samples/notice.html) has the attribute `hidden`, and a browser does not show it:

```json {filename="notice.html: parts[0].blocks[4]"}
{
  "kind": "paragraph",
  "text": "Draft: closed on 2 May.",
  "display": "hidden",
  "loc": {"offset": 327, "length": 37}
}
```

| `display` | What the file declares |
|---|---|
| `hidden` | The content is switched off: hidden text, a hidden row, sheet, slide or layer. |
| `no_ink` | The text is drawn with no paint. The text layer of a scanned PDF page is made this way. |
| `hidden+no_ink` | Both. |

If only some of the words of a paragraph are hidden, a [span](../spans/) says which. If only some rows or columns of a table are, its `display` list does.

**Only what the file declares is marked.** White text on a white page has no mark, and neither has text that is too small to read. No `display` therefore does not promise that a reader saw the text.

Markdown, HTML and text contain hidden content as well. `-exclude-display` leaves it out:

```sh {run=true}
gofast -format text -exclude-display notice.html
```

```text {output=true filename="Output"}
Opening hours

We are open from Tuesday to Saturday, 10:00 to 18:00.

Reading room

Day	Hours
Tuesday	10:00 to 20:00
```

`-exclude-display=hidden` leaves out what is hidden and keeps `no_ink`, and so the text of scanned pages.

## Stored: `attrs.stored`

Some content is not meant for a reader at all. It has a `stored` attribute that says what it is:

```json {filename="notice.html: parts[0].blocks[5]"}
{
  "kind": "note",
  "text": "Check the holidays before printing.",
  "loc": {"offset": 365, "length": 44},
  "attrs": {"stored": "markup_comment"}
}
```

Markdown, HTML and text leave stored content out. `-stored` adds all of it, and `-stored=macro,markup_comment` adds the kinds you name.

What belongs to the file and to no page or sheet is in a part of the kind `stored`, which is the last one. The rest stands where it belongs, marked in the same way.

| `attrs.stored` | What it is |
|---|---|
| `macro` | The code of a macro or script. It is given as text, and never run. |
| `markup_comment` | A comment in HTML or XML. |
| `structured_data` | Data that a web page carries for programs, such as JSON-LD. |
| `stylesheet` | A style sheet. |
| `element_data` | A code or keyword in an attribute of an element. |
| `field_code` | The instruction of a field, such as `MERGEFIELD Name`. |
| `form_field` | A field of a form that no page shows. |
| `document_variable` | A variable of a Word document. |
| `custom_property` | A property that the author or a program added. |
| `custom_xml` | XML data that an Office file carries. |
| `building_block` | A piece of text kept to be inserted, such as AutoText. |
| `defined_name` | A name that a workbook gives to cells or a formula. |
| `pivot_cache` | The records behind a pivot table whose source is gone. |
| `linked_data` | A copy of data from an outside source. |
| `shape_data` | The data that a shape of a drawing carries. |
| `master` | A layout or master page that no slide uses; only with `-unused-masters`, an option of the commands `gofastooxml`, `gofastmsbin` and `gofastodf`. |
| `manifest_item` | A file that an e-book lists and no chapter shows. |
| `outside_parts` | Text of a message outside its parts. |
| `after_end` | Data after the end of the file. |
