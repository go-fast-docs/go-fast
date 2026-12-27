---
title: Warnings
weight: 4
description: Every warning code of go-fast, what it means, and what you can do about it.
---

A [warning](../../model/warnings/) says what happened while a file was read. Compare the `code` in your program, and not the `message`. `severity` says how much it matters: with `info`, nothing is missing.

## Pages, sheets and slides

| `code` | Severity | What happened | What you can do |
|---|---|---|---|
| `part.failed` | error | A page, sheet or slide could not be read, or only in part. The others were read. | Look at the page in the program that made the file. |
| `part.no_text` | info | It has no text and no pictures. | Nothing: it is empty. |
| `part.image_only` | warning | It has pictures and no text, as a scan has. | [Send it to text recognition](../../guides/scans/). |
| `part.image_text` | info | It looks like a scan with a layer of recognised text. | Use the text, or recognise the page anew if it is poor. |

## Text

| `code` | Severity | What happened | What you can do |
|---|---|---|---|
| `text.tracked_changes` | info | The document has tracked changes. The text is as if all were accepted, and each deletion is a note. | Drop the notes of the type `deletion` if you do not want them. |
| `text.unmapped_glyphs` | warning | The file does not say which characters some shapes stand for. They are `U+FFFD`, or missing. | If there are many, use text recognition for the page. |
| `text.encoding_detected` | warning | The file does not declare its character set, and it was recognised from the bytes. | Nothing in most cases. Letters that look wrong mean another set. |
| `text.c1_read_as_windows_1252` | warning | Characters of a range that is hardly ever meant were read as those of windows-1252, such as `€`. | Nothing in most cases. |
| `text.control_characters_removed` | info | Control characters that mean nothing in text were removed. | Nothing. |
| `text.numbering_format_unknown` | warning | List numbers in a rare format were written as decimal numbers. | Nothing: the values are right. |
| `structure.heading_level_clamped` | info | Headings deeper than level 6 were given level 6. | The real level is in `attrs.level`. |

## Tables and pictures

| `code` | Severity | What happened | What you can do |
|---|---|---|---|
| `table.region_split` | info | An almost empty area of a sheet was given as several small tables. | Nothing. |
| `table.formula_no_value` | info | Cells have a formula and no stored result. They are empty. | Open and save the workbook in a spreadsheet program, which calculates them. |
| `image.unsupported_encoding` | warning | A picture is stored in a way that cannot be given as a file. It has no data. | Nothing. |
| `image.as_stored` | warning | A picture is given as it is stored, and the document shows it turned, mirrored or in other colours. | Turn it yourself if it matters. |

## The file

| `code` | Severity | What happened | What you can do |
|---|---|---|---|
| `input.repaired` | info, warning or error | Something in the file breaks the rules of its format, and was read all the same. | With `info`, nothing. Otherwise compare the document with the original if every word matters. |
| `input.stream_damaged` | warning or error | A file inside the file is damaged, such as the styles. | As above. |
| `input.unread_content` | warning | The file has something that go-fast does not read. The message says what, and how many. | Decide from the message if it matters to you. |
| `input.ambiguous` | warning | Programs can read this file as two different documents. | Do not trust a file from a stranger that says this. |
| `input.trailing_data` | info or warning | There is data after the end of the file. | Nothing. Its text is in the stored part. |
| `input.active_content` | info | The file has macros or scripts. They were not run. | Know it before a person opens the file. |
| `input.external_reference` | warning | The file refers to something outside itself, such as a picture on the web. It was not fetched. | Nothing. |
| `input.decrypted` | info | The file was encrypted, and was opened. | Nothing. |

## Embedded documents

| `code` | Severity | What happened | What you can do |
|---|---|---|---|
| `child.encrypted` | error | An embedded document is encrypted, and was not opened. | [Give the password](../../guides/encrypted/). |
| `child.unsupported` | warning | go-fast does not read this kind of file. | Take it out with another program. |
| `child.failed` | error or warning | An embedded document could not be read. | As for a damaged file. |
| `child.not_extracted` | warning | It is listed, and was not read, such as one that is too deep. | Raise `-max-depth` if you need it. |

## Limits

| `code` | Severity | What happened | What you can do |
|---|---|---|---|
| `limit.exceeded` | error | A [limit](../limits/) was reached. What comes after is missing, and the message says what. | Raise the limit that the message names, for this file. |
| `warnings.omitted` | the highest of those | There were more than 1,000 warnings. The rest are counted here. | Nothing. |

## Codes of one format

| `code` | What happened |
|---|---|
| `pdf.glyph_text_assumed` | A font does not say which characters it has. They were read from their codes. |
| `pdf.glyph_text_by_outline` | A font does not say which characters it has. They were recognised by their shapes, which are those of a known Arabic font. |
| `pdf.font_missing` | Text uses a font that the page does not define. |
| `pdf.content_stream_damaged`, `pdf.content_stream_unreadable` | The content of a page is damaged: read up to the damage, or not at all. |
| `pdf.content_bytes_skipped` | Bytes of a page that make no sense were skipped. |
| `pdf.object_unreadable` | An object of the file could not be read. |
| `pdf.page_tree_damaged` | The list of pages is damaged. Pages can be missing. |
| `pdf.xref_section_unreadable`, `pdf.xref_entry_unreadable` | The index of the file is damaged. |
| `pdf.string_undecryptable` | A text of an encrypted file could not be decrypted. |
| `xps.font_unreadable` | A font of an XPS file is missing. The text is given; its places are less exact. |
| `ooxml.integrity_mismatch` | An encrypted Office file was changed after it was encrypted, or is damaged. It was read. |
| `ooxml.table_flattened` | Tables nested very deeply were given as text. |
| `email.alternatives` | The message has its text in several forms, such as plain and HTML. The plain one is the message, and the others are in `children`. |
| `email.component_without_text` | An entry of a calendar has no text, and was left out. |
| `epub.encrypted` | A chapter is encrypted, and was not read. |
| `epub.non_linear` | A chapter is outside the reading order, such as notes. It was read. |
| `srt.empty_cue`, `vtt.empty_cue` | Subtitles with a time and no text were left out. |
| `epub.mimetype` | The file does not say that it is an e-book in the way it should. It was read. |
| `html.charset_unsupported`, `xml.charset_unsupported` | The file names a character set that go-fast does not know. It was read as another. |
| `xml.entities_assumed` | Names such as `&eacute;` that the file does not declare were read as those of HTML. |
| `xml.entity_undeclared` | Names that the file does not declare were left as written. |
| `xml.skipped_elements` | Elements that a profile of yours skips were left out. |
| `xml.unmapped_elements` | The profile does not know some elements. Their text was read as paragraphs. |
| `xml.unmapped_attributes` | The profile does not know some attributes. Their values were left out. |
