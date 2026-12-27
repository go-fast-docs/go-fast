---
title: Limits
weight: 5
description: What bounds the time, the size and the memory of a file, with the defaults.
---

A small file can be made to need a great deal of time or memory. Limits stop it. The defaults let through every honest file that we know; [Files from strangers](../../guides/untrusted/) says how to choose tighter ones.

## Time

The command, and the packages for Python and Node.js, give each file 30 seconds, with the files in it. `-timeout 2m` gives more, and `-timeout 0` sets no limit. The Go package sets no limit: give it a context with a deadline.

## The size of a file, and what it decompresses to

| Files | `-max-input-bytes` | `-max-decoded-bytes` |
|---|---|---|
| PDF, XPS | 1 GiB | 1 GiB |
| Word, Excel, PowerPoint, Visio, 2007 and later | 1 GiB | 2 GiB |
| Word, Excel, PowerPoint, before 2007 | 1 GiB | 2 GiB |
| OpenDocument | 1 GiB | 2 GiB |
| RTF | 1 GiB | 1 GiB |
| Mail | 16 GiB | 2 GiB |
| HTML, Markdown, text, EPUB, CSV, JSON and YAML | 256 MiB | 1 GiB |
| XML | 4 GiB | 1 GiB |

Standard input and pipes are read into memory, up to 1 GiB.

A file that is too large is not read, and gives the error `limit_exceeded`. If it decompresses to more than the limit, the document is cut there, with the warning `limit.exceeded`.

## Text

`-max-text-bytes` bounds the text that comes out, counted as often as it is repeated. The default is 256 MiB and 8 times the size of the file. **This limit decides the memory**: in the worst case, a document takes 16 times the limit. An honest file takes far less.

Each block counts 128 bytes more than its text, each row of a table 48, and each cell 16.

## Files in files

`-max-depth` is 4: a file in an attachment of a message in an archive is still read. What is deeper is listed, and not read.

## Archives

| What | Option | Default |
|---|---|---|
| One file of the archive, decompressed | `-max-member-bytes` | 1 GiB |
| All that is decompressed from one archive | `-max-archive-bytes` | 64 GiB |
| Files of archives held in memory at one time | `-max-memory-bytes` | 4 GiB |
| Files of an archive that is embedded in a document | in Go, `MaxArchiveMembers` | 10,000 |

An archive whose files share the same bytes is refused. That is how small archives that decompress to huge ones are made.

## Bounds that have no option

Each library has a few bounds of its own, such as 20 million cells for a workbook. The `docs` of each library list them, and `limit.exceeded` says when one was reached.
