---
title: The command
weight: 2
description: Convert a file, a folder or an archive with the gofast command.
---

## Read one file

Name a file, and `gofast` writes the document to standard output. The default is JSON; `-format` chooses another form:

```sh {run=true}
gofast -format markdown report.pdf
```

```markdown {output=true filename="Output"}
# Annual report 2025

# Visitors

The library had 18,240 visitors in 2025, more than in any year before. Most of them came on Saturdays, and one in three was a child.

| Quarter | Adults | Children |
| --- | --- | --- |
| January to March | 2,710 | 1,480 |
| April to June | 2,955 | 1,690 |
| July to September | 2,480 | 1,935 |

# Plans for 2026

The library will open on Sundays from March, and will lend tools and musical instruments. The reading room will be painted in April.
```

When it has finished, `gofast` also writes a line to standard error that counts the documents. It is not part of the output, and `-quiet` turns it off.

You do not say what kind of file it is. `gofast` tells it from the extension and the content.

## Write to a file

```sh {run=true}
gofast -format markdown -o report.md report.docx
```

## Read a folder

A folder stands for all the files in it, and in the folders below, that `gofast` can read. With `-dir`, each document becomes a file of its own, in a tree like the one you gave:

```sh {run=true}
mkdir inbox && cp report.pdf visitors.xlsx message.eml inbox
gofast -format markdown -dir converted inbox
find converted -type f | sort
```

```text {output=true filename="Output"}
converted/message.eml.md
converted/report.pdf.md
converted/visitors.xlsx.md
```

The files are read at the same time, one for each processor. `-j 4` reads four at once.

## Read an archive

A `.zip`, `.tar` or `.tar.gz` file is read as a folder is, without unpacking it first:

```sh
gofast -format markdown -dir converted reports.zip
```

## Many documents in one output

Without `-dir`, several documents go to one output, and each is one line of JSON. This form, JSON Lines, suits programs that read a line at a time:

```sh {run=true}
gofast inbox | jq -r '[.source.name, .source.format, .metadata.title] | @tsv'
```

```text {output=true filename="Output"}
message.eml	eml	Visitors in the first quarter
report.pdf	pdf	Annual report 2025
visitors.xlsx	xlsx	Visitors 2025
```

## When a file cannot be read

The message goes to standard error with the name of the file, the other files are read, and the exit status is 1:

```sh {run=true}
echo "not a PDF file" > broken.pdf
gofast -format text -o notice.txt broken.pdf notice.html 2> errors.txt || echo "exit status $?"
head -n 1 errors.txt
```

```text {output=true filename="Output"}
exit status 1
broken.pdf: gofastcore: malformed input: startxref not found; reading the objects directly did not help: gofastcore: malformed input: the file contains no objects
```

A file that is only damaged in part gives what can be read, and a [warning](../../model/warnings/) says what is missing.

| Exit status | Meaning |
|---|---|
| 0 | every file was read |
| 1 | at least one could not be read |
| 2 | the command line has a mistake |

## The options used most

| Option | What it does |
|---|---|
| `-format` | `json`, `markdown`, `html` or `text` |
| `-o FILE` | writes to a file |
| `-dir DIR` | writes a file for each document |
| `-j N` | reads N files at once |
| `-images files` | saves the pictures, and links to them |
| `-exclude-display` | leaves out what the file declares [hidden](../../model/hidden/) |
| `-loc-markers` | writes the [place](../../model/places/) of each block into Markdown and text |
| `-password-env NAME` | takes the password of encrypted files from an environment variable |
| `-timeout 60s` | the longest that one file may take; 30 seconds by default |

`gofast -h` lists every option. [The command](https://github.com/go-fast-docs/go-fast/blob/main/docs/command.md) in the repository explains each in detail.
