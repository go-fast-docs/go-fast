# go-fast-docs: go-fast for Python

Read documents of many formats into one model of text and tables, each block traced to its source: PDF, XPS; Word, Excel, PowerPoint and Visio (2007 and later, and 97-2003); OpenDocument; RTF; email (`.eml`, `.mbox`, Outlook `.msg`), calendars and contacts; HTML, Markdown, plain text, EPUB, CSV, Jupyter notebooks, JSON and YAML; XML of any schema; and the files in zip, tar and gzip archives.

```
pip install go-fast-docs
```

```python
import gofast

doc = gofast.extract("report.pdf")                 # the document, as a dict
md = gofast.extract("notes.docx", format="markdown")

for r in gofast.extract_many(["inbox/", "archive.zip"], workers=8):
    if r.ok:
        index(r.path, r.document)
    else:
        print(r.path, r.error or r.skipped)
```

The package is `go-fast-docs` on PyPI, as `go-fast` was too close to another project's name; its module is `gofast`. It carries the `gofast` command, a single program with no dependencies, for Linux, macOS and Windows on x86-64 and arm64; each call runs it. Installing the package also installs the command: `gofast -h`.

**The model** is go-fast-core's, given as JSON: a document has parts (pages, sheets, slides, a body), parts have blocks (headings, paragraphs, list items, tables, images, notes), and every block is traced to its source (`loc`: a box on a page, a cell range, byte offsets, an anchor), so an answer built from it can be cited. Its fields are described in [go-fast-core](https://github.com/go-fast-docs/go-fast-core). `format="markdown"`, `"html"` (a page) and `"text"` give the document as a string.

**Errors** of reading are exceptions named by their kind, all `gofast.ExtractError`: `NotFound` (also a `FileNotFoundError`), `Malformed`, `Unsupported`, `PasswordRequired`, `WrongPassword`, `KeyRequired`, `LimitExceeded`. `extract_many` does not raise for one file: its `Result` has the `error`, and reading goes on. If the command itself fails or is killed, the results before that are whole, and the loop ends with an `ExtractError` that names the document its output is cut off in, if it is. A `Result` with `skipped` (a reason) is not a failure: a member of an archive that no library reads (a picture, other binary data), a tar hard link to a member read under its own name, or a directory with no file of a known format. `extract` of such a directory raises an `ExtractError` of kind `skipped` with that reason.

**Options** are the command's flags by name: `spans=True` (styling and links within the text), `cells=True` (what the cells of a spreadsheet hold besides what they show: formulas, types and stored values), `rounded=True` (numbers as a spreadsheet shows them, rounded by their formats, and not with every digit stored), `images="none"`, `"meta"`, `"data"` or `"files"`, `images_dir="out/images"` (the folder for `"files"`, which it stands for: pictures saved to files, which Markdown, HTML and JSON link to from the working directory), `emphasis=False` (Markdown and HTML with links and no bold or italic; `spans=False` leaves out the links too), `loc_markers=True` (places in Markdown, HTML and text, for chunking), `fragment=True` (in HTML, an `<article>` in place of a page), the limits (`max_text_bytes=...`), and others: see `gofast -h`. `password=` opens an encrypted file; it reaches the command through its environment, not its command line, where other users of the machine could read it.

**Time.** The command gives each file a limit of time, 30 s by default (`-timeout` in `gofast -h`), so that one file does not hold up the others: one that takes longer raises `LimitExceeded`, or is a `Result` with that error. `extract_many(..., timeout=60)` sets it, in seconds a file (`0`: no limit); in `extract` and `extract_bytes` a `timeout` is over the whole call instead, and no other limit of time applies (`0`: none at all). Up to version 0.9.0 a call without one had no limit of time; it can now raise `LimitExceeded`, and a `timeout` of its own, longer than the file needs, lets it through.

Three things are not failures of reading and are raised as Python gives them: `subprocess.TimeoutExpired` when the `timeout` of `extract` or `extract_bytes` passes (the command is stopped); `FileNotFoundError` or `PermissionError` when the command cannot be started (`GOFAST_BINARY` names no program); and `TypeError` or `ValueError` for an option or a format that does not exist.

A path is given to the command as it is; `"-"` alone is the command's name for its standard input, which this package leaves empty, so a file named `-` is given as `"./-"`.

The source, the command's documentation and the changelog are at [go-fast-docs/go-fast](https://github.com/go-fast-docs/go-fast). The package's version is the version of the command it carries.
