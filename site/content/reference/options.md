---
title: Options
weight: 1
description: Every option of the gofast command, with its default and its name in Python and Node.js.
---

```text
gofast [options] file-or-directory...
```

**In Python**, an option has the same name with `_` for `-`: `-max-text-bytes 1000` is `max_text_bytes=1000`. **In Node.js** it is in camel case: `maxTextBytes: 1000`. An option that is on or off takes `true` or `false`. Where a name differs, the tables say so. "–" means that the packages do not have it, because they do that part themselves.

## What comes out

| Option | Default | What it does |
|---|---|---|
| `-format` | `json` | `json`, `markdown`, `html` or `text`. |
| `-spans` | off in JSON | Adds bold, italic and the like, and links, to the JSON as [spans](../../model/spans/). Markdown and HTML have them, unless you give `-spans=false`. |
| `-emphasis` | on | Bold, italic, code and the like in Markdown and HTML. `-emphasis=false` leaves them out and keeps the links. In Markdown it also stops escaping what looks like markup in the text. |
| `-cells` | off | Adds the type, the stored value and the formula of each cell of a spreadsheet. |
| `-rounded` | off | Gives numbers of spreadsheets and charts as the document shows them, and not with every digit that is stored. |
| `-children` | on | Embedded documents, such as attachments, in Markdown, HTML and text. `-children=false` leaves them out. `-children=separate` makes each a document of its own, in every format. |
| `-furniture` | off | Adds the headers and footers of pages to Markdown, HTML and text. |
| `-exclude-display` | off | Leaves out what the file declares [hidden](../../model/hidden/), in Markdown, HTML and text. `-exclude-display=hidden` or `=no_ink` leaves out one kind. |
| `-exclude-notes` | off | Leaves out [notes](../../model/blocks/#note), in Markdown, HTML and text: comments, deleted text, speaker's notes. `-exclude-notes=comment,deletion` leaves out the kinds you name. |
| `-stored` | off | Adds [stored content](../../model/hidden/), such as macros, to Markdown, HTML and text. `-stored=macro,field_code` adds the kinds you name. |
| `-loc-markers` | off | A line with the [place](../../model/places/) of each block before it in Markdown and text; in HTML, attributes of its element. |
| `-part-markers` | off | A line before each part that says which page, sheet or slide it is. |
| `-fragment` | off | In HTML, one `<article>` to put into a page of yours. |

## Pictures

| Option | Default | What it does |
|---|---|---|
| `-images` | `meta` | `meta`: a block for each picture. `files`: saves the pictures, and links to them. `data`: their bytes in the JSON. `none`: no blocks for pictures. |
| `-images-dir` | beside the output | The folder that pictures are saved to. It stands for `-images files`. The packages need it for `files`. |

## Where it goes

| Option | Default | What it does | Python, Node.js |
|---|---|---|---|
| `-o` | standard output | Writes to this file. | – |
| `-dir` | | Writes each document to a file of its own in this folder, in a tree like that of the inputs. | – |
| `-envelope` | off | Writes a line of JSON for each input: a document, an error or a reason. See [Output](../output/#the-envelope). | – |
| `-quiet` | off | Says nothing about files that were read or skipped. Failures are still reported. | – |

## Reading

| Option | Default | What it does | Python, Node.js |
|---|---|---|---|
| `-j` | one for each processor | How many files are read at once. | `workers` |
| `-timeout` | `30s` | The longest that one file may take, with the files in it. `0` is no limit. | `timeout`: seconds in Python, milliseconds in Node.js |
| `-password` | | The password of encrypted files. Other users of the computer can see it on the command line. | `password`, which is not put on a command line |
| `-password-env` | | The name of an environment variable that holds the password. | – |
| `-key` | | A file with a private key, for files encrypted for a certificate. Can be given several times. | `keys` |
| `-charset` | | The character set, such as `shift_jis`, of text that does not declare one and whose set cannot be told. | the same |
| `-xml-profile` | | A file that says how to read an XML schema of your own. Can be given several times. | `xml_profiles`, `xmlProfiles` |
| `-xml-attributes` | on | A note for each attribute, in XML that no profile fits. `-xml-attributes=false` leaves them out. | the same |

## Limits

`0` stands for the default, and `-1` for no limit. [Limits](../limits/) says what each one protects.

| Option | Default | What it bounds |
|---|---|---|
| `-max-input-bytes` | by format | The size of a file, or of a file in an archive. |
| `-max-decoded-bytes` | by format | What a file decompresses to, with the files in it. |
| `-max-text-bytes` | 256 MiB and 8 times the size of the file | The text of a document, with the documents in it. |
| `-max-depth` | 4 | How deep files in files are followed. |
| `-max-member-bytes` | 1 GiB | One file of an archive, decompressed. |
| `-max-archive-bytes` | 64 GiB | All that is decompressed from one archive. |
| `-max-memory-bytes` | 4 GiB | Files of archives held in memory at one time. |

## The program itself

| Option | What it does | Python, Node.js |
|---|---|---|
| `-version` | Prints the version. | `version()` |
| `-h` | Lists the options. | – |
