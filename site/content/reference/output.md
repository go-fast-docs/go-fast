---
title: Output and exit status
weight: 2
description: The form of the output for one file and for many, the envelope, and what is written to standard error.
---

## One document or many

| What you give | What you get |
|---|---|
| one file, with `-format json` | the JSON of the document, indented |
| several files, a folder with several, an archive, or standard input | one line of JSON for each document (JSON Lines) |
| `-dir DIR` | a file for each document |

The documents are in the order of the files that you gave, whatever order they were read in. The files of a folder are in the order of their names, and those of an archive in its own order.

[The document model](../../model/) describes the JSON.

## The names of files

With `-dir out`, the file `reports/q3.pdf` of the folder that you gave becomes `out/reports/q3.pdf.json`, or `.md`, `.html` or `.txt`. A file of an archive is in a folder with the name of the archive.

Characters that Windows does not allow in a name become `_`. If two documents would have the same name, the second one ends with `~2`. Nothing is ever written outside the folder, whatever a name in an archive says.

## The envelope

With `-envelope`, each input is one line, and also a file that could not be read:

```sh {run=true}
echo "not a PDF file" > broken.pdf
gofast -envelope -format text broken.pdf report.pdf 2> /dev/null | cut -c 1-100
```

```json {output=true filename="Output"}
{"path":"broken.pdf","error":{"kind":"malformed","message":"gofastcore: malformed input: startxref n
{"path":"report.pdf","text":"Annual report 2025\n\nVisitors\n\nThe library had 18,240 visitors in 20
```

| Field | Meaning |
|---|---|
| `path` | The file as you named it; for a file of an archive, the archive and the path in it. |
| `document` | The document, with `-format json`. |
| `markdown`, `html`, `text` | The document as a string, with that format. |
| `error` | Why it was not read: `kind`, one of the [kinds of errors](../errors/), and `message`. |
| `skipped` | Why there is no document although nothing failed, such as a picture in an archive. |

## Standard error

Only documents go to standard output. Standard error has the failures, a note for each document with a warning of the severity `error`, and a last line that counts:

```text
gofast: 3 documents, 1 not read, in 0.1s
```

The wording of messages can change. A program should use the exit status, or the envelope.

## Exit status

| Status | Meaning |
|---|---|
| 0 | Every file was read. Files that were skipped do not count. |
| 1 | At least one file could not be read, or the output could not be written. |
| 2 | The command line has a mistake. |
