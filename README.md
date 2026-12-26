# go-fast

The front door of the go-fast libraries. It reads a file of any of their formats by sending it to the library that reads it, opens zip, tar and gzip archives, and reads many files in parallel. Everything comes out in the shared document model, `gofastcore.Document` (`github.com/go-fast-docs/go-fast-core`).

**Status: v0.16.1 (2026-12-26), on go-fast-core v0.15.3 (schema 0.5).** It pins go-fast-pdf v0.17.2, go-fast-ooxml v0.19.3, go-fast-msbin v0.18.1, go-fast-odf v0.16.0, go-fast-rtf v0.16.2, go-fast-html v0.20.2, go-fast-email v0.16.1 and go-fast-xml v0.22.1. The changes are in [`CHANGELOG.md`](CHANGELOG.md). Changes not yet released are in [`changelog.d`](changelog.d), one file for each.

```
gofast -dir out/ ~/documents/            # one JSON file per document, in a tree like the input's
gofast reports.zip > reports.jsonl       # each file in the archive is one JSON line
gofast -format markdown notes.docx       # one document as Markdown
```

## Install

**Binaries**, from v0.7.0: the [releases page](https://github.com/go-fast-docs/go-fast/releases) has `gofast` for Linux, macOS and Windows, on amd64 (x86-64) and arm64, as `.tar.gz` (`.zip` for Windows), with LICENSE, NOTICE, README.md and CHANGELOG.md. Unpack it and put `gofast` on your `PATH`. Each release lists the SHA-256 of every archive, and GitHub holds a build-provenance attestation for each, which says it was built from the tagged source by this repository's release workflow. From v0.8.0:

```
gh attestation verify gofast_0.8.0_linux_amd64.tar.gz -R go-fast-docs/go-fast
```

v0.7.0 to v0.7.4 were built before the repository moved to the go-fast-docs organisation; their attestations are held under its former owner:

```
gh attestation verify gofast_0.7.4_linux_amd64.tar.gz --owner AOShei
```

**Homebrew**, on macOS, from v0.7.1:

```
brew install AOShei/tap/gofast
```

The macOS binaries are not signed by Apple yet. The Homebrew cask removes the mark macOS puts on what is downloaded; a binary downloaded with a browser keeps it, and macOS will not run it until it is removed: `xattr -d com.apple.quarantine gofast`.

**Linux packages**, from v0.8.1: each release has a `.deb` and an `.rpm` for amd64 and arm64, which install `gofast` in `/usr/bin`:

```
sudo apt install ./gofast_0.8.1_amd64.deb        # Debian, Ubuntu
sudo dnf install ./gofast-0.8.1-1.x86_64.rpm     # Fedora, RHEL
```

They are not in a package repository: a new version is installed the same way.

**Scoop**, on Windows, from v0.8.1:

```
scoop bucket add aoshei https://github.com/AOShei/scoop-bucket
scoop install aoshei/gofast
```

**Python**, from v0.7.2, on Linux, macOS (13 or later) and Windows, x86-64 and arm64, Python 3.10 or later:

```
pip install go-fast-docs
```

```python
import gofast

doc = gofast.extract("report.pdf")                 # the JSON model, as a dict
md = gofast.extract("notes.docx", format="markdown")
for r in gofast.extract_many(["inbox/", "archive.zip"]):
    print(r.path, r.document if r.ok else r.error)
```

The package carries the `gofast` binary of its version and runs it; installing it also installs the command. Its documentation is [python/README.md](python/README.md).

**Node.js**, on the same platforms, Node 22 or later, from v0.8.2:

```
npm install go-fast-docs
```

```js
import { extract, extractMany } from 'go-fast-docs';

const doc = await extract('report.pdf');            // the JSON model, as an object
for await (const r of extractMany(['inbox/', 'archive.zip'])) {
  console.log(r.path, r.ok ? r.document : r.error);
}
```

As the Python package does, it runs the `gofast` binary of its version, which npm installs with it from the package for the platform (`@go-fast-docs/linux-x64`, ...); `npx gofast` is the command. Its documentation is [npm/go-fast-docs/README.md](npm/go-fast-docs/README.md).

**With Go** 1.26 or later:

```
go install github.com/go-fast-docs/go-fast/cmd/gofast@latest
```

## What is read, and by which library

| Formats | Library |
|---|---|
| PDF; XPS and OpenXPS (`.xps`, `.oxps`) | [go-fast-pdf](https://github.com/go-fast-docs/go-fast-pdf) |
| Word, Excel and PowerPoint 2007 and later (`.docx`, `.xlsx`, `.xlsb`, `.pptx` and their macro and template variants); Visio 2013 and later: drawings, templates and stencils, with and without macros (`.vsdx`, `.vsdm`, `.vstx`, `.vstm`, `.vssx`, `.vssm`; the binary `.vsd` and the XML `.vdx` of Visio 2003-2010 are not read as Visio); and Office documents saved as one XML file: Flat OPC, Word 2003's XML document and Excel 2003's XML spreadsheet | [go-fast-ooxml](https://github.com/go-fast-docs/go-fast-ooxml) |
| Word, Excel and PowerPoint 97-2003, Word 6/95 and Excel 5/95 (`.doc`, `.xls`, `.ppt` and their templates and shows) | [go-fast-msbin](https://github.com/go-fast-docs/go-fast-msbin) |
| OpenDocument text, spreadsheets, presentations and drawings (`.odg`), their templates, master documents (`.odm`, `.otm`) and HTML templates (`.oth`), and their flat XML forms | [go-fast-odf](https://github.com/go-fast-docs/go-fast-odf) |
| RTF | [go-fast-rtf](https://github.com/go-fast-docs/go-fast-rtf) |
| Email: `.eml`, `.mbox`, Outlook `.msg`, TNEF (`winmail.dat`); calendars (`.ics`, `.ifb`, `.vcs`) and contact lists (`.vcf`, `.vcard`) | [go-fast-email](https://github.com/go-fast-docs/go-fast-email) |
| HTML, Markdown (also Cursor rules `.mdc`, Quarto `.qmd`, R Markdown `.Rmd`; front matter to the metadata), plain text, EPUB, CSV, TSV, Jupyter notebooks, JSON and YAML (`.json`, `.jsonc`, `.jsonl`, `.ndjson`, `.jsonlines`, `.geojson`, `.yaml`, `.yml`; cut along their structure, records as tables; by name, never by content), web pages saved as one file (`.mht`, `.mhtml`), subtitles (`.srt`, `.vtt`, `.webvtt`) | [go-fast-html](https://github.com/go-fast-docs/go-fast-html) |
| XML of any schema (`.xml`, `.dita`, `.ditamap`, `.docbook`, `.tei`, `.rss`, `.atom`, and the translation files `.xlf`, `.xliff`, `.tmx`, `.sdlxliff`, `.mxliff`, `.mqxliff`), with 26 built-in profiles: Akoma Ntoso, BOAMP, Canadian federal laws, HL7 CDA, Cross Industry Invoice (Factur-X, ZUGFeRD 2, XRechnung), CLML, DILA case law, DITA, DocBook, EU eForms, web feeds (RSS, Atom), Formex, JATS, Légifrance, NewsML-G2, NITF, patents, PubMed, S1000D, Service-Public, TED, TEI, TMX, UBL invoices (Peppol) and XLIFF 1.x and 2.x. A feed is one document. The `feed` profile hands an item's HTML, `newsml-g2` an item's XHTML body, `boamp` a notice's HTML page, and the invoice and XLIFF profiles their base64 attachments, to the library that reads them, as child documents | [go-fast-xml](https://github.com/go-fast-docs/go-fast-xml) |
| zip, tar, gzip (`.tar.gz`, `.tgz`, `.gz`) | this module |

**How the format is decided** (`Detect`):
1. A declared media type, for an embedded document (an attachment's `Content-Type`). The types mail programs give files they don't know better (`application/octet-stream`, `application/zip`, `text/plain`) yield to a known extension: a `.docx` sent as `application/zip` is still Word. A file declared `text/plain` with no such extension is text. `application/xml`, `text/xml` and any other `+xml` type are XML, but for `application/xhtml+xml` and `image/svg+xml`, which go-fast-html reads (XHTML, and `.xhtml` files, as XHTML: a self-closing tag such as `<title/>` closes its element). A type ending in `+xml` does not decide for a file that begins as a zip archive does, which is not XML: Word names a whole document embedded in another (an `altChunk`) by the type of a document's main part, `...wordprocessingml.document.main+xml`.
2. The extension of the name.
3. The bytes, tested in this order. The signatures a file begins with come first, so that an archive whose first member is a PDF stored as it is (a zip or a tar of PDFs, an OpenDocument file with an early stored PDF) is read as what it is, not as that PDF:
   - A zip archive is XPS or OpenXPS, go-fast-pdf's, if its package relationships (`_rels/.rels`) lead to a fixed document sequence (type `…/fixedrepresentation`, in the XPS or the OpenXPS namespace), as go-fast-pdf tells them; an XPS document has `[Content_Types].xml` as an Office file has. Otherwise it is Office if it has `[Content_Types].xml`, or if its package relationships (`_rels/.rels`) name a Visio document (some programs write Visio drawings without `[Content_Types].xml`); OpenDocument or EPUB if its `mimetype` member, the first in the archive, says so; and otherwise an archive (so an OpenDocument or EPUB file whose `mimetype` is not its first member, or that has none, is a plain zip archive by its bytes; its name decides in step 2).
   - gzip and tar are archives.
   - `{\rtf` is RTF.
   - An OLE compound file is Word, Excel or PowerPoint 97-2003 (go-fast-msbin) when its directory holds those formats' streams (go-fast-msbin's `Detect`). It is go-fast-ooxml's when it is the envelope of an encrypted Word, Excel or PowerPoint document of 2007 or later (the streams `EncryptionInfo` and `EncryptedPackage`: go-fast-core's `envelope.Detect`, the test go-fast-ooxml itself makes), so that such a file is opened with `-password` or `-key` when no name says what it is: on standard input, with no extension, or given as bytes to the Python and Node packages. Otherwise it is email. An encrypted XPS document is a compound file too; its `.xps` or `.oxps` name sends it to go-fast-pdf (step 2), which says what it is and refuses it. Without that name it is not told from an Office document under rights management (the directory holds the same streams for both), and stays with email, which refuses it.
   - `%PDF-1.` or `%PDF-2.` in the first 1 KiB is PDF, when the file begins with none of the signatures above: a PDF may have a few bytes, or lines, before its header. It is tested before the text formats below, so that such lines do not make a message of it.
   - A web page a browser saved as one file (MHTML: a `Snapshot-Content-Location` header, or `From` "Saved by ...", and a `multipart/related` content type, as go-fast-html's `Detect` tells it) is go-fast-html's, before the test for a message.
   - A calendar or a contact list (a first line `BEGIN:VCALENDAR`, `BEGIN:VCARD`, or `BEGIN:` and a component a calendar holds) is email.
   - A TNEF stream, a mailbox's `From ` line (an address, then a date with a time) or a message's header lines (at least two of the headers messages have, one of them `From`, `Received`, `Return-Path`, `Message-ID`, `MIME-Version` or `Delivered-To`) are email.
   - An OpenDocument flat XML file is OpenDocument.
   - XML is go-fast-xml's: input that begins with an XML declaration (`<?xml`), that has a document type declaration naming a root element other than `html` or `svg`, or whose first element declares a namespace. A first element named `html` or `svg`, or in the XHTML or SVG namespace, stays with go-fast-html. XML with none of these marks (no declaration, no document type, no namespace) is read as HTML, unless its name or media type says XML.
   - Binary input (images, audio, executables) is read by none.
   - Anything else is what go-fast-html makes of it: HTML when it is markup, else plain text.

**Office documents saved as XML** go to go-fast-ooxml, whichever of the steps above sent them to go-fast-xml (a `.xml` name, an XML media type, or the bytes). They are known by the root element and its namespace, within the first 64 KiB, as go-fast-ooxml knows them: Flat OPC's `pkg:package` (read as `docx`, `xlsx` or `pptx`, with `extra.packaging` `flat_opc`), Word 2003's `w:wordDocument` (format `wordml`) and Excel 2003's `Workbook` (format `spreadsheetml`). The root is found as go-fast-ooxml finds it, with go-fast-core's XML scanner: past processing instructions, comments and document type declarations, with an internal subset or without, one or more (go-fast-ooxml reads nothing a declaration declares: a reference to an entity its internal subset declares is kept as written, and the document says so with `input.repaired`), in UTF-8, UTF-16 and the single- and double-byte sets Office writes (the Windows code pages, ISO 8859, Shift_JIS, GBK, EUC-KR, Big5). The media types `application/vnd.ms-wordml` and `application/vnd.ms-spreadsheetml` go to go-fast-ooxml too.

**Office 97-2003 files** are decided by their bytes even when their name (`.doc`, `.dot`, `.xls`, `.xlt`, `.xla`, `.ppt`, `.pps`, `.pot`) or media type (`application/msword`, `application/vnd.ms-excel`, `application/vnd.ms-powerpoint`) says what they are. A compound file goes to go-fast-msbin when its directory holds a Word, Excel or PowerPoint file. Other bytes go where they say: RTF, HTML or XML saved as `.doc` or `.xls`, a zip named `.xls`, an encrypted Office document of 2007 or later (above) named `.doc`, `.xls` or `.ppt`, which go-fast-ooxml opens. Bytes no library reads (an Excel 2 to 4 workbook, a Word 2 document) go to go-fast-msbin, which says what the file is. An Outlook message named `.doc` is still a message. A compound file named as Office that go-fast-msbin's `Detect` does not name (its directory is damaged) and go-fast-email does not read gets go-fast-msbin's error.

**Text that declares no character set** and is not UTF-8 is read in the set its bytes are certainly in (Shift_JIS, GBK, Big5, EUC-KR, windows-1251, windows-1252, UTF-16 without a byte order mark), with the warning `text.encoding_detected`, by go-fast-html and go-fast-email; go-fast-xml also recognises an encoding from the bytes, with the same warning. Where no set is certain, a text file is refused (`gofasthtml.ErrEncodingUnknown`, which wraps `ErrUnsupported`), XML is refused (`ErrUnsupported`) and a message's text keeps U+FFFD; `-charset` (`Extractor.Charset`) gives the set to use then. It never overrides a set the input declares: a `<meta>`, an XML declaration's `encoding` or a `charset` parameter wins.

**Embedded documents** are read by whichever library reads their format. A PDF attached to a message, a workbook embedded in a presentation, and a zip attached to a message (whose members become the zip's children) all come with the document that holds them. Core's depth limit (`-max-depth`, default 4) bounds how deeply they nest.

## Archives

The command reads **each file of an archive as a document of its own**. Its `Source.Name` is the archive's name and the path inside it: `data.zip/reports/q3.pdf`. Archives inside archives are opened too, down to `-max-depth`.

A file read from an archive gives the same document as the file read on its own, except for its name. Over 449 files of every format, packed as zip (stored and deflated), tar and tar.gz, the documents were identical.

**Members that are not read** are reported on standard error with the reason, and the exit status is then 1:
- an encrypted zip member (the encryption of zip members is not read, with a password or without: kind `unsupported`);
- a sparse tar member (its bytes in the archive are not its content);
- a zip member said to be larger than its compressed bytes allow (deflate makes at most 1,032 bytes of one);
- a compression method Go does not decode (only stored and deflated are read);
- a name that is not a path inside the archive (an element `..`);
- a member past one of the bounds below;
- an archive nested past `-max-depth`.

**Members that are skipped** are noted on standard error (not under `-quiet`) and counted as skipped in the summary line; they are not failures, and do not change the exit status:
- a member no library reads: binary data, such as a picture, audio or an executable (what `Detect` gives no library for). A zip of a site or a project holds pictures; nothing that could be read is lost with them;
- a tar hard link to a member before it, which is another name for that member, read under its own name.

A hard link to a file not in the archive is a member not read. Directories, symbolic links and devices are skipped silently.

Every other member is read, whatever its name: a member with no extension, or one no library names, is decided by its bytes, as a file named on the command line is. A directory differs: it stands only for the files of a known extension (below).

A member's name is cleaned: no leading `/` or drive (a letter and a colon before a slash or backslash, `C:\`), and no `.` element or control character. A colon anywhere else is part of the name: `1:30 notes.txt` keeps it.

**A member's name that is not UTF-8** is read by a rule of its archive's format, and the member's document says so with the warning `input.repaired`: the reading is an assumption, not a fact of the file. A name that is valid UTF-8 is kept as it is, with or without the zip's UTF-8 flag.

- **In a zip** (written without the UTF-8 flag in the writer's OEM code page, as older Windows tools do), the name is the one the member's Info-ZIP Unicode Path field (`0x7075`) gives, when it has one and its checksum is that of the name: nothing is assumed then. Otherwise it is read as code page 437, the encoding the zip format gives a name without the flag ("its name in the archive is not UTF-8 and its encoding is not stated; it was read as code page 437, which may not be the encoding it was written in"). é è ê ë à â ä ç ù û ü ô ö î ï and É have the same bytes in code pages 437 and 850, so most French names are right; È, Ê, À, Ô and the other capitals differ between the two, and a name written in windows-1252 is wrong throughout.
- **In a tar** (written on a system whose locale was not UTF-8; a PAX name is UTF-8 already), the name is read as windows-1252, which is Latin-1 for every letter ("... it was read as windows-1252, ..."): `été.txt` and `Résumé de réunion.txt` written in a Latin-1 locale are read as they were written. The five bytes windows-1252 gives no character (0x81, 0x8D, 0x8F, 0x90, 0x9D) are written `%81`, `%8D`, `%8F`, `%90`, `%9D` in the name, and the warning says so.

Under both rules each byte from 0x80 has its own text, so two such names never become one. A member that is left out and whose name was read so says it with its reason (on standard error and in the `-envelope` line; as one document, its child has `input.repaired` beside the warning that says why it was left out).

**Bounds**, against archives built to exhaust memory or time:

| Bound | Flag | Default |
|---|---|---|
| One member, decompressed (held in memory to be read; a member stored uncompressed in a zip or plain tar is read in place) | `-max-member-bytes` | 1 GiB |
| Everything decompressed from one archive and the archives in it (for an archive read as one document, `Limits.MaxDecodedBytes` when the caller sets it) | `-max-archive-bytes` | 64 GiB |
| Decompressed members held in memory at once by all the workers | `-max-memory-bytes` | 4 GiB (a larger member is still read, alone; an archive inside an archive stays held until its members are read; so does a `.gz` or `.tar.gz` file, below) |
| Members of an archive read as one document (`Extractor.Extract`, or an archive embedded in a document), those read and those left out; the members past it are counted, in `limit.exceeded` | `Extractor.MaxArchiveMembers` | 10,000 |

A `.gz` or `.tar.gz` file of up to 1 GiB is read into memory and held while it is walked, counted under `-max-memory-bytes`: go-fast-core's `inflate` decompresses it about twice as fast as `compress/gzip`, which reads a larger file a piece at a time. The 1 GiB trades memory for speed: a 187 MB `.tar.gz` of 2,457 ODT files is walked in 0.46 s instead of 1.0 s, with a peak of 430 MB instead of 72 MB (the file, and the garbage collector's headroom over it). Zip members are decompressed with `inflate` too, a piece at a time, whatever their size. The one file a `.gz` holds has no stated size: its buffer starts at the size of the compressed file and doubles as it fills, and it is counted under `-max-memory-bytes` as it grows, so a `.gz` takes there what was read of it (at most twice that), like a zip member.

A zip cut short, which has lost the directory at its end, is read by its members' own headers (go-fast-core's `ziprecover`, as every go-fast library reads one). The members found are read; the one the file ends inside is reported as not read, and the archive is then reported damaged, saying how many members were found. Finding where members end is bounded by `-max-archive-bytes`.

A `.gz` of one file that is cut short, whose checksum or length at its end is missing or does not match, or that has bytes after its end that are no gzip data, is read the same way: what was decompressed before the damage is the document, which says so with `input.repaired` ("the gzip file it is in is damaged (the file is cut short): this is what was decompressed before the damage, 1356642 bytes"), and the archive is then reported damaged (an error, exit status 1). A `.tar.gz` cut short gives the members before the cut, and then the same report. Read as one document (`Extractor.Extract`), the archive has the warning `input.repaired` at error and its member is its child.

A zip whose members overlap is refused: no real archive shares bytes between members, and it is how the zip bombs that reach petabytes are built.

As one document (`Extractor.Extract`, or embedded in a document), an archive has format `zip`, `tar` or `gzip`. It has one empty `body` part, with `part.no_text` at info, and its members are its children. A member left out (encrypted, a name that is not a path inside the archive, damaged) is a child with a warning that says why. At most 10,000 members are children (`Extractor.MaxArchiveMembers`), read or left out; the rest are counted in a `limit.exceeded` warning on the archive's document. The bound is 10,000 where go-fast-odf, go-fast-rtf, go-fast-msbin and go-fast-pdf list at most 4,096 embedded objects, because an archive's members are documents in their own right, which an ordinary archive holds by the thousand; it is go-fast-xml's bound on the documents one file hands over.

## Beside other tools

gofast v0.13.1 and 26 other tools read the same 8,900 files, drawn by script from Common Crawl after that release. Nobody had opened them, and
the rules were fixed before the draw. The full tables, the rules, the scripts and the raw figures are in [`bench`](bench).

| Format | Files | go-fast, text | go-fast, Markdown | Fastest other tool | Words found | Best other tool | Exact numbers | Best other tool |
|---|---|---|---|---|---|---|---|---|
| pdf | 1,000 | 0.55 s | 0.58 s | 1.16 s, pypdfium2 | 97.0 | 97.1, pdftotext and pypdfium2 | 98.4 | 98.8, pypdfium2 |
| docx | 500 | 0.15 s | 0.16 s | 0.38 s, kreuzberg | 99.9 | 98.6, markitdown | 99.7 | 95.6, pandoc |
| xlsx | 500 | 0.30 s | 0.31 s | 1.93 s, kreuzberg | 99.7 | 99.5, kreuzberg | 99.5 | 99.4, kreuzberg |
| pptx | 300 | 0.10 s | 0.10 s | 0.11 s, kreuzberg | 99.9 | 99.8, markitdown | 97.6 | 98.9, markitdown |
| doc | 500 | 0.06 s | 0.06 s | 0.14 s, kreuzberg | – | – | – | – |
| xls | 300 | 0.07 s | 0.08 s | 0.10 s, calamine | 99.5 | 97.3, calamine and kreuzberg | 99.0 | 97.4, calamine |
| ppt | 200 | 0.08 s | 0.08 s | 0.06 s, kreuzberg | – | – | – | – |
| odt | 300 | 0.24 s | 0.25 s | 0.24 s, kreuzberg | 100.0 | 99.9, odfpy | 100.0 | 96.1, odfpy |
| ods | 200 | 0.73 s | 0.76 s | 1.28 s, calamine | 100.0 | 98.0, calamine and kreuzberg | 99.7 | 99.3, calamine and kreuzberg |
| odp | 100 | 0.04 s | 0.04 s | 0.68 s, odfpy | – | – | – | – |
| rtf | 500 | 0.12 s | 0.21 s | 1.12 s, striprtf | 99.8 | 98.0, striprtf | 100.0 | 97.6, striprtf |
| html | 3,000 | 0.26 s | 0.34 s | 0.75 s, kreuzberg | 99.7 | 99.0, markitdown | 98.6 | 99.0, html2text |
| xml | 1,000 | 0.11 s | 0.12 s | 0.08 s, lxml | 99.4 | 99.9, kreuzberg | 99.4 | 100.0, kreuzberg |
| epub | 200 | 0.11 s | 0.13 s | 0.14 s, ebooklib | 99.9 | 98.8, ebooklib | 99.7 | 97.2, ebooklib |
| eml | 300 | 0.07 s | 0.07 s | 0.07 s, Python's email | 98.5 | 96.4, kreuzberg | 98.3 | 96.8, Python's email |

- **Times** are those of gofast v0.16.0, measured again for every tool on 2026-12-26 on the same files ([`bench/speed-2026-12-26`](bench/speed-2026-12-26/REPORT.md)). They are for all files of the format with 24 workers on a 12-core Ryzen 9 9900X: the median of five runs, each tool in one long-lived process that
  reads the files from memory. Tools that give text alone are to be compared with the first column.
- **Words found** and **exact numbers** are v0.13.1's: the share, in per cent, of what at least two other tools agree on; for web pages, of what a browser shows (scored again on 2026-12-24: [`RULES.md`](bench/RULES.md)); for the
  numbers of `.ods`, of the values the files store. They are for go-fast's plain text. "–": fewer than three tools read the format, so there is nothing to agree on.
- **Where go-fast is behind:** the time of `.ppt` and of XML; the words and numbers of XML and PDF; the numbers of `.pptx`; and, by 0.4, those of web pages (in Markdown, 99.0, it is level). With one worker,
  kreuzberg is faster on `.pptx` too (0.53 s, go-fast 0.59 s) and on `.ppt` by more (0.17 s, go-fast 0.32 s), and lxml on XML (0.27 s, go-fast 0.48 s).
- With a yardstick in which go-fast has no say, the best other tool finds 97.6 % of the words in PDF (pdftotext; go-fast 97.0), and markitdown is
  level on the words of `.docx` and 0.1 ahead on its numbers.

## The command

```
gofast [flags] file-or-directory...
```

**Inputs.**
- A directory stands for the files in it and below it whose extension is one of the formats above or an archive's. Office lock files (`~$...`) are skipped. Symbolic links in a directory are not followed, whether to a file or to a directory, so that a directory never stands for a file outside it or for one file twice; a link named on the command line is read. A directory with no such file is said on standard error, `gofast: no file of a known format in DIR` (under `-quiet` too), and counted as skipped in the summary line. It is not a failure of reading: the exit status is the same as without it, 0 when it is the only input.
- A file named on the command line is read whatever its name: its format is decided by its extension when that is one of the formats above (an Office 97-2003 extension by the bytes, as above), and otherwise by its bytes. Standard input is decided by its bytes alone.
- `-` is standard input. Standard input, a pipe or a device named as a file is read into memory, up to `-max-input-bytes` (1 GiB by default).

**Output.**
- When the inputs come to one file that is not an archive (one file named, or a directory that holds one such file), the JSON is indented.
- Otherwise, and always for standard input, each document is one line (JSON Lines), **in the order of the inputs and of the members of each archive**, whatever order the workers finish in.
- `-dir DIR` writes each document to a file of its own instead, in a tree that mirrors the inputs: `DIR/sub/a.pdf.json`, or `DIR/data.zip/reports/q3.pdf.json` for an archive member. Nothing is written outside `DIR`, whatever a member's name says. Names are made ones every system can create: characters Windows forbids become `_`, a trailing dot or space is replaced, and a device name such as `CON` or `NUL` gets a leading `_`. A name longer than 200 bytes is cut to that length: its start, then `~` and eight hexadecimal digits that stand for the whole name, so that the file can be created (a zip member's name may be far longer than a file's) and two long names stay two files. Two documents whose files would have the same name (the same file name under two directories given, one archive given twice, a member named twice in an archive) are both written, the second with `~2` (`~3`, ...) before its extension; where the file system ignores case (Windows, macOS), so are two whose names differ only in case. Each file that is not the one its document's name gives is noted on standard error, once it is written, with the reason.
- A document that JSON cannot hold (a date with an offset of 24 hours, `+2400`, or one whose year is past 9999 in UTC, which some of the formats let through) is an error with its name, as a file that cannot be read is: nothing of it is written, and the next file is read. That holds where only a file embedded in it states such a date: one attached message with one makes the message it came with an error, too. Markdown and text can hold it.
- Interrupting the run (Ctrl-C) stops it; a second interrupt ends it at once.
- Only documents go to standard output. Errors, and a note for each document with an error-level warning, go to standard error, with a summary line at the end: `gofast: 3 documents, 0 not read, in 0.1s`, or `3 documents, 0 not read, 1 skipped` when something was skipped. The exit status is 1 if any input or member could not be read, and 2 for a usage error. What is skipped (above) is not a failure.

| Flag | |
|---|---|
| `-format json\|markdown\|html\|text` | what to print (default `json`). HTML is a page for one document, and one page of all for several that go to one output |
| `-o FILE` | write to a file instead of standard output; a file that cannot be created ends the run before anything is read, and a run that writes no document (every input failed) leaves no empty file where there was none (one that was there is emptied when the run begins). Each document is in the file once it is written, so the file can be followed as it grows, and a run that is killed (`SIGTERM`, `SIGKILL`) leaves all those before; only the last line may then be cut. After an error while writing, such as a full disk, the file is cut back to the end of the last whole document |
| `-dir DIR` | one file per document, in a tree under `DIR`; a new one is written as `.gofast-XXXXXXXX.tmp` beside its place and takes its name once it is whole, so a run that is killed leaves no cut document, at most one file of that name. One that was there is written to directly, which keeps its owner, hard links and access control list; after an error while writing it is empty |
| `-j N` | files read at once (default: the number of CPUs). With more than one, a library that would also read one file's pages in parallel reads them one at a time. Without `-j`, one file alone is read with all the processors its library can use, as the library's own command reads it: a file named, standard input, or the only file of a known format in a directory; not an archive (a gzip file is one too) or a mailbox, which hold many. The output is the same either way; a large file takes less time and more memory, and `-j 2` or more keeps it to one worker |
| `-images meta\|data\|files\|none` | pictures: `meta` (a block for each, with its place, size and alternative text; the default), `data` (their bytes too, in JSON), `files` (saved to files, which Markdown and JSON link to: Pictures, below) or `none` (no block for a picture; its alternative text is kept as a note) |
| `-images-dir DIR` | the folder pictures are saved to, which stands for `-images files`; without it, `DIR/images` with `-dir DIR`, and `report.images` with `-o report.md` |
| `-spans` | report bold, italic and the like, and links, as spans; on for Markdown, which writes them, unless `-spans=false` is given |
| `-emphasis=false` | in Markdown, leave out bold, italic, struck out, code, superscript and subscript, and the escapes of characters that would be read as markup within a line; links stay; what is typed in the text is then read as Markdown, a typed link to a script (`[x](javascript:…)`) included. `-spans=false` leaves out the links of text too |
| `-cells` | what the cells of a spreadsheet hold besides what they show: formulas, types and stored values |
| `-rounded` | numbers of a spreadsheet's cells and of charts as the document shows them, rounded by their formats (`841`, `29.54%`), and not with every digit they are stored with (`840.582`, `29.536178%`), which is the default |
| `-password` | password of an encrypted file, and of encrypted files embedded in it |
| `-password-env NAME` | the password, from the environment variable `NAME`: a command line can be read by every user of the machine, the environment only by its own |
| `-key FILE` | a private key (RSA; PEM or DER, PKCS #1 or #8) for a file encrypted for a certificate (an Office file, a PDF with the public-key security handler) and for encrypted files embedded in it; may be given more than once (`Options.Keys`, read by go-fast-core's `AddKeyFlag`, as the go-fast-ooxml and go-fast-pdf commands read it) |
| `-charset LABEL` | the character set (`shift_jis`, `gbk`, `windows-1250`, ...) of text that declares none and whose set is not certain from its bytes; without it such a text file is not read, and text in a message has U+FFFD. It never overrides a set the input declares or one recognised from its bytes. The `-charset` of `gofasthtml` and `gofastxml` is another thing: the encoding of every input, which overrides a `<meta>` or an XML declaration |
| `-xml-profile FILE` | a go-fast-xml profile file (see its `PROFILE_FORMAT.md`), tried before the built-in profiles and chosen, as they are, by the root element, so it is safe in a batch of any formats; may be given more than once (`Extractor.XMLProfiles`) |
| `-xml-attributes=false` | in XML no profile fits, leave out the note go-fast-xml makes of each attribute, for data-style XML (`Extractor.XMLAttributes`) |
| `-max-input-bytes`, `-max-decoded-bytes`, `-max-text-bytes`, `-max-depth` | core's limits (`gofastcore.Limits`), for every document: the size of a file read or of an archive member; the decompressed bytes read from a file and the files embedded in it, where each library counts what its format expands; the text a document may hold (by default 256 MiB and 8 times the size of the file, so a service that reads files from strangers sets it); and how deeply archives and embedded documents are followed (0: the default; -1: no limit). `-max-input-bytes` also bounds standard input and pipes. `-max-depth` is not the `-max-depth` of `gofasthtml`, which bounds how deeply elements nest: this command leaves that at its default |
| `-max-member-bytes`, `-max-archive-bytes`, `-max-memory-bytes` | the archive bounds above (0: the default; -1: no limit) |
| `-timeout` | the longest one file may take, with the files embedded in it (a duration such as `10s`; 30s by default, `0` for no limit): one that takes longer fails with a line that names it and the limit, nothing of it is written, and the next is read. The default comes from measurement: on a Raspberry Pi 4 with 2 GB the slowest legitimate file that fitted in its memory took 23.8 s beside other work; a PDF report of 423 MB, read there by `gofastpdf` four pages at a time with `GOMEMLIMIT=1000MiB`, took 36.7 s: it needs a longer `-timeout` on such a board, and a longer one still where one worker reads it (`-j`). A member of an archive is a file; its time includes its decompression. In a `.tar.gz` the rest of a member that took too long is still decompressed to reach the next one, within the bound on the archive's size (`-max-archive-bytes`). Finding the members of a damaged zip (one cut short, whose list of members is lost) is outside the limit too, within the same bound, and so is the wait for standard input or a pipe, which are read to their end first. With `-envelope` its kind is `limit_exceeded` |
| `-quiet` | say nothing about files that were read or skipped; failures are still reported, and a directory with no file of a known format is still named |
| `-envelope` | for programs that run `gofast`: a JSON line for each input, in order, naming the path given (a path that is not valid UTF-8 is written with U+FFFD for each byte that is not, as JSON holds only Unicode text: it cannot be matched to the path byte for byte), `{"path":...,"document":{...}}` (with `-format markdown` or `text`, `"markdown"` or `"text"` and a string), `{"path":...,"error":{"kind":...,"message":...}}` for one that could not be read (`kind`: `not_found`, `malformed`, `unsupported`, `password_required`, `wrong_password`, `key_required`, `limit_exceeded`, or `failed`, as for a document that JSON cannot hold (above); what this command itself refuses is named as what a library refuses is: a bound on an archive, a member, the nesting of archives or standard input is `limit_exceeded`, a damaged archive or member `malformed`, an encrypted member `unsupported` (no password opens it: the encryption of zip members is not read)), `{"path":...,"skipped":...}`, with the reason, for what gave no document and is not a failure: an archive member no library reads, a tar hard link to a member read under its own name, a directory with no file of a known format (its `path` is the directory's). An archive member that could not be read (encrypted, damaged, past a bound) is an `error` line. Without it, a failure is only a message on standard error, and a document names only its file. Not with `-dir` |
| `-version` | print the version |
| `-furniture`, `-stored[=kinds]`, `-part-markers`, `-exclude-display[=reasons]`, `-children` | the render flags every go-fast command shares; they affect Markdown, HTML and text only |
| `-fragment` | in HTML, an `<article>` to put into another page, not a page of its own |
| `-loc-markers` | in Markdown and text, a line before each block, and in HTML data attributes of its element, with its place (part, then page, box, cell range, member, byte offset and length, characters, anchor, as the JSON gives them), so that a chunk keeps its citation |
| `-children=separate` | each embedded document, at any depth, is written as a document of its own after its parent (JSON: a line each, also for one input; under `-dir`, in its parent's file), with `source.origin`: its path among the children ("3.1"), its parent's name, and where it stands in the parent: the part and the place (bytes, member, page area) the library gives |

**Pictures.** `gofast -format markdown -images files -dir out reports/` gives a Markdown file for each document, whose pictures are links that work: `![Sales by region](images/405c5500….png)`.
- A picture's file is named after its bytes, and its extension after what its first bytes say it is. The same picture is one file, whichever documents hold it; a second run adds nothing; and no name a document gives is used.
- Links are relative to the file they are in, and from the working directory for standard output and `-envelope`, which need `-images-dir`. In JSON each picture has the address as `src`, in place of its bytes.
- The folder is made when the first picture is saved. Nothing in it is ever replaced or removed, several runs may save to it at once, and it may hold other files. Where another file has a picture's name, the picture's ends in `-2`.
- A document is written after its pictures are saved. A run that is killed leaves no link to a picture that is not there; it can leave pictures no document links to, and one `.gofast-XXXXXXXX.tmp` for each worker. If a picture cannot be saved (a full disk), its document fails, as one that cannot be read, and the next is read; the pictures of a failed document that were saved before stay in the folder.
- Only the pictures the Markdown shows are saved, not those of stored data or of embedded documents that flags leave out. A picture with no file and no address of its own is the comment `<!-- image -->` in Markdown, with its alternative text on the next line: every picture a file holds when none are saved, and one whose bytes `-images data` does not give.
- A picture a file only links to is not fetched. An `http` or `https` address is written as a link, and so is `//host/a.png`, as `https:`, or with the scheme of the page's `<base href>`.
- A web page, a Markdown file or a notebook names pictures by relative addresses. One that lies beside it, in its folder or below, is a link from the output, whatever `-images` says but `none`; any other is the comment above. It is looked for, not opened or copied. An address that leads out of the folder or begins with `/` is not looked for, nor any of standard input, of a file in an archive or of a page in a message. JSON has the address as the page writes it, in `id`.
- Pictures are saved as the file has them. An SVG can hold a script: it does not run where a page shows the picture, and can where the file itself is opened. Browsers show PNG, JPEG, GIF, WebP and SVG, and do not show the WMF, EMF or PICT of old Office files.

## The package

```go
e := &gofast.Extractor{}
doc, err := e.Extract(ctx, r, size, &gofastcore.Options{Name: "report.pdf"})
```

- `Detect(name, mimeType, r, size)` says where an input goes (a `Kind`: a library and a format).
- `Extractor.Extract` reads any input. It sets no limit of time of its own: a program sets one by giving it a context with a deadline (`context.WithTimeout`), and a service that reads untrusted files must. When `Options.Child` is unset, embedded documents are read by `Extractor.Child`.
- `Extractor.Child` is a `gofastcore.ChildFunc` that any library's `Options.Child` can be set to.
- `Extractor.ChildReads` goes with `Child`: it says whether `Child` reads an embedded file, and `Extract` sets both when `Options.Child` is nil. The text drawn in the picture that stands for an embedded document (`picture_text`) is left out where the document is read, and given where it is not read, or is not opened within 256 KiB of decoded bytes for the look. The command sets it unless `-children=false` with text or Markdown output leaves embedded files out.
- `Extractor.Walk` calls a function for each file of an archive, with the bounds above, for a program that reads members as documents of their own, as the command does. Its errors wrap go-fast-core's, as a library's do: `ErrLimit` wraps `gofastcore.ErrLimitExceeded`, `ErrArchive` `gofastcore.ErrMalformed`, and `Skipped.Err` says what kind of reason left a member out (`ErrLimitExceeded`, `ErrUnsupported` for an encrypted member, `ErrMalformed` for a damaged one), and `Skipped.Repaired` what was assumed of its name, as `Member.Repaired` does for a member that is read.

The go-fast libraries never import each other; this module imports them all. It requires each at a tagged release.

## Before a release

`go run ./internal/corpusdiff -base v0.6.6` compares what a release and the code here give for every file of the public test corpus (`GOFAST_CORPUS`, else `../.testdata/corpus`), in JSON and in Markdown (`-spans` adds JSON with spans). It counts the files that changed in each folder; the development files that changed are named, and `-out dir` keeps what each build gave for them. Held-out files are only counted. The code here is built with the environment's `GOWORK`, so a workspace can bring in libraries not yet released. Each library's CI also runs staticcheck, govulncheck (weekly as well) and an API comparison with its last release: an incompatible change needs a new minor version in the CHANGELOG.

## Not read yet

- Images, audio and video. The series reads no text from pixels or sound.
- zip members compressed with methods other than stored and deflated, and encrypted zip members.

## Licence

MIT; see [`LICENSE`](LICENSE).
