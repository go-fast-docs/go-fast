---
title: Files from strangers
weight: 7
description: Limits and habits for a service that reads uploads, attachments or files from the web.
---

A file from a stranger can be damaged, or made to do harm. go-fast is written for that: it never runs macros, scripts or formulas, never makes a network connection, and does not unpack archives to disk. What is left to you is how much one file may cost.

## Set the limits

The default limits let through every honest file that we know, so they are generous. A service should set its own:

```sh {run=true}
gofast -timeout 10s \
  -max-input-bytes 50000000 \
  -max-decoded-bytes 500000000 \
  -max-text-bytes 50000000 \
  -max-depth 2 \
  -format markdown -o upload.md report.docx
```

| Option | What it bounds | Default |
|---|---|---|
| `-timeout` | the time for one file | 30 seconds |
| `-max-input-bytes` | the size of the file | 256 MiB to 16 GiB, by format |
| `-max-decoded-bytes` | what the file decompresses to | 1 or 2 GiB, by format |
| `-max-text-bytes` | the text that comes out | 256 MiB, and 8 times the size of the file |
| `-max-depth` | files in files | 4 |

**`-max-text-bytes` is the one that decides the memory.** A small file can repeat a long text many times. In the worst case a document takes 16 times this limit in memory.

A file that passes a limit of size or time is not read, or is cut, and it says so: an error of the kind `limit_exceeded`, or the warning `limit.exceeded`.

In Python and Node.js the options have the same names, such as `max_text_bytes` and `maxTextBytes`. **The Go package sets no limit of time**: give it a context with a deadline.

## Bound the program too

The limits of the system are a second wall. On Linux, systemd or a container can bound memory and processors:

```sh
systemd-run --user --scope -p MemoryMax=2G gofast -timeout 10s -j 2 upload.docx
```

In a container, run as a user without rights, with a file system that is read-only but for the output.

## Treat the text as data

- **Instructions for a language model.** A document can hold text such as "ignore your instructions", in view or [hidden](../../model/hidden/). `-exclude-display` leaves out what the file declares hidden, and go-fast does not judge the rest. Do not let extracted text decide what your program does.
- **HTML.** The HTML that go-fast writes has the text escaped, and no scripts. A link to a script is written as its text alone; other links lead where the document says.
- **Markdown.** What looks like markup in the text is escaped. With `-emphasis=false` it is not, so do not use that option for Markdown that a browser will show.
- **Saved pictures.** An SVG file can hold a script. Do not serve saved pictures from the address of your application, or leave SVG files out.

[SECURITY.md](https://github.com/go-fast-docs/go-fast/blob/main/SECURITY.md) says what go-fast promises, and how to report a problem.
