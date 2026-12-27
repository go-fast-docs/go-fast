# Changelog

## v0.19.0 (2026-12-27)

- **The licence is the Apache License 2.0**, where it was MIT. Commercial use, changes and forks are free as before, and nothing you build with it has to be opened. New are a grant of patent rights, credits in `NOTICE` that stay with every copy, a note in files that somebody changed, and the plain statement that the licence gives no right to the go-fast name and logo ([TRADEMARKS.md](https://github.com/go-fast-docs/go-fast/blob/main/TRADEMARKS.md)). Releases up to v0.18.0 stay under MIT.
- **The archives, packages and wheels have `THIRD-PARTY-NOTICES`**, the notices of the data and code of others that the program holds (Adobe, Unicode, WHATWG, fontTools, Go and others). They were in the repositories of the libraries only, where most of these terms ask for them beside the program too.
  - New `TestThirdPartyNotices`: the file is that of the versions in `go.mod`.
- **The official logo files are in [`brand`](https://github.com/go-fast-docs/go-fast/tree/main/brand)**, with a "built with go-fast" badge, for everyone who wants to show that they use go-fast.
- **New releases of all nine libraries, under the same licence:** go-fast-core v0.19.0 (was v0.18.0), go-fast-pdf v0.19.0 (v0.18.1), go-fast-ooxml v0.21.0 (v0.20.0), go-fast-msbin v0.21.0 (v0.20.0), go-fast-odf v0.18.0 (v0.17.0), go-fast-rtf v0.18.0 (v0.17.0), go-fast-html v0.21.0 (v0.20.3), go-fast-email v0.18.0 (v0.17.1) and go-fast-xml v0.23.0 (v0.22.2). What gofast gives for the 13,727 files of the public test corpus is the same, byte for byte, as with v0.18.0.

## v0.18.0 (2026-12-27)

- **There is a documentation site**, <https://go-fast-docs.github.io/go-fast/>: getting started with the command, Python, Node.js and Go, and the document model with every field and examples. Its source is in `site`, and a test runs each example and compares what it gives with what the page shows.
- **Text that a tracked change removed is struck out in Markdown** (`~~March~~`), where it stood as an ordinary paragraph; HTML had it in `<del>` already. The Markdown of documents with tracked changes changes.
- **New option `-exclude-notes[=kinds]`** (`exclude_notes` in Python, `excludeNotes` in Node.js): Markdown, HTML and text without comments, deleted text, speaker's notes and other notes, or without the kinds named, as in `-exclude-notes=comment,deletion`. The JSON has everything.
- **The line at the end of a run says "1 document"**, where it said "1 documents". The Python and Node packages read that line, and take both. A package older than this one, pointed at a newer command with `GOFAST_BINARY`, does not know the new form: a run with one document read and one not is then reported as ended too early. The packages carry their own command, so this needs the variable.
- **The home page of the documentation site says in its first lines what go-fast is for**, lists every supported file type, leads to the migration guide, and says what makes it fit for production.
  - New `TestFileTypes`: the list has every extension that the program knows, and no other.
- **A paragraph in the style Caption is a `caption`** in Word, OpenDocument and RTF files, where it was a `paragraph`. In HTML it is `<p class="caption">`.
- **On go-fast-core v0.18.0** (was v0.16.0), go-fast-ooxml v0.20.0 (v0.19.4), go-fast-msbin v0.20.0 (v0.19.1), go-fast-odf v0.17.0 (v0.16.1) and go-fast-rtf v0.17.0 (v0.16.3). Over the 13,727 files of the public test corpus, the JSON of two files is another than v0.17.1's and the Markdown of two, by these changes.
- **The documentation site has a page for each kind of format**, with what is read, what is not, and what can come out wrong; and pages for those who come from pypdf, pdfplumber, python-docx, openpyxl, markitdown and pandoc.
  - `TestFileTypes` holds the format pages to the extensions that the program knows, as it does the home page.
  - The sample workbook has the two fills that every workbook has: openpyxl refused it.
- **The documentation site has guides and a reference.** The guides are for whole jobs: filling a knowledge base, documents for the web, data from tables, pictures and scans, mail, encrypted files, files from strangers, and large batches and the cloud. The reference has every option, warning, error and limit, and the functions for Python, Node.js and Go.
  - New `TestOptions`, `TestWarningCodes`, `TestDefaultLimits` and `TestErrorNames`: the reference has every option of the command, every warning code of the libraries, their default limits and the errors of the packages, and no option or code that does not exist.

## v0.17.1 (2026-12-27)

- **`SECURITY.md`** says what the library promises about files from strangers, what it leaves to the caller, and how to report a problem.
- **The package documentation has an example that runs** (`ExampleExtractor_Extract`).
- **The code is written as Go 1.26 has it.** `go fix` was run over it (`min` and `max`, ranges over numbers and the like). Nothing it gives changes.
- **The workflow that fuzzes is named Weekly.** It was still named Nightly, and has run once a week since 2026-12-24.
- **Pins go-fast-core v0.16.0 and new releases of the eight libraries:** go-fast-pdf v0.18.1, go-fast-ooxml v0.19.4, go-fast-msbin v0.19.1, go-fast-odf v0.16.1, go-fast-rtf v0.16.3, go-fast-html v0.20.3, go-fast-email v0.17.1 and go-fast-xml v0.22.2. Most of it is maintenance: code that several libraries had a copy of is in go-fast-core once. Each library's changelog has the detail; what reaches this command, one line each:
  - go-fast-ooxml v0.19.4 (from v0.19.3): in an Office 2003 XML spreadsheet, a part of a cell written in a symbol font gives its characters, `•` where it was `·`, and a part in an ordinary font in a cell whose font is a symbol font is no longer translated.
  - go-fast-msbin v0.19.1 (from v0.19.0): in an equation, an argument between bars is not put in parentheses again, `√|x|` where it was `√(|x|)`.
  - go-fast-core v0.16.0 (from v0.15.3), and the libraries with it: a reference to white space outside the root element of an XML file (`&#32;`) is counted as text outside it.
- **`-timeout` comes from go-fast-core**, as in every go-fast command. What it does is the same.
- **The README is short, and what it said in detail is in `docs`**, in a file for each subject: installing, the formats, archives, the command, the package, the comparison with other tools. The detailed text is what it was, but for its references to other sections, which are links now. The README's links are whole addresses, since the README is also in the archives and packages of a release.

## v0.17.0 (2026-12-26)

- **Pins go-fast-pdf v0.18.0, go-fast-msbin v0.19.0 and go-fast-email v0.17.0.** Each library's changelog has the detail; what reaches this command, one line each:
  - go-fast-pdf v0.18.0 (from v0.17.2): the description a tagged PDF gives of a formula, in words or as LaTeX, follows the block the formula is in, as a note; the description of a chart or a logo drawn with lines, which has no image to carry it, is a note where the figure stands.
  - go-fast-msbin v0.19.0 (from v0.18.1): headings and lists of Word 6 and 95 documents have their numbers, `2.2.1 HTTP Request` where it was `HTTP Request`; a table row with an empty cell is no longer cut there.
  - go-fast-email v0.17.0 (from v0.16.1): the details of Outlook appointments, tasks, contacts and contact lists are read, in `.msg` and `winmail.dat`: when, where, how it repeats, addresses, members; Japanese messages that name ISO-2022-JP are no longer garbled.

## v0.16.1 (2026-12-26)

- **Pins go-fast-core v0.15.3, go-fast-msbin v0.18.1, go-fast-ooxml v0.19.3, go-fast-email v0.16.1 and go-fast-rtf v0.16.2.** Each library's changelog has the detail; what reaches this command, one line each:
  - go-fast-core v0.15.3 (from v0.15.2), and the four libraries with it: an old Office file (a compound file) whose container of short streams ends inside its last 64-byte sector is read; an `.xls` file of this kind was refused as "of a generation the file does not state" (go-fast-core #194).
  - go-fast-msbin v0.18.1 (from v0.18.0): a `.doc` or `.xls` file whose document stream cannot be read is refused as malformed, with what is wrong with the compound file, not as an unknown generation.
- **The warning for an embedded document or a member of an archive that no library reads has no empty brackets** where the file states no media type: `no library reads "object4"` where it was `no library reads "object4" ()`.
  - New `TestUnreadType`; it failed before the change.

## v0.16.0 (2026-12-25)

- **Pins go-fast-core v0.15.2, go-fast-html v0.20.2, go-fast-xml v0.22.1, go-fast-ooxml v0.19.2, go-fast-msbin v0.18.0 and go-fast-pdf v0.17.2.** Each library's changelog has the detail; what reaches this command, one line each:
  - go-fast-msbin v0.18.0 (from v0.17.2): a file wrapped in an embedded object of a `.ppt`, such as a Word document, a workbook or a PDF, is read as a document of its own; it was listed as `child.unsupported`. The text drawn in its picture on the slide is then left out, as for every embedded document that is read. `.ppt` files take about 7% less time.
  - go-fast-html v0.20.2 (from v0.20.0): no space is put between a link and the punctuation after it, or before a link without text, `Naiktari,Pratima` where it was `Naiktari ,Pratima`; 3,000 web pages take 14% less time with one worker, 200 EPUB books 8%.
  - go-fast-xml v0.22.1 (from v0.22.0): the first XML file of a process is read about 28 ms sooner, and small files faster.
  - go-fast-ooxml v0.19.2 (from v0.19.1): `.pptx` files are read about 4.5% faster.
  - go-fast-pdf v0.17.2 (from v0.17.1): batches are read faster, 24 documents at once in 160 ms instead of 173.
  - go-fast-core v0.15.2 (from v0.15.1): the text of blocks is built faster in every format.

## v0.15.0 (2026-12-24)

- **Pins go-fast-core v0.15.1, go-fast-html v0.20.0, go-fast-xml v0.22.0, go-fast-msbin v0.17.2 and go-fast-pdf v0.17.1.** Each library's changelog has the detail; what reaches this command, one line each:
  - go-fast-html v0.20.0 (from v0.19.1): there is a space between two links to different addresses that follow each other with nothing between them, `Contact About Services` where it was `ContactAboutServices`; the numbers of an ordered list in a table cell are in the cell's text.
  - go-fast-xml v0.22.0 (from v0.21.0): an author whose name a JATS article gives in several forms is one author; 18 % less processor time on 1,000 XML files.
  - go-fast-pdf v0.17.1 (from v0.17.0): text drawn out of its order is read where it stands, `23 mai 2023, page 4535`; a line justified by character spacing alone is read as words; glyph names that are character codes in hexadecimal are read; a compressed page whose `stream` keyword has a space after it is no longer empty.
  - go-fast-core v0.15.1 (from v0.15.0) and go-fast-msbin v0.17.2 (from v0.17.1): `.ppt` files take 15 % less time, `.doc` 10 % and `.xls` 6 %; what is written is the same.

## v0.14.0 (2026-12-23)

- **Pins go-fast-pdf v0.17.0, go-fast-rtf v0.16.1, go-fast-msbin v0.17.1 and go-fast-ooxml v0.19.1.** Each library's changelog has the detail; what reaches this command, one line each:
  - go-fast-pdf v0.17.0 (from v0.16.3): the entries of a list of references, `[1]`, `[2]`, ..., are list items, each by itself. They were paragraphs, and two could run together.
  - go-fast-rtf v0.16.1 (from v0.16.0): the text of a shape written in one group with its text box is kept, and so is what was read of a footnote, a comment or a text box that is open where the text limit stops the reading; a picture in a note in a text box follows the note.
  - go-fast-msbin v0.17.1 (from v0.17.0) and go-fast-ooxml v0.19.1 (from v0.19.0): the number of a footnote or an endnote made of a language's words is in the language of its reference, `Premier` in a French text; it was English.

## v0.13.1 (2026-12-23)

- **Pins go-fast-rtf v0.16.0 and go-fast-pdf v0.16.3.** Each library's changelog has the detail; what reaches this command, one line each:
  - go-fast-rtf v0.16.0 (from v0.15.1): text that is not escaped is read as UTF-8 where all of it in the file is UTF-8, whatever code page the file names, with the warning `text.encoding_detected`: `Rodríguez` was `RodrÃguez`.
  - go-fast-pdf v0.16.3 (from v0.16.2): labels and numbers of matplotlib figures set in a font without glyph names are read; they came out as noise.
- **The npm package `go-fast-docs` is published once npm lists the packages of its six platforms.** In the first minutes of v0.13.0 an install could end without an error and without the program; installing again mends it.

## v0.13.0 (2026-12-23)

- **Pins the libraries' releases of 2026-12-23.** Each library's changelog has the detail; what reaches this command, one line each:
  - go-fast-core v0.15.0 (from v0.14.0; schema 0.5): numbers with every digit stored, `Options.Rounded`, and the name of a sheet as a heading in Markdown and HTML and a line in plain text.
  - go-fast-ooxml v0.19.0 (from v0.18.0): numbers with every digit stored, in charts too; the font of a run in an Excel cell is read wherever it stands in the run's properties, so that Arial in a cell of Symbol is not given in Greek letters; `xml:space="preserve"` on the root element of a Word part keeps the spaces between words.
  - go-fast-msbin v0.17.0 (from v0.16.0) and go-fast-odf v0.16.0 (from v0.15.0): numbers with every digit stored, in charts too.
  - go-fast-email v0.16.0 (from v0.15.0): a message or mailbox with blank lines or a few lines of text before it is read, and says so.
  - go-fast-xml v0.21.0 (from v0.20.0): the dates, links and identifiers of a feed and its items are in the text, as tables of names and values.
  - go-fast-pdf v0.16.2 (from v0.16.1), go-fast-html v0.19.1 (from v0.19.0) and go-fast-rtf v0.15.1 (from v0.15.0): on go-fast-core v0.15.0; nothing else reaches this command.
- **A message or a mailbox that begins with blank lines is recognised by
  its content**, as go-fast-email v0.16.0 reads it. Without the ending
  `.eml` or `.mbox` such a file was not taken for mail.
  - `TestDetect` has one of each; both failed before the change.
- **A spreadsheet's numbers have every digit the file stores, and `-rounded`
  gives them as the cells show them.** A cell of 840.582 that shows 841 was
  `841` in Markdown, HTML and text, and in the JSON without `-cells`; it is
  now `840.582`, and `29.536178%` in a cell that shows 29.54%. It is so in
  `.xlsx`, `.xls` and `.ods` files, and in charts.
  - The Python package has `rounded=True`, the npm package `rounded: true`.

## v0.12.0 (2026-12-22)

- **`gofast` writes HTML**: `-format html`, for every format it reads. One document is a page; several that go to one output are one
  page; with `-dir` each has a page of its own. It has what the Markdown has, and merged cells, underlining, the numbers of a list
  and the places that links lead to (go-fast-core's README, HTML). `-fragment` writes an `<article>` in place of a page.
  Drawings of Windows (WMF, EMF) are SVG in it with `-images files` or `data`.
  - The Python package has `format="html"` and `fragment=True`, and the npm package `format: 'html'` and `fragment: true`.
- **Pins the libraries' releases of 2026-12-22.** Each library's changelog has the detail; what reaches this command, one line each:
  - go-fast-core v0.14.0 (from v0.12.1; schema 0.5): documents written as HTML, and drawings of Windows as SVG; the room for making pictures as the document shows them is 16 times `MaxDecodedBytes`, from 8; JPEGs are written in less than half the time, with other bytes than before and the same with every version of Go.
  - go-fast-pdf v0.16.1 (from v0.15.0): a scanned page stored in layers is one picture; a JPEG 2000 image is given as a JPEG, or a PNG where it has transparency; paragraphs set double on a page of lines set single are whole more often; the pictures made at the same time may take 1 GiB together, from 256 MiB, which is faster for scanned books and takes more memory.
  - go-fast-ooxml v0.18.0 (from v0.17.0): reading a presentation allocates less for each slide.
  - go-fast-msbin v0.16.0 (from v0.15.0): a list label in words keeps its language where the text is not proofed (`.doc`); a damaged workbook with two tables of shared strings is read by the last alone.
  - go-fast-odf v0.15.0 (from v0.14.0): a shape with a coordinate too large for a number has no box that is turned inside out.
  - go-fast-html v0.19.0 (from v0.18.0): a warning `limit.exceeded` where a path of JSON or YAML is too long to be given as an anchor.
  - go-fast-rtf v0.15.0 (from v0.14.0), go-fast-email v0.15.0 (from v0.14.0) and go-fast-xml v0.20.0 (from v0.19.0): HTML output of their own commands; nothing else reaches this one.

## v0.11.0 (2026-12-21)

- **`Extractor.ChildReads` says whether an embedded document is read, so the text drawn in its picture is given once** (README, Child). A library that reads the text drawn in the WMF/EMF picture of an embedded document asks `Options.ReadsChild`, which calls `Options.ChildReads`. `Extractor.ChildReads` returns the `gofastcore.ChildReadsFunc` that goes with `Child`, told by `Detect` and a look at what the file says of itself, so in doubt the answer is false and text is given twice rather than lost. `Extract` sets both when `Options.Child` is nil, and a program that sets `Child` sets `ChildReads` beside it. Where the document is read the `picture_text` note is left out; where it is not read, or is not opened within 256 KiB of decoded bytes for the look, it is given. The command sets it unless `-children=false` with text or Markdown output leaves embedded files out. New tests `TestChildReads` and `TestExtractSetsChildReads`. Over 8,609 development files of the Office, OpenDocument and RTF formats, 216 hold drawn text: their JSON has 623 such notes, where it would have 869 with every one given.
- **`-images files` saves pictures to files, which Markdown and JSON link to** (README, Pictures). `gofast -format markdown -images files -dir out reports/` writes each document with its pictures as links that work, the files in `out/images`; `-images-dir` names another folder, and `report.images` is the one of `-o report.md`. The same picture is one file however many documents hold it, named after its bytes; nothing in the folder is ever replaced or removed; a document whose picture cannot be saved fails and is not written. In JSON a picture has `src` in place of its bytes.
  - The Python package has `images_dir`, the npm package `imagesDir`.
- **Markdown has the formatting and the links of the document: `-spans` is on for it, and `-emphasis` with it** (README, flags). Bold, italic, struck out, code, superscript and subscript text are written as such, and links with their address; characters of the text that would be read as markup are escaped.
  - **What changes for present users, and how to have the old text back.** The Markdown of `gofast`, and of the Python and npm packages, changes without any option being given. `-emphasis=false` (`emphasis`) leaves out the formatting and the escapes and keeps the links; `-spans=false` (`spans`) leaves out the links of text too, and gives the text as it was but for pictures and the end of a heading like `Code #`, now `Code \#`. No option brings back two things: the line of a picture the file holds was `![](obj-63)`, a link that led nowhere, and is the comment `<!-- image -->` with the alternative text on the next line, or a link that works with `-images files`; and a link to a script (`javascript:`, `vbscript:`, `data:`), which `-spans` wrote, is its text alone. JSON and plain text are as they were, but for the `src` of a picture a web page names by `//host/` or under a `<base href>`.
  - **A picture a web page names by a relative address is a link only if it lies beside the page** (README, Pictures), from where the Markdown is written. The address was written as the page has it, and led nowhere from another folder; the others are the comment.
  - Measured against v0.10.0 over 27,160 development files of 16 formats: the Markdown of 19,267 changes. It grows by 52% for web pages and for MHTML, nearly all of it the addresses of links; shrinks by 10% for PDF and 5% for ODP, whose dead picture links are gone; and changes by less than 2% for every other format. Processor time for Markdown, one command for each set, the least of three runs: web pages (3,000) 2.34 s, where it was 2.09; XLS (890) 1.82 s, where it was 1.67; RTF (1,320) 1.01 s, where it was 0.97; PDF (1,089) 1.40 s, where it was 1.53.
  - New `TestPicturesAsFiles`, `TestPicturesBesidePage`, `TestPictureThatCannotBeSaved`, `TestPictureInOutlookMessage` (two synthetic messages in `testdata`), and a test of the same in the Python and npm packages.
- **Pins the libraries' releases of 2026-12-20.** Each library's changelog has the detail; what reaches this command, one line each:
  - go-fast-core v0.12.1 (from v0.10.0; schema 0.5): the flags for formatting and pictures that every command of the series shares; the data of a picture is the picture as the document shows it, upright and in the colours of a screen, and whole; `image.crop` says what a document cuts off a picture, at each side, and the size of the whole picture; a picture that cannot be given so is given as it is stored, with `image.as_stored`.
  - go-fast-pdf v0.15.0 (from v0.14.0): the data of an image is the picture as the page shows it; JBIG2 images are given with their data, as PNG; a scanned page that already holds its text says so; a picture that a page's clip cuts says so in `image.crop`; an object of more than 65,536 elements that an image names as its colour space, colour key, decode array or filters is read once and not for each image, and the file says so (`limit.exceeded`).
  - go-fast-ooxml v0.17.0 (from v0.16.1), go-fast-msbin v0.15.0 (from v0.14.0), go-fast-odf v0.14.0 (from v0.13.0) and go-fast-rtf v0.14.0 (from v0.13.0): the text drawn in WMF and EMF pictures is read, as a `note` of type `picture_text` after the picture; a WMF or EMF picture that paints one bitmap and nothing else is given as that bitmap, a PNG; the media type of these pictures is `image/wmf` or `image/emf`; a picture the document turns is given turned, one it crops is given whole with `image.crop`, and a JPEG of printing inks (CMYK) is given as an RGB JPEG. In Excel and PowerPoint files of 2007 and later, the picture of an embedded object, an ActiveX control or a signature line that only a VML drawing has is given.
  - go-fast-html v0.18.0 (from v0.17.0): `image.src` is the address of the web of a picture that a page names without a scheme; a JPEG or PNG whose EXIF data states an orientation is given turned or mirrored so, and a JPEG of four inks as RGB; a picture shown more than once has its data once.
  - go-fast-email v0.14.0 (from v0.13.0): an attached picture is given as a browser shows it; in a mailbox the HTML body of each message shows the pictures of that message, where two messages gave one `Content-ID` to different pictures.
  - go-fast-xml v0.19.0 (from v0.18.0): its command takes the shared flags for formatting; nothing else reaches this command.
- **The check of what can be written knows the numbers of a crop**: a document whose `image.crop` holds a number that JSON cannot hold fails as the other such documents do, before anything is written (`TestUnwritableDocument`, `TestWritableLooksAtAll`).

## v0.10.0 (2026-12-16)

- **A Word document embedded whole in another (an `altChunk`) is read when its type is that of a document's main part.** Such a part is a `.docx` file whose media type in the package ends in `+xml` (`application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml`), and `Detect` sends every type ending so to go-fast-xml, which refused the zip archive: the child had no text and the warning `child.unsupported`, where `gofastooxml` gives its text. A type ending in `+xml` no longer decides for an input that begins as a zip archive does; its name, then its bytes do. Of 7,227 Office development files, two had such a child.
  - New `TestDetectPackageDeclaredXML`; it failed before the change.
- **`-cells` is described as the libraries' commands describe it.** The flag's help read "record the cells of spreadsheets with their types and formulas", which left out the stored values and read as if the cells themselves came only with the flag; it now reads "report what the cells of a spreadsheet hold besides what they show: formulas, types and stored values", the sentence `gofastodf` has (`gofastmsbin` and `gofastooxml` say the same of a workbook). The README's table of flags and the Python and Node packages' descriptions of the option say the same. The flag does what it did.
- **Pins the libraries' releases of 2026-12-16.** Each library's changelog has the detail; what reaches this command, one line each:
  - go-fast-core v0.10.0 (from v0.6.4; schema 0.4, one field added): a block, a table's row and an embedded file can carry the label of the printed page they are on (`loc.page_label`); Markdown keeps a paragraph a paragraph, a list item an item and a footnote one, and writes nothing for a table with no text; a character from U+0080 to U+009F is read as the windows-1252 character it stands for, where it was removed, and the document says so (`text.c1_read_as_windows_1252`); a cut zip archive with stored members or zip64 sizes is recovered in more cases; the line on standard error for a document cut at a limit says so in plain words and names the option that raises it.
  - go-fast-pdf v0.14.0 (from v0.13.0): a number or a letter at the start of a line is the marker of a list item only in a list; pages, rows and attached files carry the page's label; what the metadata packet (XMP) says beyond the document information is kept in the stored part, and a date that is not one is kept as written; a file that encrypts only its attached files is read; the default of `-max-decoded-bytes` grows with the file (1 GiB and 8 times its size); what a hostile file can make the reader hold is bounded in more places.
  - go-fast-ooxml v0.16.1 (from v0.15.0) and go-fast-msbin v0.14.0 (from v0.13.0): the text of a spreadsheet's cell keeps the white space at its ends; the entry chosen in a drop-down form field is read; what a master puts on a slide follows one rule in `.pptx`, `.ppt` and `.odp`; blocks at no cell and in no box say where in the file they are; the date of the last printing is `metadata.extra.printed`; text nested deeper than 512 elements is read; a `.pptx`, `.docx` or `.xlsx` lists at most 4,096 embedded files. A `.docx`, `.xlsx`, `.pptx` or `.vsdx` that `-max-decoded-bytes` or `-max-text-bytes` cuts always says so (`limit.exceeded`), where slides, sheets, pages or stored data could be missing with no word, and is cut at the same place however many processors read it.
  - go-fast-odf v0.13.0 (from v0.12.0): the numbers of lists are counted as LibreOffice shows them; a cell covered by a merge keeps what it holds; a table cell its style hides is `hidden`. **The date of the last printing is `metadata.extra.printed`; it was `print_date`.**
  - go-fast-rtf v0.13.0 (from v0.12.0): the labels of a list in words are written in the language the file states; the entry chosen in a drop-down form field is read; more number formats of notes are read.
  - go-fast-html v0.17.0 (from v0.16.0): each block of an EPUB that states its printed pages carries the page's label; a page that names an encoding not decoded is read as UTF-8 when it is valid UTF-8; HTML and JavaScript in the `data:` address of a frame are read; the tree of a page follows the HTML standard in seven more places, the text past the bound on nesting is kept in tables too, and the note of an attribute has the `display` reasons of its element.
  - go-fast-email v0.13.0 (from v0.12.0): the text of a message outside its parts ("This is a multi-part message in MIME format.") is stored data, which Markdown and text leave out without `-stored`; a `Date` that cannot be read is flagged and one reads the same on every machine; an Outlook message whose RTF body is cut says so.
  - go-fast-xml v0.18.0 (from v0.17.0): a date with a zone and no time is read, and one that cannot be read is flagged; a document that names an encoding not known is read, not refused; an HTML page inside an XML document is handed over whole up to 64 MiB, where it was cut at 1 MiB.
- **Over 53,947 development files of every format, against v0.9.0**, the JSON of 13,037 differs: of 1,722 of 2,640 PDF and XPS files, 2,560 of 7,227 Office files of 2007 and later, 1,389 of 2,038 of Office 97-2003, 3,070 of 3,975 OpenDocument, 81 of 1,320 RTF, 414 of 7,823 messages, mailboxes, calendars and contact lists, 2,431 of 10,254 HTML, Markdown, text, EPUB and the like, and 1,370 of 18,670 XML. They are the files in which the libraries' own commands differ between the same versions, and 35 more: 34 in which only an embedded file does, which the command of one library lists and this one reads, and one XML spreadsheet named `.xls`. Most differences are beside the text: the place of a block (`loc`), `metadata.extra` (2,593 OpenDocument files have `printed` for `print_date`), values a PDF's metadata packet holds (1,314 files), the white space at the ends of cells. The Markdown of 18,688 files differs, most by go-fast-core's rules for lists and tables: the items of a list are indented as it nests and no further, and a table with no text is left out. One PDF (only its attached file is encrypted) and one XML invoice (its encoding is not one; it is there twice) were refused and are read; none is refused that was read, and none takes 30 s.
- **One file alone is read with all the processors its library can use.** The command reads several files at once, each by one worker, and did so for a single file too: a large report was read a page at a time while the other processors stood idle, where `gofastpdf` read it with all of them. Without `-j`, a single file now gets them: one that is named, standard input, or the only file of a known format in a directory. An archive or a mailbox holds many and is read as before, and so are several files. Where `-j` is given, it holds: with `-j 2` or more one worker reads a file, with `-j 1` all the processors do, as before. The output is the same either way, which the 25 largest development files of each format and three larger ones show, in JSON, Markdown and with pictures and spans, read by one worker and on 4 and 24 processors. That holds for a file that a limit cuts, too: five files each of `.docx`, `.pptx`, `.xlsx` and `.vsdx`, at six limits each, gave the same in 20 runs without `-j` and 20 with `-j 2`. go-fast-pdf, go-fast-ooxml and go-fast-msbin read one file in parallel; the other libraries do not, but a PDF or an Office file attached to a message, or embedded in a document of theirs, is. It takes more memory, which `-j 2` avoids. On 4 processors: a PDF of 423 MB 5.6 s and 1,395 MB before, 2.9 s and 1,671 MB now; a workbook of 20 MB 0.52 s and 120 MB, now 0.19 s and 169 MB; an `.xls` of 38 MB 0.17 s and 134 MB, now 0.11 s and 165 MB. On 24, the PDF takes 2.3 s and 2,556 MB.
  - New `TestOneFileWorkers`, which failed before the change.
- **The Python and Node packages: output of the command that cannot be read is an `ExtractError`.** A line that is not JSON, or one cut off because the command was killed, raised a bare `JSONDecodeError` in Python and ended `extract_many`; in Node it was a `SyntaxError`, from `extract` and `extractBytes` thrown where no caller could catch it, which ended the program. Now `extract` and `extract_bytes` (`extractBytes`) raise or reject with an `ExtractError` that has the file's path; `extract_many` (`extractMany`) gives such a line as a result with that error and goes on, and where the command was killed ends with an `ExtractError`, whose path is that of the document its output is cut off in. So it does where the command ended between two lines with status 1, as Windows ends a process (`taskkill`) and an interrupt ends the command: that is also the status of a run that could not read a file, and the files not reached were missing with no word. The packages now look for the line in which the command counts what it read, which is its last; the `stderr` of the error therefore holds its notes on files read and skipped too. In Node a line longer than a string can be (512 MiB) is such a result too.
- **The Python package: `timeout=0` is no limit in `extract` and `extract_bytes`**, as in `extract_many` and in the Node package. It made every call fail at once.
  - New `test_output_that_cannot_be_read`, `test_command_ended_with_status_1` and `test_document_that_cannot_be_written`, in Node `output that cannot be read`, `the command ended with status 1` and `a document that cannot be written`; they failed before the change, as `test_time_limit_of_a_file` does with its new case. New `test_batch_to_its_end`, in Node `a batch to its end`, hold the packages to the last line the command really writes.
- **A file that begins with another format's signature is no longer read as a PDF because `%PDF-` stands in its first 1 KiB.** `Detect` looked for `%PDF-1.` or `%PDF-2.` in the first 1 KiB before it tested the signatures a file begins with, so a zip or tar archive whose first member is a PDF stored as it is, and an OpenDocument file with an early stored PDF, went to go-fast-pdf when no name decided (standard input, a file or member with no known extension): `tar c a.pdf b.pdf | gofast -` gave one document, the last PDF, and no error. The signatures at the start (zip, gzip, tar, RTF, an OLE compound file) are now tested first, then `%PDF-`, then the text formats. A named file is decided by its extension as before. Over 19,058 files, one changes its format by bytes (an OpenDocument presentation that was read as the PDF of a chart in it: 1 part instead of 18); the 3 PDFs with one to five bytes before `%PDF-` are still PDFs.
  - New `TestDetectSignaturesBeforePDF` and `TestStdinTarOfPDFs`; they failed before the change.
- **An archive member's name keeps a colon that is not a drive's.** Any name whose second character was a colon lost its first two characters: `1:30 notes.txt` became `30 notes.txt`, `a: b.txt` became ` b.txt`, and `1:x.txt` and `2:x.txt` became one name. Only a drive is taken off now: a letter and a colon before a slash or backslash (`C:/Users/x/a.txt` is still `Users/x/a.txt`).
  - New `TestMemberPathColon`; it failed before the change.
- **The members an archive leaves out count against `Extractor.MaxArchiveMembers`.** An archive read as one document (`Extractor.Extract`, an archive attached to a message) listed every member it left out (encrypted, a name that is not a path inside the archive, a hard link to nothing, damaged) as a child, whatever their number: the bound of 10,000 held only for the members read. A zip of 20,000 members with the encryption flag gave 20,000 children and held 8.6 MiB more, about 440 bytes for each, and no `limit.exceeded`. Members left out are now counted with the others: at most 10,000 children, read or left out, and the rest counted in `limit.exceeded` ("members past 10000 were not read (10000 members)"). A tar past the bound no longer keeps its members' names for its hard links. The command's own walk of an archive it is given keeps nothing and is unchanged. Beside the bound is now written why it is 10,000 and not the 4,096 of the embedded objects of go-fast-odf, go-fast-rtf, go-fast-msbin and go-fast-pdf: an archive's members are documents in their own right, as the documents one XML file hands over are (go-fast-xml, 10,000).
  - New `TestSkippedMembersBounded`; it failed before the change.
- **`-envelope` names the kind of what the command itself refuses.** The bounds on an archive (`-max-archive-bytes`), on a member (`-max-member-bytes`), on the nesting of archives (`-max-depth`) and on standard input (`-max-input-bytes`) were all kind `failed`, where the same bound met by a library is `limit_exceeded`; so Python's `LimitExceeded` and Node's `LimitExceededError` were never raised for an archive. A damaged archive, and an encrypted member, were `failed` too. They are now `limit_exceeded`, `malformed` (a damaged archive or member) and `unsupported` (an encrypted member: no password opens it, as the encryption of zip members is not read, which its reason now says; go-fast-ooxml names an encrypted member of a package the same). In the package, `ErrLimit` wraps `gofastcore.ErrLimitExceeded` and `ErrArchive` wraps `gofastcore.ErrMalformed`, with their messages unchanged, and the new `Skipped.Err` says what kind of reason left a member out. The message for standard input past its bound now ends ": gofastcore: limit exceeded", as a library's does. A name that is not a path inside the archive, a sparse member, a compression method not decoded and a hard link to a file not in the archive stay `failed`.
  - New `TestEnvelopeKindsOfArchives`, `TestArchiveErrorsWrapCore` and `TestEncryptedMemberUnsupported`; they failed before the change.
- **A member of an archive that no library reads is skipped, not a failure.** One picture in a zip made the run fail: `gofast site.zip` (a page, a picture, a style sheet) said "site.zip/logo.png: gofast: no library reads …", "2 documents, 1 not read", and exited 1, where the same files in a directory exit 0. Such a member (binary data: a picture, audio, an executable) is now noted on standard error ("site.zip/logo.png: binary data, which no library reads", not under `-quiet`) and counted apart in the summary ("2 documents, 0 not read, 1 skipped"); the exit status is 0 if nothing else failed. With `-envelope` its line is `{"path":...,"skipped":"binary data, which no library reads"}` where it was an `error` of kind `unsupported`, so Python's `Result.skipped` and Node's `skipped` are set and `error` is not (`ok` is false, as before). The documents are the same: every other member is still read whatever its name, and a member that could not be read (encrypted, damaged, past a bound) is still an error. A file no library reads that is named on the command line is refused, as before. The README, the help of `-envelope` and `-quiet`, and the wrappers' documents now say what `skipped` is: this, and a tar hard link to a member read under its own name; they said "an archive member not read", which was an `error` line in every case but the hard link.
  - New `TestMemberNoLibraryReads`, and a test of `skipped` in the Python and Node packages; they failed before the change.
- **A directory with nothing to read is said, and is not a failure.** `gofast DIR`, for a directory that is empty or holds no file of a known extension, exited 1 with nothing on standard error and no `-envelope` line; beside another input the same directory was passed over and the run exited 0. Now it says `gofast: no file of a known format in DIR` on standard error (under `-quiet` too), counts it as skipped in the summary and gives it a `skipped` line under `-envelope`, in its turn; the exit status is the same with it as without it, 0 when it is the only input, since nothing failed to be read. Through the wrappers, `extract(DIR)` raised "gofast wrote nothing" and now gives an `ExtractError` of kind `skipped` with that reason; `extract_many([DIR])` yielded nothing and now yields the `skipped` result. The README now states the rule for symbolic links in a directory, which the code already followed: they are not followed, to a file or to a directory (a link named on the command line is read).
  - New `TestDirectoryWithNothingToRead`, and a test in the Python and Node packages; they failed before the change.
- **A member's name that is not UTF-8 is read, not replaced by U+FFFD.** In a zip written without the UTF-8 flag (the writer's OEM code page: older Windows tools) or a tar written in a Latin-1 locale, each run of bytes that is not UTF-8 became one U+FFFD, with no warning: "Résumé de réunion.txt" had U+FFFD for each é, and "éèê.txt" and "êèé.txt" were both U+FFFD and `.txt`, one name (under `-dir` the second was written with `~2`). A zip member's name is now the one its Info-ZIP Unicode Path field (`0x7075`) gives, when the member has one and its checksum is the name's; otherwise it is read as code page 437, the zip format's encoding for a name without the flag. A tar member's name is read as windows-1252 (Latin-1 for every letter), the encoding of the systems such tars come from: "été.txt" and "Résumé de réunion.txt" from a Latin-1 locale are read as written; the five bytes windows-1252 gives no character are written `%81`, `%8D`, `%8F`, `%90`, `%9D`. The member's document carries `input.repaired` at warning, saying that the encoding is not stated and which was assumed, code page 437 or windows-1252 (`Member.Repaired` in the package); a member that is left out says it with its reason (`Skipped.Repaired`). French lower-case letters and É are the same bytes in code pages 437 and 850; other capitals in a zip, and a zip name written in windows-1252, are read wrongly, which is why the warning. No two names become one. Whether a name is UTF-8 is tested on the name itself, so a UTF-8 name without the flag, or beside a comment that is not UTF-8, is kept as it is. Only `Source.Name`, the envelope's path and the file name under `-dir` change, and only for such archives.
  - New `TestMemberNamesNotUTF8`, `TestMemberNameCodePage`, `TestTarNamesWindows1252` and `TestTarNamesLatin1`; they failed before the change.
- **An encrypted Word, Excel or PowerPoint document of 2007 or later is sent to go-fast-ooxml by its bytes.** Such a file is an OLE compound file; with an Office extension it went to go-fast-ooxml, but with no name that decides (standard input, no extension, the bytes given to Python's `extract_bytes` or Node's `extractBytes`) it went to go-fast-email, which refused it as "an OLE compound file that is neither an Outlook message nor a Word, Excel or PowerPoint 97-2003 file", with the password or without: through the wrappers such a file given as bytes could never be opened. A compound file that go-fast-msbin's `Detect` does not name and that holds the streams `EncryptionInfo` and `EncryptedPackage` (go-fast-core's `envelope.Detect`, the test go-fast-ooxml makes) now goes to go-fast-ooxml: "password required" without the password, the document with it. The same holds under an Office 97-2003 name (`.doc`, `.xls`, `.ppt`), where go-fast-msbin refused it. An envelope under rights management is not told this way (the same streams hold an Office document or an XPS one), and goes where it went. Of 2,035 Office 97-2003 development files, 4 are such envelopes: each was refused by go-fast-msbin and is refused by go-fast-ooxml, with the reason their encryption gives.
  - New `TestDetectEncryptedOffice` and `TestEncryptedOfficeByBytes`, and a test in the Python and Node packages; they failed before the change.
- **A plain `.gz` file no longer sets aside up to 1 GiB of `-max-memory-bytes`, nor allocates a 64 MiB buffer.** The one file a `.gz` holds has no stated size, so 1,032 times the compressed size (the most deflate can make) was taken from `-max-memory-bytes` for it, and a buffer of that size, up to 64 MiB, was allocated: 53 MB for a file of 51 KB, and for any `.gz` over about 1 MB the whole 1 GiB a member may take, so that at most four such files were read at once whatever `-j`. The buffer now starts at the size of the compressed file and doubles as it fills, and what is held is the buffer, as it grows. Measured on files that do not compress, held for the member and bytes allocated by the walk: 1,049 bytes of `.gz`: 1,083,592 held and 1.35 MB allocated before, 1,049 and 0.23 MB now; 51,225 bytes: 52,865,224 and 53.2 MB, now 51,225 and 0.37 MB; 307,245 bytes: 317,077,864 and 67.7 MB, now 307,245 and 0.87 MB; 2,097,337 bytes: 1,073,741,824 and 69.5 MB, now 2,097,337 and 4.46 MB. A `.gz` read as a document (`Extractor.Extract`, a `.gz` attached to a message) allocated the same buffer and is read the same way now (53.2 MB before, 0.34 MB now, for the file of 51 KB). No document changes. The cost: a file that compresses well is copied as its buffer doubles, and may hold up to twice what was read.
  - New `TestGzipMemberHeldAsRead`; it failed before the change.
- **A damaged `.gz` of one file gives what was decompressed, flagged.** A `.gz` cut short, one whose checksum or length at its end is missing or wrong, and one with bytes after its end (zero padding, appended text) gave an error and no document, though `zcat` reads the text (1,356,642 of 1,945,270 bytes for a file cut at 70 %, and all of it in the other cases); a `.tar.gz` cut short already gave the members before the cut, and a zip cut short the members found. What was decompressed before the damage is now the member, whose document says so with `input.repaired` at warning (`Member.Repaired` in the package), and the archive is then reported damaged, as a cut zip is: an error line for the `.gz`, kind `malformed`, exit status 1. Read as one document, the archive has `input.repaired` at error and the member is its child (it was refused whole). The error now says what is wrong in plain words ("the file is cut short", "bytes that are no gzip data follow its end") before the decoder's own. `Walk`'s comment, which promised "the members before the damage" for every archive, is now true of a gzip file too.
  - New `TestGzipDamaged` and `TestGzipCutShort`; they failed before the change.
- **Messages and documents made exact.**
  - Under `-dir`, two documents whose files would have the same name (one file name under two directories given, one archive given twice, a member named twice) were noted as "another document's file has the same name but for case"; the note now says "has the same name", and "but for case" only where that is the difference. It is written once the file is, not before.
  - Under `-dir`, a document whose name is longer than a file's may be (a zip member's name may be 65,535 bytes) was lost with "file name too long". A name longer than 200 bytes is now cut to that length, its start then `~` and eight hexadecimal digits that stand for the whole name, and the note says so.
  - An archive read as one document and cut by `Extractor.MaxArchiveBytes` said "the limit on decoded bytes (Limits.MaxDecodedBytes) was reached", a limit the caller had not set; it now names `Extractor.MaxArchiveBytes` and its value. Cut by `Limits.MaxDecodedBytes`, it says so as before.
  - `-o FILE` where `FILE` cannot be created (its directory does not exist) read every input and then failed; the run now ends before anything is read. And a run that wrote no document to `FILE` (every input failed, or a directory with nothing to read) left it there, empty; a file the run made is now removed then (one that was there before is emptied when the run begins, as it was, and stays).
  - The help of `-max-memory-bytes` says that -1 means no limit, as it does.
  - README: the JSON is indented when the inputs come to one file that is not an archive, and never for standard input (it said "one input"); an OpenDocument or EPUB file is known by its bytes only when `mimetype` is its first member (12 of 3,783 OpenDocument and EPUB files of the survey have it elsewhere and 12 have none: by their bytes alone they are plain zip archives; their names decide); a path that is not valid UTF-8 has U+FFFD in the `-envelope` line; `Limits.MaxDecodedBytes`, when set, bounds an archive read as one document in the place of `MaxArchiveBytes`.
  - Python and Node: the documents say that the path `-` is the command's standard input, not a file of that name (`./-`).
  - New `TestSameNameUnderDir`, `TestLongNameUnderDir`, `TestOutputFileCannotBeCreated`, `TestOutputFileNotLeftEmpty`, `TestMemoryBoundHelp` and `TestArchiveBoundMessage`; they failed before the change.
- **The help of the flags shared with the libraries' commands uses their words.** `-spans` ("report bold, italic and the like, and links, as spans"), `-images` ("pictures: meta (a block for each, with its place, size and alternative text), data (their bytes too) or none (no block for a picture; its alternative text is kept as a note)"), `-password` ("password of an encrypted file, and of encrypted files embedded in it"), `-max-decoded-bytes` ("decompressed bytes read from a file …") and `-max-input-bytes` ("size of a file read …") were described in words of this command's own; where the libraries differ among themselves the words are those most of them use. Two flags mean another thing than a library's flag of the same name, and their help and the README now say so: `-max-depth` bounds archives in archives and embedded documents, where `gofasthtml -max-depth` bounds the nesting of elements (which this command leaves at its default); `-charset` is used only where no set is declared or recognised, where the `-charset` of `gofasthtml` and `gofastxml` is the encoding of every input. No flag's behaviour changes.
  - New `TestSharedFlagHelp`; it failed before the change.
- **The Node package no longer ends the caller's process with an error it cannot catch.** Three cases threw outside every `try`/`catch`, and the process exited 1. (1) `extractBytes` with more data than a pipe holds (over about 64 KiB) when the command stops reading early, for data over `maxInputBytes` or an option it refuses: `write EPIPE` on the command's standard input, which had no `error` listener; the same when `signal` aborted while the data was being written. (2) `extractMany` with `signal`: aborting, during the run or before the call, gave an unhandled `AbortError`. (3) `extractMany` when the command cannot be started (`GOFAST_BINARY` names no file): an unhandled `ENOENT`. Now `extractBytes` rejects (with the command's error: a `LimitExceededError` for data over the bound; with an `AbortError` for an abort) and `extractMany` throws from the loop (an `AbortError`; the system's error for a command that cannot be started, as `extract` gives it). The Python package raised a catchable exception in each case already; its documents now name the two that are not `ExtractError`s, as Node's do: `subprocess.TimeoutExpired` for a `timeout` that passes, and `FileNotFoundError` or `PermissionError` for a command that cannot be started.
  - New tests in `npm/test` for each case (they failed before the change), and in `python/tests` for a timeout, a command that cannot be started and data refused early.
- **The release workflow checks before it publishes.** `.github/workflows/release.yml` published the GitHub release, the Homebrew cask and the Scoop manifest, and only then checked that the binary says the tag's version; a failure there left a release out with no attestation, and nothing can be taken back from a registry. It also ran for any tag beginning with `v`, on any commit. Now, before anything is published: the tag must be a release's (`vMAJOR.MINOR.PATCH`; a pre-release such as `v1.2.3-rc1` stops with a message, as PyPI, npm, Homebrew and Scoop would each take it for the newest version), its commit must be on `main` (`git merge-base --is-ancestor`), and the command built on the runner with GoReleaser's flags must say the tag's version. The attestation is made as soon as the files exist, before the check of the released binary, which stays and stops the Python and npm packages if it fails. The actions of this workflow are pinned by commit, with the version beside each (the workflow holds the tokens and the identity that publish). Cost: one more build of the command for the runner, about a minute, on a release only; no pull request or push runs it.
  - New `TestReleaseWorkflow` (the order of the steps, the guard, the pins); it failed before the change. The workflow was not run.
- **`-max-text-bytes`: the default grows with the size of the file, 256 MiB and 8 times its bytes** (go-fast-core's `Limits.TextLimit`). It was 256 MiB for a file of any size, which cuts large files that are simply full of text: of an XML file of 154 MiB 39% of the text was given, of a workbook of 78 MiB 30%. A value that is set is used exactly as given, and -1 is no limit, as before. A file in an archive has the default of its own size. What a hostile file may take grows with its size too: a document may take 16 times the limit in memory (go-fast-core's README, "How much text a file may become"), so a service that reads files from strangers sets `-max-text-bytes` itself.
- **`-timeout`: the longest one file may take, 30 s by default.** A file that takes longer, with the files embedded in it, fails with one line that names it and the limit; nothing of it is written, the next file is read, and the exit status is 1. The time counts from when the reading of the file starts by a worker, not while it waits for its turn, nor while standard input or a pipe is read. A file could hold up a batch for as long as it liked. `-timeout 0` is no limit, as before. The default comes from measurement: on a Raspberry Pi 4 with 2 GB the slowest legitimate file that fitted in its memory took 23.8 s beside other work; a PDF report of 423 MB, read there by `gofastpdf` four pages at a time with `GOMEMLIMIT=1000MiB`, took 36.7 s: it needs a longer `-timeout` on such a board, and a longer one still where one worker reads it (`-j`). A member of an archive is a file, and its time includes its decompression: one that passes the limit there fails in the same way, and the next member is read. In a `.tar.gz` the rest of such a member is still decompressed to reach the next one, within the bound on the archive's size; with `-envelope` the kind of the error is `limit_exceeded`. Every go-fast command has the flag, with the same sentence in its help.
  - New `TestTimeout`, `TestStartFile`, `TestMemberTime` and `TestWalkStopsPassingOver`; they failed before the change.
- **The Python and Node packages: `timeout` in `extract_many` and `extractMany`**, the longest one file may take, in seconds and in milliseconds (`0`: no limit). Without it the command's 30 s applies. In `extract` and `extract_bytes` (`extractBytes`) a file that passes the command's limit now gives `LimitExceeded` (`LimitExceededError`), where a call that took longer gave the document before; with a `timeout` of the call's own, which is over the whole call as before, no other limit of time applies.
  - New `test_time_limit_of_a_file` and `the time limit of a file`; they failed before the change.
- **A document that cannot be written as JSON fails by itself** ("the document cannot be written as JSON: ..."). JSON holds no time with an offset of 24 hours, and a message, a web archive, an EPUB, Markdown, an OpenDocument file or an XML file can state one (`Date: Thu, 1 Feb 2024 10:00:00 +2400`); nor one whose year is past 9999, which an Office file can give. Such a document ended the whole run: the files after it were not read, the message did not name it, and a line of `-envelope` or a file of `-dir` or `-o` could be left cut in the middle. Now it is an error with its name, as for a file that cannot be read, also where only a file embedded in it states such a date (an attached message): a line of its own with `-envelope` (kind `failed`), exit status 1, counted as not read, nothing of it written, and the next file is read. Markdown and text hold no such time and are written as before.
  - Whether a document can be written is found out before its first byte goes out, by a look at its times, numbers and kinds. This takes 1% more instructions for text of 440 KB, 2% for a text file of 400 bytes and 0.2% at most for Word, Excel, PowerPoint and PDF files, and no memory.
- **`-o` holds each document as soon as it is written, and no part of one after an error.** After an error while writing, a full disk included, the file is cut back to the end of the last whole document; the run could leave hundreds of KB of one that was not whole. A run that is killed leaves every document written before; up to 4 KB of them could be missing.
- **A new file of `-dir` is whole or is not there.** It is written under another name beside its place (`.gofast-XXXXXXXX.tmp`) and takes its own once it is whole. The renaming takes about 5 microseconds a file (20,000 tiny files in 329 ms, 222 ms before). A file that was there is written to directly, as before, and is empty after an error. A document whose file cannot be written counts as not read in the last line; it counted as read.
- **`-o` on a named pipe ends when the pipe's reader has gone.** The command had the pipe open for reading too, and waited for ever for itself; now it says `broken pipe` and exits 1.
  - New `TestUnwritableDocument`, `TestCanWriteAsWriteJSON`, `TestWritableLooksAtAll`, `TestFullDisk`, `TestStopped`, `TestOutputInPlace` and `TestOutputPipe`.
- **`gofast` writes the JSON of a document as it goes, not made whole first** (go-fast-core's `Document.WriteJSON`), with `-dir` and `-envelope` too. The JSON was made in a buffer beside the document, which for a large one took more memory than the document: a workbook of 78 MiB (884 MB of JSON), read whole, peaks at 1.4 GiB where it took about 4.5, and an XML file of 154 MiB (1.35 GB) at 2.9 where it took 7 to 8 (4 processors). The bytes are the same.
  - New `TestJSONWrittenInPieces`; it failed before the change.

## v0.9.0 (2026-12-10)

- **Pins the libraries' releases of 2026-12-10.** Each library's changelog has the detail; what reaches this command, one line each:
  - go-fast-core v0.6.4 (from v0.5.0; schema 0.4 unchanged): the XML scanner the XML readers share counts what breaks a rule of XML that it reads past, which the readers report in `input.repaired`; it cuts a tag, processing instruction or reference longer than its 16 MiB token limit there, with `limit.exceeded`, and reads on, where the rest of the part was lost; and it passes over a document type declaration out of place, and reads a quoted literal of one that holds a `<` to its closing quote.
  - go-fast-pdf v0.13.0 (from v0.12.0): XMP metadata, XFA forms and XPS parts report what breaks a rule of XML and pass over a document type declaration, where it stopped them; where `-max-decoded-bytes` and `-max-text-bytes` cut a PDF or XPS document, the output no longer depends on the number of workers; links in the cells of tables are kept; the scripts of Rendition actions and XFA templates are read or counted; every bound on links, names, patterns and associated files counts what it leaves out.
  - go-fast-ooxml v0.15.0 (from v0.14.0): a part with a document type declaration that declares anything is read, not lost (`part.failed` before), and an Office document saved as one XML file with one is read, not refused (see below); a relationships part that breaks off is named in `input.stream_damaged`; a tag longer than 16 MiB, or XML nested deeper than 512 elements, no longer loses the rest of the part; `MACROBUTTON` and `PRINT` fields, links to `javascript:` and `vbscript:` addresses and ActiveX controls count as active content, `DATABASE` and `RD` fields as outside references.
  - go-fast-msbin v0.13.0 (from v0.12.0): the same fields and script links in Word 97-2003 documents, and ActiveX controls in every format; every form field of a Word document names its field, a ticked check box says so, and the macros run when a field is entered and left are given; a Word 6/95 paragraph given without its number, a Word 6/95 template's AutoText and its WordBasic macros are counted; what an action of a presentation would run is read as text.
  - go-fast-odf v0.12.0 (from v0.11.0): what breaks a rule of XML is reported; XML nested deeper than 512 elements no longer loses the rest of the stream; what active content runs or does is given as text, and what cannot be is counted in `input.unread_content`; every block of the stored part, a header or footer laid out as a table and a tracked deletion's note record their location.
  - go-fast-rtf v0.12.0 (from v0.11.0): `MACROBUTTON` and `PRINT` fields, links to script addresses and form fields' entry and exit macros count as active content, `DATABASE` and `RD` fields as outside references; a form check box gives its state and every form field its name; the tracked-changes warning counts "1 insertion", not "1 insertions".
  - go-fast-html v0.16.0 (from v0.15.0): **an SVG image without an XML declaration is read as markup** (D3), its text and not its tags, named `.svg` or not; the code of event handler attributes and of script addresses is read as text into the stored part; a script counts as active content only when code of it is read (one only loaded from an address is an outside reference); a script in a `data:` address is read; an `applet` is an outside reference. It removes the deprecated constants `WarnNestingFlattened` and `WarnMetadataTruncated`, which this module never named.
  - go-fast-email v0.12.0 (from v0.11.0): **a bounce's delivery report is read by go-fast-email itself.** The delivery status (`message/delivery-status`) and the header of the message returned (`text/rfc822-headers`) of a `multipart/report`, and their UTF-8 forms, were handed to this module, which read the status as plain text and the header as a message; each is now an embedded document of format `eml` with one `message` part: the status a paragraph for each group of fields (the report's, then each recipient's), every field in the metadata; the header returned as a message's header, its media type `text/rfc822-headers`. The same in an Outlook message and a TNEF stream.
  - go-fast-xml v0.17.0 (from v0.16.0): what breaks a rule of XML that was read past with no repair is reported in `input.repaired`; a tag longer than 16 MiB is cut and the document read on; a document type declaration whose identifier holds a `<` is read to its end.
- **An Office document saved as one XML file with a document type declaration that has an internal subset, or with two, goes to go-fast-ooxml** (Flat OPC, Word 2003's XML document, Excel 2003's XML spreadsheet). It went to go-fast-xml, as go-fast-ooxml refused it before v0.15.0, and was read as generic XML, its entities expanded; go-fast-ooxml now reads it as the Office document it is, passes the declaration over, keeps a reference to an entity it declares as written (`&e;`) and says so with `input.repaired`. The root is now found with go-fast-core's XML scanner, as go-fast-ooxml finds it (its `internal/xmlroot`), so that what is sent there is what it reads, comments and processing instructions inside an internal subset included. `TestDetectOfficeXML` (its two cases of such files now expect go-fast-ooxml; new cases: a quote in a comment of the subset, a `<` in an identifier, Flat OPC, UTF-16, and a subset before another root or one too long, which stay with go-fast-xml), `TestOfficeXMLWithSubset`, `TestSVGWithoutDeclaration`.
- Over the shared corpus (10,313 dev and 3,414 held-out files, held-out run and counted only), against the main branch on the libraries of v0.8.3, with `corpusdiff`: the exit status and messages are the same for every file; JSON changes in 53 dev and 15 held-out files, JSON with spans in 54 dev and 15 held-out, Markdown in 1 dev file and no held-out one. By library, in the dev files: go-fast-html, 17 HTML pages, 1 MHTML page, 1 EPUB and 4 feeds (the HTML go-fast-xml hands it), in `input.active_content` (scripts only loaded from an address no longer counted) and in the stored part (the code of event handlers, `javascript:` addresses and a script in a `data:` address, read as text); go-fast-odf, 22 OpenDocument files, the blocks of their stored part now with their location, and in 3 presentations, 1 spreadsheet and 1 text the code of an event listener, a macro or a script file read as text into it; go-fast-xml, 5 XLIFF files, whose `input.repaired` now also counts what breaks a rule of XML (characters XML does not allow, a prefix not declared, an XML declaration naming an encoding the file is not in); go-fast-ooxml, 2 damaged Visio files, whose `input.repaired` does the same; go-fast-rtf, 1 RTF file, whose form check box says `checked` (the one Markdown change). go-fast-pdf, 1 XPS document, in JSON with spans only: 44 cells of its tables gain the link they hold (`table.cells`). The held-out files that change are of the same kinds (6 HTML, 1 MHTML, 2 flat OpenDocument, 4 OpenDocument text, 2 feeds). No PDF, other XPS, Office 97-2003, other Office Open XML, email or archive file changes; no file of the corpus is a bounce or an Office document saved as XML with an internal subset.
- The README's status line names v0.9.0 and the version of each library it pins.
- **An archive cut by the decode limit says so in core's words**: its `limit.exceeded` is worded by go-fast-core's `DecodeLimitMessage`, as every library's is: "the limit on decoded bytes (Limits.MaxDecodedBytes) was reached; the rest of the archive was not read", where it said "the limit on decoded bytes was reached; ..." without naming the limit. `TestArchiveDecodeLimitMessage`.

## v0.8.3 (2026-12-08)

The command and the libraries as in v0.8.2.

- **The packages' descriptions are reworded**: npm, PyPI, the Homebrew cask, the Scoop manifest and the `.deb` and `.rpm` packages now say "Extract text and tables from PDF, Office, OpenDocument, email, HTML, XML and more, each block traced to its source", and the npm and Python READMEs open the same way.
- CI fails on phrasing these projects no longer use (`.github/banned-phrases.txt`).

## v0.8.2 (2026-12-08)

The command and the libraries as in v0.8.1.

- **npm: the platforms' packages are in the go-fast-docs organisation's scope**, `@go-fast-docs/linux-x64`, `@go-fast-docs/linux-arm64`, `@go-fast-docs/darwin-x64`, `@go-fast-docs/darwin-arm64`, `@go-fast-docs/win32-x64` and `@go-fast-docs/win32-arm64`, as esbuild's are in its own; the package to install is still `go-fast-docs`. npm's spam detection refused the name `go-fast-docs-win32-x64` at v0.7.4, v0.8.0 and v0.8.1, so `go-fast-docs` itself was never published, and nothing could install the four unscoped packages that were (`go-fast-docs-linux-x64`, `-linux-arm64`, `-darwin-x64`, `-darwin-arm64`); they are deprecated.

## v0.8.1 (2026-12-08)

The command and the libraries as in v0.8.0.

- **Linux packages**: each release has a `.deb` and an `.rpm` for amd64 and arm64 (`sudo apt install ./gofast_0.8.1_amd64.deb`, `sudo dnf install ./gofast-0.8.1-1.x86_64.rpm`), which install `gofast` in `/usr/bin` and its licence, notice and readme in `/usr/share/doc/gofast`. They are in the checksums and the attestation with the archives. Each pull request installs both, runs the command and removes them.
- **Scoop**, on Windows: `scoop bucket add aoshei https://github.com/AOShei/scoop-bucket`, then `scoop install aoshei/gofast`. The release writes the manifest to the bucket, as it writes the Homebrew cask to the tap.

## v0.8.0 (2026-12-08)

- **The module moved to `github.com/go-fast-docs/go-fast`**, with the repository, which is now in the go-fast-docs organisation: `go install github.com/go-fast-docs/go-fast/cmd/gofast@latest`. Earlier versions stay available under the old path, `github.com/AOShei/go-fast`, from the Go module proxy. Releases, Homebrew (`brew install AOShei/tap/gofast`), PyPI and npm keep their names.
- Pins the libraries at their new paths: go-fast-core v0.5.0, go-fast-pdf v0.12.0, go-fast-ooxml v0.14.0, go-fast-msbin v0.12.0, go-fast-odf v0.11.0, go-fast-rtf v0.11.0, go-fast-html v0.15.0, go-fast-email v0.11.0 and go-fast-xml v0.16.0, each the move of the version pinned before. What the command writes is unchanged: over the shared corpus (10,313 dev and 3,414 held-out files, held-out run and counted only), against v0.7.4, JSON, JSON with spans and Markdown are the same for every file, with the same exit status and messages.
- **Attestations**: from this release, `gh attestation verify <file> -R go-fast-docs/go-fast`. Those of v0.7.0 to v0.7.4, made before the move, are held under the repository's former owner: `gh attestation verify <file> --owner AOShei`.
- The Python and npm packages' links (homepage, source, changelog) name the new repository.
- **The README no longer says the Node.js package is on npm from v0.7.4.** v0.7.4 published four of its seven packages: npm has not yet accepted the name of the package for Windows on x86-64, and the packages for Windows and `go-fast-docs` itself are published once it has.

## v0.7.4 (2026-12-07)

The command and the libraries as in v0.7.3.

- **The npm package is published.** v0.7.3's release did not reach npm: it named each package's file as `npm-packages/<file>.tgz`, which npm takes for a GitHub repository (`user/repo`), and nothing was published. The release now runs `npm/publish.sh`, which names them `./npm-packages/...`, and each pull request runs the same script with `--dry-run`, so the step is checked before a release. v0.7.3 is on PyPI and Homebrew as released; on npm the first version is v0.7.4.

## v0.7.3 (2026-12-07)

The command and the libraries as in v0.7.2.

- **Node.js: `npm install go-fast-docs`**, for Linux, macOS (13 or later) and Windows, on x86-64 and arm64, Node 22 or later, with types for TypeScript. As the Python package does, it runs the `gofast` binary of its version: `extract(path)` and `extractBytes(data)` give a promise of the document (the JSON model as an object, or Markdown or text), `extractMany(paths)` an async iterator over many through one command, as they are read, each with its error if it has one; errors are classes named by their kind (`NotFoundError`, `MalformedError`, `PasswordRequiredError`, ...). The binary is in one package per platform (`go-fast-docs-linux-x64`, ...), which npm installs as an optional dependency on that platform only; `npx gofast` is the command. Each release builds the packages from its archives (`npm/build_packages.py`) and publishes them to npm with provenance; each pull request builds them and runs the package's tests on Linux (x86-64 and arm64), macOS and Windows, with Node 22 and the current Node. [npm/go-fast-docs/README.md](npm/go-fast-docs/README.md).

## v0.7.2 (2026-12-07)

The libraries as in v0.7.1. Without the two new flags, the command writes what it wrote.

- **Python: `pip install go-fast-docs`** (`import gofast`; PyPI refused `go-fast` as too close to an existing `gofast`), for Linux, macOS (13 or later) and Windows, on x86-64 and arm64, Python 3.10 or later. A wheel for each platform carries the `gofast` binary of the release and runs it: `extract(path)` gives a document (the JSON model as a dict, or Markdown or text), `extract_bytes(data)` one from its bytes, `extract_many(paths)` many through one command, as they are read, each with its error if it has one; errors are exceptions named by their kind (`NotFound`, `Malformed`, `PasswordRequired`, ...). Installing it installs the command too. Each release builds the wheels from its archives (`python/build_wheels.py`) and publishes them to PyPI by Trusted Publishing, with no token stored; each pull request builds them and runs the package's tests on Linux (x86-64 and arm64), macOS and Windows, with Python 3.10 and 3.14. [python/README.md](python/README.md).
- **`-envelope`**, for programs that run the command: a JSON line for each input, in order, with the path as given and the document, or the error and its kind (`not_found`, `malformed`, `password_required`, ...), or why an archive member was skipped. Without it, a failure is only a message on standard error, and a document names only its file, not its directory.
- **`-password-env NAME`**: the password from an environment variable, which only the user who runs the command can read, where a command line can be read by every user of the machine. The Python package passes passwords so.
- The release notes are checked in a job of their own, so that a failed check does not hold back the Python package.

## v0.7.1 (2026-12-07)

The same code and libraries as v0.7.0; what changes is how it is published.

- **Homebrew, on macOS**: `brew install AOShei/tap/gofast`. Each release writes the cask to [AOShei/homebrew-tap](https://github.com/AOShei/homebrew-tap); it takes the macOS archives only. The binaries are not signed by Apple yet, so the cask removes the mark macOS puts on what is downloaded.
- **Release notes**: v0.7.0 was published with none, as `changelog: disable` in `.goreleaser.yaml` also skips reading the notes given; they were put on the release by hand. The release workflow now fails if a release's notes are not its section of this file.

## v0.7.0 (2026-12-07)

Pins go-fast-core v0.4.10, go-fast-xml v0.15.0 and go-fast-pdf v0.11.4; the others as in v0.6.8. The libraries' changelogs have the detail.

- **Binaries.** From this release, each version tag builds `gofast` for Linux, macOS and Windows, on amd64 and arm64, and publishes it on the releases page with SHA-256 checksums and a build-provenance attestation (`gh attestation verify <archive> -R AOShei/go-fast`); the release notes are the version's section of this file. README, "Install". The macOS binaries are not signed by Apple yet. The configuration (`.goreleaser.yaml`) is checked and every platform built on each pull request.
- **XML: the element path is in `loc.element`, not `attrs.element`** (go-fast-xml v0.15.0, on go-fast-core v0.4.10's new `Location.Element`). A program that reads the JSON of an XML document's blocks finds the path there. The reason is memory: the generic reader gave every block a map for it, which cost more than the block (a 16 MiB file of short paragraphs peaked at 356 MiB, now 232 MiB).
- **PDF**: two cleanups, the same output (go-fast-pdf v0.11.4).
- Over the shared corpus (10,313 dev and 3,414 held-out documents, held-out run and counted only), against v0.6.8, with `corpusdiff`: Markdown the same for every document, the same exit status and messages. JSON and JSON with spans change in 1,905 dev documents, all XML, and in 634 held-out documents, XML and one EPUB; with go-fast-xml held at v0.14.1 no EPUB changes, so its change, like the XML ones, is the path moved. go-fast-xml's own comparison over the corpus's XML (9,335 dev and 3,084 held-out files), with the path moved back, found no other difference.

## v0.6.8 (2026-12-07)

Pins go-fast-core v0.4.9, go-fast-msbin v0.11.1, go-fast-odf v0.10.3, go-fast-html v0.14.6, go-fast-xml v0.14.1, go-fast-email v0.10.5, go-fast-ooxml v0.13.4 and go-fast-pdf v0.11.3; go-fast-rtf as in v0.6.7. The libraries' changelogs have the detail.

- **A small file that stands for far more costs memory in proportion to the limits, not to what it stands for**, in every library. go-fast-core's new `limittest` holds one rule for all of them: an input that stands for at least 1,600 MiB (decompressed, repeated, expanded, declared), read under a limit of 4 and of 16 MiB, may hold at most 16 times the limit and 32 MiB. Each library's `TestAmplification` holds its cases; where a reader held what the input stands for (a sheet's cells reserved by its declared size, a formula shared by every cell, empty slides, entity expansions of markup, fonts and pages decoded side by side, a Markdown paragraph rendered whole), it now holds memory by the limit and says where it was cut. With several workers, a document a limit cuts is cut at the same place as with one (msbin, ooxml, pdf).
- **Defects found on the way**: with `-cells`, a cell of a Word 97-2003 workbook no longer carries the formula of the cell before it (msbin); a presentation's damaged compressed object is damaged, not over the limit (msbin); an embedded file a limit stops is `limit.exceeded`, not `child.failed` (odf); an Outlook property stream the file cannot give in full is reported (email); a PDF whose first page passes the limit keeps that page, cut (pdf).
- Over the shared corpus (10,313 dev and 3,414 held-out documents, held-out run and counted only), against v0.6.7, with `corpusdiff`: Markdown the same for every document, the same exit status and messages; JSON and JSON with spans the same but for one held-out Outlook message, whose change comes from go-fast-email v0.10.5 (with email at v0.10.4 and the rest as here, none changes) and is in JSON only, as go-fast-email's reported damaged property streams and listed attachment sizes are.

## v0.6.7 (2026-12-07)

Pins go-fast-msbin v0.11.0; the others as in v0.6.6. The libraries' changelogs have the detail.

- **Word 6/95 numbered paragraphs have their numbers** (msbin v0.11.0, part of msbin #58): a paragraph of a numbered list is a list item with its number (`1.`, `1)`, `(C)` and so on), counted as Microsoft Word counts them; where Word's counting was not seen, the paragraph has no number rather than a guessed one. Outline levels and heading-style numbering stay unnumbered. **Changes JSON and Markdown output** of Word 6/95 documents with numbered lists.
- A tar member of the old regular-file type is read as it was: `archive/tar` gives it as a regular file. Output unchanged.
- For whoever releases: `internal/corpusdiff` compares a release with the code here over the shared corpus (see the README), and every library's CI now runs staticcheck, govulncheck and an API comparison with its last release.
- Over the shared corpus (10,313 dev and 3,414 held-out documents, held-out run and counted only), against v0.6.6, with `corpusdiff`: JSON, JSON with spans and Markdown the same for every document, the same exit status and messages. It holds no `.doc` file; over msbin's 904 `.doc` files, 6 change in all three outputs, the same 6 as in msbin's own check (5 dev, 1 held-out).

## v0.6.6 (2026-12-05)

Pins go-fast-core v0.4.8, go-fast-html v0.14.5, go-fast-msbin v0.10.1, go-fast-rtf v0.10.2, go-fast-xml v0.14.0 and go-fast-email v0.10.4; the others as in v0.6.5. The libraries' changelogs have the detail.

- **An NITF image's attributes carry the profile's prefix** (xml v0.14.0): `mime-type`, `height`, `width` and the other `media-reference` attributes are now `nitf.mime_type`, `nitf.height`, `nitf.width` and so on, also for NITF inside a NewsML-G2 item. **Changes JSON output** of NITF files with images.
- **A multipart/related message's `start` parameter is read after the 64th parameter** (core v0.4.7, email v0.10.4), so the root is the part it names.
- **A header of encoded words that never end is read faster** (core v0.4.8): the search for a word's end stops at the first space; 120,000 such words take 4.3 ms where they took 32 ms (amd64; 12 ms where 467 ms on 386). Output unchanged.
- **Word 6/95 footnotes and endnotes have their place, and DDE fields and the document's bounds are said** (msbin v0.10.1). In every Word document, fields nested more than 64 deep cost a bit each (200,000 nested fields: 80 s to 0.04 s); a link nested that deep is not given.
- **EPUB member names and media types holding control characters** are cleaned (html v0.14.5). **In an RTF document that encapsulates HTML, an object's picture names its own embedded document** (rtf v0.10.2), not the one before it.
- Over the shared corpus (10,313 dev and 3,414 held-out documents, held-out run and counted only), against v0.6.5: Markdown the same for every document, the same exit status and messages; JSON differs in 5 NITF files (2 dev, 3 held-out), their images' attribute keys only. It holds no `.doc` file, so msbin's Word changes are checked in msbin.

## v0.6.5 (2026-12-04)

Pins go-fast-core v0.4.6 and every library at its latest: go-fast-pdf v0.11.2, go-fast-ooxml v0.13.3, go-fast-msbin v0.10.0, go-fast-odf v0.10.2, go-fast-rtf v0.10.1, go-fast-email v0.10.3, go-fast-html v0.14.4, go-fast-xml v0.13.1. The libraries' changelogs have the figures.

- **Word 6/95 documents give their headers and footers, comments, field codes and links** (msbin v0.10.0), as Word 97 to 2003 documents do; each run is decoded in its font's code page. Their list numbers stay unread (msbin #58).
- **A name from a file is given as a path only if it is text** (core v0.4.6's `PathOK`): a part, member, storage or stream whose name holds a control character (C1, or U+0000) is read and gives no path, where some gave one that `Validate` refuses (ooxml, msbin, email, html; found by fuzzing). An EPUB's embedded file is named without such characters.
- **Non-ASCII text is cleaned faster** (core v0.4.5): French about a fifth faster to clean, CJK twice as fast; the text the same.
- Over the shared corpus (10,313 dev and 3,414 held-out documents, held-out run and counted only), against v0.6.4: JSON and Markdown the same for every document, the same exit status and messages. It holds no `.doc` file, so msbin's Word 6/95 changes are measured on msbin's own corpus (17 dev and 5 held-out Word 6/95 documents change).

## v0.6.4 (2026-12-04)

Pins go-fast-core v0.4.4, go-fast-html v0.14.2 and go-fast-xml v0.13.0; the others as in v0.6.3.

- **A formula's number is in the Markdown and text** (core v0.4.4): after the formula in text, and after the display in Markdown (inside it, as `\tag*`, for LaTeX). **Changes Markdown and text output** of numbered formulas.
- **HTML reads each element's attributes twice less** (html v0.14.2): 0.7% faster, its text the same.
- Over the shared corpus (dev and held-out, held-out run and counted only), against v0.6.3: JSON the same for all 13,710 documents, the same exit status and messages; Markdown changes in 5 JATS articles, their numbered equations.

## v0.6.3 (2026-12-04)

Pins go-fast-core v0.4.3 and go-fast-xml v0.12.0; the others as in v0.6.2.

- **A paragraph's marker is in the Markdown and text** (core v0.4.3): the labels XML profiles keep as markers (legislation's subsection numbers, patent paragraph numbers, abstract labels, speakers in plays, figure labels, Service Public's boxes) were in the JSON and missing from the rendered text. **Changes Markdown and text output** of XML files with such labels.
- Over the shared corpus (dev and held-out, held-out run and counted only), against v0.6.2: JSON the same for all 13,710 documents, the same exit status and messages; Markdown changes in 3,273 XML files, those with such markers.

## v0.6.2 (2026-12-04)

Pins go-fast-ooxml v0.13.1, go-fast-msbin v0.9.0, go-fast-rtf v0.10.0 and go-fast-xml v0.11.0; the others as in v0.6.1. The libraries' changelogs have the figures.

- **The picture an embedded object shows names its document** (`Attrs["child"]`) in Word 97-2003 documents and RTF files too, as in .docx and ODF; **an object of a workbook says which sheet and cell it stands at** (`Source.Origin`).
- **go-fast-xml's `children` numbers documents from 1**, as `child` does everywhere. **Changes output** of XML files with embedded documents: each value is one more.
- **A large Word document takes half the memory to read** (go-fast-ooxml v0.13.1; output unchanged).
- Over the shared corpus (dev and held-out, held-out run and counted only), against v0.6.1: the same documents (13,710), blocks, children (8,817), exit status and messages; 17 more pictures name their object's document; XML files' `children` values one more.

## v0.6.1 (2026-12-04)

The first tagged release since v0.5.0: v0.6.0 (below) was not tagged, and ships here. Pins go-fast-core v0.4.2, go-fast-pdf v0.11.1, go-fast-html v0.14.1, go-fast-ooxml v0.13.0, go-fast-msbin v0.8.0, go-fast-odf v0.10.1, go-fast-rtf v0.9.1, go-fast-email v0.10.1 and go-fast-xml v0.10.1. The libraries' changelogs have the figures. With it, all ten fixes of the source-traceability audit are in the command.

- **`-loc-markers`** (core v0.4.2, fix 4): in Markdown and text, a line before each block with its place, its part and its location as the JSON gives it (`<!-- loc page 3 bbox=72,90.5,540,130 -->`, `[loc body 1 offset=1234 length=310]`), so that chunks of the rendered text keep their citations.
- **Table rows placed** (fix 8): each row of an HTML or Markdown table has its bytes, each row of a PDF or XPS table its box (`Table.RowLocs`), as CSV, JSON, YAML and XML rows already had.
- **Chart columns name their cells** (fix 10): `Table.ColLocs` gives each column of a chart's table the range it plots (`Sheet1!$B$2:$B$9`), in `.xlsx`, `.docx`, `.pptx` (naming the embedded workbook) and `.xls`.
- **Every attached file of a PDF gives its data's bytes** (pdf v0.10.1), so a file attached to the whole document (a Factur-X invoice's XML) is placed too.
- **PDF and XPS coordinates to two decimals** (pdf v0.11.1): 0.01 point, under a pixel at any resolution.
- Over the shared corpus (dev and held-out, held-out run and counted only), against v0.6.0: the same documents (13,710), blocks, children (8,817), exit status and messages; every child now says where it stands (8,817, the 4 Factur-X invoices' XML the last); 3,639 more table rows placed.

## v0.6.0 (2026-12-04)

Pins go-fast-core v0.4.1, go-fast-email v0.10.0, go-fast-html v0.13.0,
go-fast-odf v0.10.0, go-fast-ooxml v0.12.0, go-fast-pdf v0.10.0,
go-fast-rtf v0.9.0, go-fast-msbin v0.7.0 and go-fast-xml v0.10.0. The
libraries' changelogs have the figures.

- **Every embedded document says where it stands in its parent** (`Source.Origin`; the source-traceability audit's fix 9), as each library gives it: a mail part's bytes or Outlook storage; a PDF attachment's page and annotation area; an Office or EPUB member; an ODF frame's bytes; a `.doc`/`.xls` object's storage, a `.ppt` object's slide; an RTF `\object` group's bytes; an MHTML part's bytes; an XML element's bytes and anchor. **A member of a zip, tar or gzip archive gives its path in the archive** (`Loc.Path`). Over the shared corpus, every embedded document but 4 has one: the Factur-X/ZUGFeRD invoices attached to a whole PDF, on no page.
- **`-children=separate`** writes each embedded document, at any depth, as a document of its own after its parent, with `source.origin` (its path among the children, its parent's name, its place); JSON is then a line a document, also for one input, and under `-dir` the documents follow their parent in its file. `TestChildrenSeparate`.
- Over the shared corpus (dev and held-out, held-out run and counted only), the whole folders against v0.5.0: the same documents (13,710), children (8,817), exit status and messages; 8,813 children now say where they stand.

## v0.5.0 (2026-12-03)

Pins go-fast-core v0.3.4, go-fast-email v0.8.0, go-fast-html v0.12.0,
go-fast-odf v0.8.0, go-fast-msbin v0.5.2, go-fast-ooxml v0.10.2 and
go-fast-pdf v0.9.5; go-fast-rtf v0.7.1 and go-fast-xml v0.9.1 as before.
The libraries' changelogs have the figures.

- **`-key FILE`**: a private key for files encrypted for a certificate (Office files, PDFs with the public-key security handler), passed as `Options.Keys` to every library and to embedded documents; go-fast-core's `AddKeyFlag`, as every go-fast command now has it (audit U-5).
- **Every block of an `.eml` or `.mbox` file records its location in the file** (email v0.8.0): `Loc.Offset` and `Loc.Length`, its bytes, for its body text and its header fields.
- **EPUB traceability** (html v0.12.0): each chapter has its member path (`Part.Path`); a link inside the book names the member and id it points to; endnotes gathered in a chapter of their own take their mark from their first reference; with `-spans`, ids inside paragraphs are span anchors, so that a reference and its note link to each other both ways. **Changes output** of EPUBs.
- **A document held whole in a flat ODF file is extracted** (odf v0.8.0) and listed with the embedded documents, where it was counted as unread.
- **Word 95 files with extended characters are read in full** (msbin v0.5.2), where they gave half their text.
- **An Outlook item whose details are not read says so** (email v0.7.2): a calendar item, task, contact or contact list in a `.msg` or `winmail.dat` gives `input.unread_content`.
- Over the shared corpus (13,727 files; held-out run and counted only), one file per run, JSON and Markdown, against v0.4.2: same exit status in every run, and no other change than these. JSON differs for 88 dev `.eml`/`.mbox` files (their places in the file), 15 dev EPUBs, 2 dev `.msg` files with an attached message (its places) and 2 with an Outlook contact or task (the warning); Markdown only for the 2 dev EPUBs with endnotes in a chapter of their own (their marks). Held-out: 23 mail, 10 EPUB (3 in Markdown), 1 `.msg`.

## v0.4.2 (2026-12-03)

Pins go-fast-pdf v0.9.4; the other modules are as in v0.4.1 (go-fast-core
v0.3.1, go-fast-ooxml v0.10.1, go-fast-msbin v0.5.1, go-fast-odf v0.7.1,
go-fast-rtf v0.7.1, go-fast-html v0.11.1, go-fast-email v0.7.1,
go-fast-xml v0.9.1). What changes is go-fast-pdf's; its changelog has
the figures.

- **Scanned PDFs have their structure found** (pdf v0.9.2): the text an OCR layer draws with no ink gets headings, tables, lists, footnotes and running headers and footers, and keeps its `no_ink` reason.
- **No empty tables, rows or columns** (pdf v0.9.2): glyphs that hold only white space are in no cell of a table found by alignment.
- **A tagged PDF's paragraphs end paragraphs where a sentence ends** (pdf v0.9.3): the structure tree's P parts the layout's paragraphs only where the line before ends a sentence.
- **Running headers and footers that a PDF declares are taken as declared** (pdf v0.9.4): Pagination artifacts in the top or bottom tenth of a page are headers and footers with origin native, a single page read by itself too.
- Over the shared corpus (13,727 files, held-out files run and counted only), one file to a run, as JSON and as Markdown, this release and v0.4.1 write the same standard output, exit status and standard error for every file but two: the XPS specification (dev), whose tables are found as pdf v0.9.2 records, and one held-out file.

## v0.4.1 (2026-12-03)

Pins go-fast-core v0.3.1, go-fast-pdf v0.9.1, go-fast-ooxml v0.10.1,
go-fast-msbin v0.5.1, go-fast-odf v0.7.1, go-fast-rtf v0.7.1,
go-fast-html v0.11.1, go-fast-email v0.7.1 and go-fast-xml v0.9.1.
The output is unchanged.

- **An embedded PDF is read in place, without a second copy.** A file that a library decodes or reads into a buffer of its own (an email's base64 or quoted-printable attachment, an Outlook message's attached file, an Office or OpenDocument file's embedded object, an EPUB member, an MHTML part, an XML invoice's attached PDF) is handed over with core's `OwnedBytes`, and go-fast-pdf reads it where it is. Over 1,089 emails each carrying one PDF of go-fast-pdf's tuning set as a base64 attachment, 15.0% fewer bytes are allocated (16.2% over the 561 held-out PDFs, run and counted only), time within 1%.
- **XML read with a profile keeps less memory:** go-fast-xml gives a document a profile reads a smaller first room for its blocks (one block per 256 bytes of input, was 128). Over the corpus's XML read with profiles, the documents keep 6.9% less memory; time within noise.
- Over the shared corpus (13,727 files, held-out files run and counted only), the 1,650 emails above and the Office files with an embedded PDF, one file to a run, as JSON and as Markdown, this release and v0.4.0 write the same standard output, exit status and standard error for every file.

## v0.4.0 (2026-12-03)

Pins go-fast-core v0.3.0 (schema 0.4), go-fast-pdf v0.9.0, go-fast-ooxml
v0.10.0, go-fast-msbin v0.5.0, go-fast-odf v0.7.0, go-fast-rtf v0.7.0,
go-fast-html v0.11.0, go-fast-email v0.7.0 and go-fast-xml v0.9.0.

- **Breaking, in the JSON: a code block's language is `"language"` on the block, where it was `attrs.language`** (core's `Block.Language`, schema 0.4), from every library that gives one: HTML, Markdown, notebooks, front matter, JSON and YAML, subtitles, and the scripts and macros stored in PDF, Office, OpenDocument and XML files. A block with no other attribute has no `attrs`. `schema_version` is `"0.4"`. The Markdown is unchanged.
- **RTF is read faster:** go-fast-rtf's lexer fills one token in place and decodes pictures' hexadecimal data with a table (its changelog has the figures). HTML's structured data (JSON and YAML) is faster too, as its blocks no longer build an `attrs` map.
- Over the shared corpus (13,727 files, held-out files run and counted only), one file to a run, as JSON and as Markdown, this release and v0.3.0 write the same Markdown, exit status and standard error for every file, and the same JSON for every file once v0.3.0's `attrs.language` is read as `language` and its `schema_version` as `"0.4"`: 9,909 code blocks carry a language.

## v0.3.0 (2026-12-02)

Pins go-fast-core v0.2.5, go-fast-pdf v0.8.0, go-fast-ooxml v0.9.0,
go-fast-msbin v0.4.0, go-fast-odf v0.6.0, go-fast-rtf v0.6.0,
go-fast-html v0.10.0, go-fast-email v0.6.0 and go-fast-xml v0.8.0: the
post-release performance round of every library, with the same output.
What each library changes is in its changelog. Over the shared corpus
(13,727 files, held-out files run and counted only), as JSON and as
Markdown, one file to a run, this release and v0.2.0 write the same
standard output, the same exit status and the same standard error but
for the seconds of the last line, in all 54,908 runs. `gofast -j 1
-quiet` over the whole corpus as JSON with `GOMAXPROCS=1`, every
instruction of the process, best of 3: 213.7 billion instructions with
v0.2.0, 147.7 billion with this release (-30.9%), most of it the JSON
writing below; peak resident memory, least of 3 runs, 569 to 507 MiB,
where the runs of one build differ by up to 50 MiB.

- **Requires Go 1.26** (was 1.25), the oldest Go release still supported, as every module of the series now does (go-fast-core's README, Series conventions: the minimum follows Go's supported releases). CI tests Go 1.26 and the latest stable release.
- **The command writes JSON with `Document.AppendJSON`** (core's README,
  JSON) in place of a `json.Encoder`, with the same options (no HTML
  escaping; indented by two spaces for one input that is not an
  archive, one line per document otherwise, and in each file of `-dir`)
  and the same newline after each document. The JSON is appended to one
  buffer, held by the goroutine that writes documents in order, reused
  from one document to the next and let go after a document that leaves
  it larger than 64 MiB: between documents the command keeps at most
  that much, as much as the largest JSON written so far below that. The
  output is the same byte for byte: over the shared corpus (13,727
  files, held-out files run and counted only) and a zip, a tar.gz and a
  zip of archives made of its dev files, as JSON with one input and with
  several, each with spans and without, and as Markdown with one input
  and with several (`-j 2`), standard output, standard error (but for
  the seconds of the last line) and the exit status are those of the
  command before; and with `-dir`, as JSON and as Markdown, over a fifth
  of the dev files and the three archives (2,066 inputs, 2,144 files
  written), the same files with the same bytes. Measured with the
  processor's instruction counter over the whole process (every
  thread), `gofast -j 1 -quiet` over the corpus as JSON with
  `GOMAXPROCS=1`, the code before, the code before with only core
  v0.2.4, and this change in turns, best of 5: 218.83 to 148.71 billion
  instructions (-32.0%): core v0.2.4 alone -0.6%, and `AppendJSON` a
  further -31.6%. Peak resident memory, least of 5 runs: 619.9 to 436.7
  MiB, where the runs of one build differ by up to 80 MiB.

## v0.2.0 (2026-12-02)

Pins go-fast-core v0.2.3 (schema 0.3; was v0.1.31), go-fast-pdf v0.7.0,
go-fast-ooxml v0.8.0, go-fast-msbin v0.3.0, go-fast-odf v0.5.0,
go-fast-rtf v0.5.0, go-fast-html v0.9.1, go-fast-email v0.5.0 and
go-fast-xml v0.7.0. What each library changes is in its changelog; among
them, go-fast-html cuts no JSON or YAML value by size any more (go-fast
is not a text splitter: go-fast-core's README, Series conventions).

- **Breaking: `Extractor.DataBlockBytes` and `-data-block-bytes` are
  removed** (U-1). go-fast-html no longer packs JSON and YAML members
  into blocks of a size; a value is cut along its structure only.
- **XHTML is read as XHTML** (go-fast-html's format `xhtml`): a `.xhtml`
  file, an `application/xhtml+xml` input, or input with no telling name
  that begins with an XML declaration and has an `html` root
  (go-fast-html v0.9.1's `Detect`). A self-closing tag such as
  `<title/>` or `<script/>` closes its element; read as HTML it swallowed
  the rest of the body (a `.xhtml` page with `<title/>` gave no text).
- **An SVG with no XML declaration is read as markup** (U-2), by
  go-fast-html v0.9.0, which takes `<svg` as markup: its text, not its
  tags as plain text. A test now holds it.
- **OpenDocument master templates (`.otm`) and HTML templates (`.oth`)**
  are found in a directory, and the media types
  `application/vnd.oasis.opendocument.text-master-template`, `-text-web`
  and the four flat XML types (`-text-flat-xml`, `-spreadsheet-flat-xml`,
  `-presentation-flat-xml`, `-graphics-flat-xml`) go to go-fast-odf by
  their type (U-6); before, such inputs reached it by their bytes only.
- **README:** objects embedded through OLE (an Office file or a PDF
  wrapped in an OLE object) are no longer listed as not read: go-fast-ooxml,
  go-fast-odf and go-fast-rtf unwrap them with go-fast-core's `oleobject`,
  as go-fast-msbin does (U-4). The command's documentation lists every
  format read (U-7).
- The line on standard error naming a document's warnings of severity
  error is go-fast-core's `Document.Remarks`, as in every go-fast
  command; it is the same.

## v0.1.14

Pins go-fast-core v0.1.31 (after v0.1.17), go-fast-ooxml v0.7.6 (after
v0.7.3), go-fast-msbin v0.2.10 (after v0.2.2), go-fast-xml v0.6.3 (after
v0.5.3), go-fast-pdf v0.6.7 (after v0.6.2), go-fast-html v0.8.5 (after
v0.7.3), go-fast-odf v0.4.6 (after v0.3.1), go-fast-rtf v0.4.2 (after
v0.3.0) and go-fast-email v0.4.2 (after v0.4.0). No routing changes: no
library reads a new format, extension or media type.

- **One text builder for every library,** core's `blocktext`: white
  space, line ends (U+2028 and U+2029 are line ends), spans and display
  regions follow one set of rules. A span covers no white space at its
  ends, except a display region, which covers exactly what is hidden, so
  that taking it out leaves the text as shown.
- **Paragraphs joined into one block** (a note, a comment, a header or
  footer, a table cell) are joined alike by core's `Lines`, and a table
  among them by `Lines.AddTable`: rows on lines, cells parted by tabs.
- **Rules 8 and 9 of core's README, in every library:** a note's or
  cell's text is its own paragraphs and tables; removed text, field
  codes, comments, inner notes and pictures follow it as blocks of their
  own. A footnote, an endnote or a comment follows the block it stands
  in, without cutting it; one in a table cell follows the table; one
  attached to a shape follows the shape's text.
- **Hidden rows of Word tables are declared** (`.docx` and `.doc`), as a
  region of the whole row.
- **Word 6/95 documents** (go-fast-msbin): hidden text declared, text a
  tracked change removed given as notes, and formatting with spans.
- **Excel** (`.xlsx` and `.xls`): a comment or drop-down list on a cell
  of a table follows that table.
- **odf:** endnotes follow their paragraph rather than the end of the
  body, and comments on slides and drawing pages are read (they were left
  out).
- **Warnings name the encoding `UTF-8`** in html, as the other libraries
  do (it said `utf-8`).

## v0.1.13 (2026-11-28)

Pins go-fast-core v0.1.17 (after v0.1.15), go-fast-ooxml v0.7.3 (after
v0.7.1), go-fast-xml v0.5.3 (after v0.5.1), go-fast-pdf v0.6.2 (after
v0.6.0), go-fast-msbin v0.2.2 (after v0.2.1) and go-fast-html v0.7.3
(after v0.7.2). No routing changes.

- **Bytes that are not UTF-8 are checked once, by core's XML scanner,**
  and counted alike. go-fast-ooxml, go-fast-xml and go-fast-pdf report
  them as `text.unmapped_glyphs` ("N byte sequences are not valid UTF-8
  and are read as U+FFFD").
- **Encrypted packages are told by core's `envelope`**, in go-fast-ooxml,
  go-fast-pdf and go-fast-msbin. A rights-managed file known only by an
  `EUL-` licence is now refused as rights-managed.
- **go-fast-html's warning for bytes not valid in the encoding** says
  "are read as U+FFFD" (was "appear as"), in the singular for one.

## v0.1.12 (2026-11-27)

Pins go-fast-pdf v0.6.0 (after v0.5.0), go-fast-ooxml v0.7.1 (after
v0.7.0), go-fast-msbin v0.2.1 (after v0.2.0), go-fast-xml v0.5.1 (after
v0.5.0), go-fast-html v0.7.2 (after v0.7.1) and go-fast-core v0.1.15
(after v0.1.14).

- **XPS and OpenXPS are read, by go-fast-pdf.** By name (`.xps`,
  `.oxps`), by media type (`application/vnd.ms-xpsdocument`,
  `application/oxps`) or by the bytes: a zip archive whose package
  relationships lead to a fixed document sequence (type
  `.../fixedrepresentation`, in either namespace), as go-fast-pdf tells
  them. That test comes before the one for Office, since an XPS document
  has a content-types table as an Office file does; such files went to
  go-fast-ooxml, which refused them. An encrypted XPS document, a
  compound file, goes to go-fast-pdf by its name, which says what
  protects it; it went to go-fast-email, which refused it as an unknown
  compound file.
- **The `&#0;` warning everywhere.** ooxml v0.7.1 and xml v0.5.1 report
  character references to no character as `text.unmapped_glyphs`, as
  html does; xml's `input.repaired` message is as in v0.4.1 again. html
  v0.7.2 says such references "are read as U+FFFD", as ooxml does (xml
  says "appear as" until its next release).
- **Checked against v0.1.11 on the public corpus:** output changes in 14
  of 10,313 dev files and 3 of 3,414 held-out files. In dev, the 11 XPS
  files: 8 are read (the XPS specification, 453 pages, among them), where
  ooxml refused them, and 3 encrypted ones are refused by go-fast-pdf,
  which says what encrypts them; and three XML files whose
  `input.repaired` message is v0.4.1's again. In held-out (counted only),
  the 3 XPS files.

## v0.1.11 (2026-11-27)

Pins go-fast-core v0.1.14 (after v0.1.13) and go-fast-html v0.7.1
(after v0.7.0).

- **Office 2003 XML with a document type declaration goes to
  go-fast-ooxml.** A WordprocessingML 2003 or SpreadsheetML 2003 file, or
  Flat OPC, whose root comes after one document type declaration that
  declares nothing (`<!DOCTYPE Workbook>`, or one naming an external DTD)
  is read by go-fast-ooxml, which reads such files since v0.7.0; it went
  to go-fast-xml. A declaration with an internal subset, or a second one,
  still sends the file to go-fast-xml, since go-fast-ooxml refuses it.
  The scan of a declaration also skips quoted strings now, so a `>`
  or `[` inside an identifier or an entity's value is not taken for its
  end or a subset.
- **html v0.7.1:** a character reference that names no character
  (`&#0;`, a surrogate, a number past U+10FFFF) is counted in a
  `text.unmapped_glyphs` warning of its own.
- **core v0.1.14:** the XML scanner is faster in its default reading,
  which go-fast-ooxml and go-fast-odf use; a VBA project that names UTF-16
  as its code page is read as bytes again.
- **Checked against v0.1.10 on the public corpus:** every output is the
  same, in 10,313 dev files and 3,414 held-out files.

## v0.1.10 (2026-11-27)

Pins go-fast-ooxml v0.7.0 (after v0.6.0), go-fast-msbin v0.2.0 (after
v0.1.5) and go-fast-xml v0.5.0 (after v0.4.1).

- **All the libraries now read with go-fast-core's shared packages.**
  ooxml, msbin and xml dropped their own copies of the XML scanner, the
  character-set decoders, the Office package and compound-file readers
  and the Office helpers, as odf, html, rtf and email did in v0.1.9. Their
  CHANGELOGs have the details. What changes with it:
  - **ooxml:** some warning and error messages are reworded. A compound
    file embedded in a document and damaged is read past the damage and
    listed as unsupported, where it was listed as failed. Names are kept
    to 4 KiB. A SpreadsheetML 2003 file that starts with a document type
    declaration declaring nothing is still sent to go-fast-xml (the
    umbrella sends any such file there), so nothing changes for it here.
  - **msbin:** in Word 6/95 documents, a byte the code page leaves
    undefined in 0x80 to 0x9F is the C1 control (removed as text, counted
    as `text.control_characters_removed`), where it was U+FFFD counted as
    `text.unmapped_glyphs`; a lead byte before an ASCII letter keeps the
    letter; code page 950 decodes the HKSCS pairs. Names are kept to
    4 KiB.
  - **xml:** ISO-2022-JP, `cp936` and `latin9` are read. `&#0;` is
    U+FFFD and counted as a repair, and the `input.repaired` message
    names it.
- **Checked against v0.1.9 on the public corpus:** output changes in 3 of
  10,313 dev files and none of 3,414 held-out files. The three are XML
  (two XLIFF files and a feed) with a `&#0;`, whose `input.repaired`
  message now ends "a character reference to U+0000". The changes in
  Office and legacy Office output that the libraries measured are in
  their own test files, which this corpus does not hold.

## v0.1.9 (2026-11-27)

Pins go-fast-core v0.1.13 (after v0.1.11), go-fast-odf v0.3.1 (after
v0.3.0), go-fast-html v0.7.0 (after v0.6.0), go-fast-rtf v0.3.0 (after
v0.2.1), go-fast-email v0.4.0 (after v0.3.0) and go-fast-pdf v0.5.0
(after v0.4.0).

- **One copy of the shared code.** go-fast-core now holds the readers
  more than one library needs: character sets (`charset`), XML
  (`xmlscan`), Office packages (`opc`), compound files (`cfb`), MIME
  (`rfc822`), HTML character references (`entity`) and the text
  conventions and Office helpers. odf, html, rtf and email use them in
  these releases; ooxml, msbin, xml and pdf follow in theirs. New with
  them: html decodes ISO-2022-JP, email decodes KOI8, the ISO-8859 parts
  and Big5 with HKSCS, GBK byte 0x80 is the euro sign everywhere, and a
  byte a code page leaves undefined in 0x80 to 0x9F is the C1 control
  (removed as text), as the WHATWG Encoding Standard has it.
- **go-fast-pdf v0.5.0:** tables in files without tags, footnotes as
  blocks of kind footnote, paragraphs continued past them (its CHANGELOG
  has the measurements).
- **Checked against main on the public corpus:** output changes in 6 of
  10,313 dev files and 6 of 3,414 held-out files. In dev: three saved web
  pages whose subject, in ISO-2022-JP, is now decoded; a vCard whose value
  ends in a form feed, now a line break; an OpenDocument drawing that is
  refused either way, with its message reworded; a Factur-X invoice whose
  six short lines pdf v0.5.0 reads as paragraphs, not headings. In
  held-out (counted only): three saved web pages, one ics, one msg and
  one XML invoice.

## v0.1.8 (2026-11-27)

Pins go-fast-ooxml v0.6.0 (after v0.5.3).

- **Visio 2013 and later** go to go-fast-ooxml v0.6.0, which reads
  drawings, templates and stencils, with and without macros, under the
  format name `vsdx` (`Source.MIME` tells them apart): by name
  (`.vsdx`, `.vsdm`, `.vstx`, `.vstm`, `.vssx`, `.vssm`, in a directory
  walk too), by their six media types, and by their bytes: a zip with
  `[Content_Types].xml`, as before, or one whose package relationships
  (`_rels/.rels`) name a Visio document, which some programs write
  without `[Content_Types].xml`. The binary `.vsd` and the XML `.vdx`
  of Visio 2003-2010 are not read as Visio.
- **Checked against main on the public corpus:** output changes only
  in the Visio sets, 26 of 10,302 dev files and 12 of 3,411 held-out
  files. Before, 19 dev and 9 held-out Visio files were refused ("no
  Word, Excel or PowerPoint document"), and 7 dev and 3 held-out files
  were opened as zip archives, each member a document of its own (in
  dev: POI's 6 fuzzer cases, whose zip directory is damaged, so that
  detection by bytes cannot look for `[Content_Types].xml`, and a
  libvisio file without one). All 38 are now read as Visio, by their
  name.

## v0.1.7 (2026-11-26)

Pins go-fast-xml v0.4.1 (after v0.2.1) and go-fast-core v0.1.11 (after v0.1.9).

- **go-fast-core v0.1.11** (was v0.1.9). `gofast -stored=` also accepts
  the stored kinds `shape_data` and `linked_data` (core v0.1.10), which
  Visio drawings in go-fast-ooxml will use. Markdown and text join a
  continued paragraph to the one it continues when only footnotes stand
  between them, and write the footnotes after it (core v0.1.11): a
  paragraph cut by a page break, with the notes of the page's foot
  between, is one paragraph again.
  Against core v0.1.10 on the public corpus (13,713 files), the JSON,
  text and Markdown are unchanged: the released go-fast-pdf does not yet
  give footnotes between the pieces.
- **go-fast-xml v0.4.1** (was v0.2.1): 26 built-in profiles (were 13).
  New: electronic invoices (Cross Industry Invoice: Factur-X, ZUGFeRD 2,
  XRechnung; UBL: Peppol), DILA case law with KALI and CNIL, Canadian
  federal laws, translation files (TMX, XLIFF 1.x and 2.x), PubMed
  citations, news agency formats (NewsML-G2, NITF) and procurement
  notices (EU eForms, TED, BOAMP). Children: invoices and XLIFF files
  hand their base64 attachments to the library for their media type,
  NewsML-G2 an item's XHTML body and BOAMP a notice's HTML page to
  go-fast-html.
- **Translation files are routed to go-fast-xml by name**, in a
  directory walk too: `.xlf`, `.xliff`, `.tmx`, and the XLIFF 1.2 of
  Trados, Phrase and memoQ, `.sdlxliff`, `.mxliff`, `.mqxliff`. Not
  `.nitf` or `.ntf`, which binary imagery files also use: NITF stories
  are named `.xml`.
- **Factur-X and ZUGFeRD PDFs:** the invoice a PDF embeds reaches
  go-fast-xml and is read with the `cii` profile. Checked on 4 PDFs of
  the ZUGFeRD corpus (new dev set `pdf-facturx`); before, it was read as
  generic XML.
- **Checked against main (go-fast-xml v0.2.1) on the public corpus:**
  output changes in 4,640 of 10,302 dev files and, by hash, 1,574 of
  3,411 held-out files, all in the XML sets and the four Factur-X PDFs.
  The sets with a new profile change but for files still read
  generically or refused (dev: 18 of 223 invoices, 2 of 524 eForms
  notices, as go-fast-xml reports) and 63 of 1,436 DILA files already
  read with `legifrance`. Akoma Ntoso, CLML and JATS change in 14, 32
  and 1 dev files, where a section number written as its own paragraph
  now takes its own section's attributes (go-fast-xml v0.3.0). No other
  set changes.

## v0.1.6 (2026-11-26)

Pins go-fast-odf v0.3.0 (after v0.2.2).

- **OpenDocument drawings are read** (go-fast-odf v0.3.0): `.odg`, the
  template `.otg` and the flat `.fodg`, and the media types
  `application/vnd.oasis.opendocument.graphics` and `graphics-template`,
  are routed to go-fast-odf, by name in a directory walk too. A drawing
  is one part of kind `page` per page, its shapes in reading order, the
  text of its master page as header or footer. A drawing without a name
  already went to go-fast-odf, which refused it.
- **Old files are read without a false warning** (go-fast-odf v0.3.0): a
  document type declaration that declares nothing, as files of around
  2005 open their manifest and formulas with, is skipped, not refused.
- **Checked against v0.1.5 on the public corpus:** output changes in 66
  of 8,609 dev files: 50 of the 51 `.odg` (the other is a presentation
  saved as `.odg`, read as one before), all 15 `.fodg`, and one `.odt`
  that loses a false `input.stream_damaged`. By hash, 21 of 2,852
  held-out files change: all 16 `.odg` and 4 `.fodg`, and one `.odt`
  that gains an embedded formula. No other output changes.

## v0.1.5 (2026-11-26)

Pins go-fast-html v0.6.0 (after v0.5.0).

- **JSON and YAML are cut along their structure** (go-fast-html v0.6.0):
  blocks of whole values, 1 KiB by default, with their paths and the
  comments around them; a list of records cut across blocks (or at the
  top level) as a table, cells as written; JSON Lines a value a line;
  JSON with comments. `-data-block-bytes` (`Extractor.DataBlockBytes`)
  sets the block size.
- **Markdown front matter** (YAML or TOML) is the first block and fills
  the metadata (title, authors, description, tags, dates, every other key
  in `Extra["front_matter.<key>"]`, nulls kept as written).
- **More names are routed:** `.mdc` (Cursor rules), `.qmd` (Quarto) and
  `.rmd` (R Markdown) as Markdown; `.jsonc` and `.jsonlines` as JSON.
- **Checked against v0.1.4 on the public corpus:** output changes only in
  JSON, JSON Lines, YAML and Markdown with front matter: 178 of their 189
  dev files and 47 of their 51 held-out files (the dev files unchanged
  are one block either way, 385 bytes at most). No other output changes,
  in 8,354 dev files or, by hash, 2,781 held-out files.

## v0.1.4 (2026-11-26)

Pins go-fast-html v0.5.0 (after v0.4.4), go-fast-email v0.3.0 (after
v0.2.1), go-fast-core v0.1.9 (after v0.1.8), go-fast-pdf v0.4.0 (after
v0.3.1), go-fast-ooxml v0.5.3 (after v0.5.2) and go-fast-msbin v0.1.5
(after v0.1.4).

- **Five more formats are routed:**
  - web pages saved as one file (`.mht`, `.mhtml`, `multipart/related`
    saved by a browser), read by go-fast-html as the page with its
    images;
  - subtitles: SubRip (`.srt`) and WebVTT (`.vtt`, `.webvtt`), read by
    go-fast-html, a paragraph per cue with its times;
  - calendars (`.ics`, `.ifb`, `.vcs`, `text/calendar`) and contacts
    (`.vcf`, `.vcard`, `text/vcard`), read by go-fast-email, a heading
    and details for each event or person. A meeting invitation inside an
    email is read as a calendar.
  Files are recognised by name, media type and content (an MHTML header,
  a `BEGIN:VCALENDAR` or `BEGIN:VCARD` first line, the WebVTT signature).
- **PDF (go-fast-pdf v0.4.0):** paragraphs and reading order. A sentence
  is no longer cut where it passes between two copies of one typeface; an
  entry of a table of contents is a paragraph of its own; text in Hebrew
  and Arabic reads in the direction of its paragraph. See go-fast-pdf's
  CHANGELOG.
- Workbooks (go-fast-ooxml, go-fast-msbin through go-fast-core v0.1.9)
  are read about 1 to 2 percent faster; no cell changes.
- **Checked against v0.1.3 on the public corpus:** output changes only in
  the five formats routed now (ics, vcf, mht, srt, vtt): 302 of their 307
  dev files and 108 of their 109 held-out files, read as text before (the
  others are SubRip files of uncertain encoding, refused before and now).
  No other output changes, in 5,227 dev files or, by hash, 1,684 held-out
  files. (The PDF and Office corpora are compared in their libraries.)

## v0.1.3 (2026-11-25)

Pins go-fast-core v0.1.8 (after v0.1.6), go-fast-ooxml v0.5.2 (after
v0.5.0), go-fast-msbin v0.1.4 (after v0.1.3), go-fast-pdf v0.3.1 (after
v0.3.0) and go-fast-xml v0.2.1 (after v0.2.0).

- **Workbooks are read faster.** go-fast-ooxml and go-fast-msbin show a
  sheet's numbers through one engine, go-fast-core's `numfmt`, and
  remember what each format made of a value, so a number repeated on a
  sheet is copied, not worked out again (core's `numfmt.Cache`: 256
  entries a sheet in ooxml, 4,096 in msbin). No cell changes.
- go-fast-pdf v0.3.1 decompresses with go-fast-core's `inflate`; the
  error of a damaged stream in a warning begins `inflate:` where it said
  `zlib:`.
- go-fast-xml v0.2.1 changes only its own command.
- **Checked against v0.1.2 on the public corpus:** no output changes, in
  5,038 dev files or, by hash, 1,633 held-out files.

## v0.1.2 (2026-11-25)

Pins go-fast-xml v0.2.0 (after v0.1.0).

- **Web feeds** (go-fast-xml v0.2.0, after v0.1.0): RSS 0.91 to 2.0,
  RSS 1.0 and Atom 1.0 are read with go-fast-xml's new `feed` profile,
  each item a section with its title as a heading. The HTML an item
  holds (an RSS `description` or `content:encoded`, Atom `type="html"`
  or `"xhtml"`) is handed to the child reader and read by go-fast-html,
  so a feed is one document with an HTML document for each piece of HTML;
  before, that HTML was literal markup in the feed's text. `.rss` and
  `.atom` names now go to go-fast-xml, and a directory stands for them.
- go-fast-xml v0.2.0 also no longer counts, in
  `xml.unmapped_attributes`, the attributes that are in the output as
  notes.
- **Checked against v0.1.1 on the public corpus:** every change is in
  XML. 76 of the 76 dev feeds are read with the `feed` profile and give
  3,280 HTML children; all 3,356 documents pass `Validate`. In 87 other
  dev XML files only the `xml.unmapped_attributes` warning changes (16
  lose it). Held-out files, compared by hash: 64 change, all XML (24
  feeds).

## v0.1.1 (2026-11-24)

Pins go-fast-ooxml v0.5.0 (after v0.4.0) and adds go-fast-msbin v0.1.3;
the other libraries and go-fast-core v0.1.6 are as in v0.1.0.

- **Office documents saved as XML are read by go-fast-ooxml** (v0.5.0,
  after v0.4.0): Flat OPC (`pkg:package`, read as `docx`, `xlsx` or
  `pptx` with `extra.packaging` `flat_opc`), Word 2003's XML document
  (`w:wordDocument`, format `wordml`) and Excel 2003's XML spreadsheet
  (`Workbook`, format `spreadsheetml`). They are known by the root
  element and its namespace within the first 64 KiB, whatever their name
  or media type: before, they went to go-fast-xml, which read them as
  generic XML (deleted revisions as text, pictures as base64, no
  headings or cell formats). XML with a document type declaration stays
  with go-fast-xml. `application/vnd.ms-wordml` and
  `application/vnd.ms-spreadsheetml` go to go-fast-ooxml.
- **Word, Excel and PowerPoint 97-2003 files are read by go-fast-msbin**
  (v0.1.3): `.doc`, `.dot`, `.xls`, `.xlt`, `.xla`, `.ppt`, `.pps`,
  `.pot`, `application/msword`, `application/vnd.ms-excel` and
  `application/vnd.ms-powerpoint`, and any OLE compound file whose
  directory go-fast-msbin's `Detect` names, whatever its name; other
  compound files go to go-fast-email as before. A file named or declared
  as one of these is decided by its bytes: RTF, HTML or XML saved as
  `.doc` or `.xls`, and a zip named `.xls`, are read by the library for
  those bytes. Bytes no library reads go to go-fast-msbin, which names
  what they are. Attachments and embedded objects follow: Word, Excel
  and PowerPoint files attached to messages or embedded in RTF are now
  read. A directory now stands for these files too. Before, they were
  refused ("Office 97-2003 files are not read yet").
- **Checked against go-fast-msbin's corpus** (2,528 files): every file
  `gofastmsbin` reads gives the same document through `gofast`, apart
  from embedded documents, which `gofast` reads more of. Through
  `gofast`, 12 files that `gofastmsbin` refuses are read by their
  bytes: Excel and Word 2003 XML saved as `.xls` and `.doc` (3),
  Graphviz `.dot` files (3), JSON and text named `.doc` (2), `.xlsx` and
  `.docx` files named `.xls` and `.doc` (3), and a zip of XML files
  named `.xls` (1). Held-out files were
  compared by hash and format only. In the public corpus, 3 documents
  change: two messages with an attached `.doc`, and an RTF file with
  embedded Word, Excel and PowerPoint objects. A fourth changes only in
  the wording of the error for an embedded OLE object that is no
  Office file.
- **Checked:** the 42 such files of go-fast-ooxml's soak set give, through
  `gofast`, what `gofastooxml` gives (in one, only the wording of errors
  for embedded Office 97-2003 files, which the umbrella reads itself).
  The 5,036 documents of the public corpus's dev set, and its held-out
  set compared by hash, are unchanged from v0.1.0.

## v0.1.0 (2026-11-24)

The first version: one command and one package for every go-fast format,
and archives.

- **`cmd/gofast`**: reads files, directories and standard input in
  parallel (`-j`), every format of go-fast-pdf, -ooxml, -odf, -rtf, -email,
  -html and -xml, and zip, tar and gzip archives, each archive member a
  document of its own (`data.zip/reports/q3.pdf`), archives inside archives
  down to `-max-depth`. JSON Lines in the order of the inputs and members,
  or one file per document in a tree under `-dir`; Markdown and text;
  core's render flags and limits.
- **XML is read by go-fast-xml** (v0.1.0): `.xml`, `.dita`, `.ditamap`,
  `.docbook` and `.tei` files, `application/xml`, `text/xml` and other
  `+xml` types (not XHTML or SVG), and input that begins with an XML
  declaration, has a document type declaration naming a root other than
  `html`, or whose first element declares a namespace (not XHTML or SVG).
  Its twelve built-in profiles are chosen by the root element. A
  directory now stands for its XML files too. On main before, such files
  were read by go-fast-html as HTML, or left out of a directory; and an
  EPUB's manifest items of an XML type outside its reading order (a page
  map, media overlays) were read as HTML and are now read by go-fast-xml.
  `-charset` is tried for XML whose encoding go-fast-xml does not read.
  `-xml-profile FILE` (`Extractor.XMLProfiles`) adds the caller's
  profiles, tried before the built-in ones and chosen by the root element
  as they are; `-xml-attributes=false` (`Extractor.XMLAttributes`) leaves
  out the attribute notes of generic reading. Forcing one profile on
  every XML file, as `gofastxml -profile` does, is left out: in a batch
  of mixed files it would misread the others.
  Through the umbrella, the 4,587 XML files of the public corpus's dev
  set give the same JSON as `gofastxml`, with and without `-spans`; named
  without an extension, 4,584 are detected as XML by their bytes, and 3
  that have no declaration, document type or namespace are read as HTML.
- **Package `gofast`**: `Detect` (declared media type, extension, bytes),
  `Extractor.Extract` for any input, `Extractor.Child` to read embedded
  documents of any format, `Extractor.Walk` over an archive's members.
- **Bounds on archives**: one member decompressed (1 GiB), all that is
  decompressed from an archive (64 GiB), members held in memory at once
  by all workers (4 GiB), members of an archive read as one document
  (10,000). Overlapping zip members (zip bombs), sparse tar members and
  zip members larger than their compressed size allows are not read;
  member names are cleaned, and `-dir` writes nothing outside its
  directory, with names every system can create.
- **Decompression with go-fast-core's `inflate`**, about twice as fast
  as the standard library: zip members, and `.gz` and `.tar.gz` files of
  up to 1 GiB, which are read into memory and held while they are walked
  (counted under `-max-memory-bytes`); a larger one is read with
  `compress/gzip`. The same output as before; a `.tar.gz` cut short is
  reported as `inflate: the data ends early`, not `unexpected EOF`.
- **A zip cut short is read** by its members' own headers, with
  go-fast-core's `ziprecover` (go-fast-core v0.1.6): the members found are
  read, the one the file ends inside is reported as not read, and the
  archive is reported damaged, with how many members were found. Before,
  such an archive was not read at all. On a zip of 150 ODT files and 150
  messages cut before its directory, the 300 documents are byte-identical
  to the whole archive's.
- **JSON and YAML** (`.json`, `.jsonl`, `.ndjson`, `.geojson`, `.yaml`,
  `.yml`, and their media types) go to go-fast-html, as text; never by
  content.
- **`-charset`** (`Extractor.Charset`): the character set of text that
  declares none and whose set is not certain from its bytes. Given to
  go-fast-email for text in messages, and used for a file go-fast-html
  refuses with `ErrEncodingUnknown`; never before, so it does not override
  a `<meta>`.
- Pins: go-fast-core v0.1.6 (the comparisons below were made with
  v0.1.2), go-fast-pdf v0.3.0, go-fast-ooxml v0.4.0,
  go-fast-odf v0.2.2, go-fast-rtf v0.2.1, go-fast-email v0.2.1,
  go-fast-html v0.4.4, go-fast-xml v0.1.0. Against go-fast-odf v0.2.0, -rtf v0.2.0, -email
  v0.2.0 and -html v0.3.0, over the 22,421 ODF, RTF, email and HTML
  documents of the benchmark set and the 506 the command reads of the
  public corpus, with default flags and with `-cells -spans -images data`,
  36 documents differ, all by go-fast-html v0.4's encodings: 20 pages and
  a KOI8-R message that were read as windows-1252 are decoded (ISO-8859-6,
  EUC-JP, ISO-8859-2 and others); 15 pages declare their encoding past
  the first 1024 bytes, which is now used: 14 keep the same text and lose
  the warning that it was recognised from their bytes, and 1 that declares
  UTF-8 but is written in windows-1252 is read as UTF-8, as a browser
  reads it: an HTML comment has U+FFFD where it had `ï` and `ë`, with
  `text.unmapped_glyphs`. 3 pages refused for their encoding are read.
  go-fast-odf, -rtf and -email give the same output.
  go-fast-ooxml v0.4.0 (after v0.3.0) decompresses with go-fast-core's
  `inflate`, reads a cut file with its `ziprecover`, and fixes three
  readers that kept a view of its scanner: over 8,543 documents (its
  corpus, fixtures and encrypted files, and the 1,980 of its batch
  benchmark), 10 differ with default flags and 14 with `-cells -spans
  -images data`: 4 workbooks keep shared formulas they lost, 2 Word files
  their heading and list styles, and 8 damaged files made by fuzzers or
  for tests give other messages or other recovered blocks.
  Earlier, over the 6,644 documents of the public corpus and
  go-fast-ooxml's, the same files are read as with the earlier pins
  (go-fast-core v0.1.1, -pdf v0.2.1, -odf v0.1.3, -rtf v0.1.2, -email
  v0.1.3, -html v0.2.0); 12 documents differ, by the shared warning codes
  and the warnings now raised where control characters are removed.
  go-fast-pdf v0.3.0 (after v0.2.2) adds `input.decrypted` and
  `text.control_characters_removed`: over the 1,650 PDF files of the
  public corpus, the same files are read, 1,575 documents are the same,
  35 differ only by those warnings, 3 lose U+FFFD from their strings, and
  1 loses the language escapes of its document information.
  go-fast-ooxml v0.2.0 (after v0.1.1) raises the shared codes of core
  v0.1.2 in place of seven of its own and sets `Metadata.Encrypted`: over
  its 6,615 corpus and soak files, the same files are read, 6,513
  documents are the same, and 102 differ only by the code strings, the
  message on damaged document properties and `encrypted: true`.
  go-fast-ooxml v0.3.0 (after v0.2.0) is faster and uses less memory,
  rounds the fifteenth digit of a number as LibreOffice does, reads the
  fonts of a cell's runs, and corrects two warning messages: over the same
  6,615 files, the same files are read, 6,582 documents are the same, 31
  differ by 5,515 numbers in their fifteenth digit, and 2 by the message
  on Excel 4.0 macro sheets.
- Checks: files read from zip, tar and tar.gz archives give the same
  documents as the files read on their own (449 files of every format);
  2,699 corpus files read with no Validate error; tests for detection,
  archives, bounds, order, `-dir` and failures; `FuzzArchive`,
  `FuzzDetect`; CI on Linux, macOS and Windows, Go 1.25 and stable. An
  independent review's findings, in two rounds (among them a hang when a
  memory bound was smaller than nested archives, nested members not
  counted against memory, sparse tar members, a decode budget not
  settled before children) are fixed, with a test for each.
