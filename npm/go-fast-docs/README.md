# go-fast-docs

Read documents of many formats into one model of text and tables, each block traced to its source: PDF, XPS; Word, Excel, PowerPoint and Visio (2007 and later, and 97-2003); OpenDocument; RTF; email (`.eml`, `.mbox`, Outlook `.msg`), calendars and contacts; HTML, Markdown, plain text, EPUB, CSV, Jupyter notebooks, JSON and YAML; XML of any schema; and the files in zip, tar and gzip archives.

```
npm install go-fast-docs
```

```js
const gofast = require('go-fast-docs');   // or: import * as gofast from 'go-fast-docs'

const doc = await gofast.extract('report.pdf');                  // the model, as an object
const md = await gofast.extract('notes.docx', { format: 'markdown' });

for await (const r of gofast.extractMany(['inbox/', 'archive.zip'], { workers: 8 })) {
  if (r.ok) index(r.path, r.document);
  else console.log(r.path, r.error ?? r.skipped);
}
```

The package runs the `gofast` command, a single program with no dependencies, which npm installs with it from the package for your platform (`@go-fast-docs/linux-x64`, `linux-arm64`, `darwin-x64`, `darwin-arm64`, `win32-x64`, `win32-arm64`). Installing it also gives the command: `npx gofast -h`. Node 22 or later; macOS 13 or later.

**The model** is go-fast-core's, given as JSON: a document has parts (pages, sheets, slides, a body), parts have blocks (headings, paragraphs, list items, tables, images, notes), and every block is traced to its source (`loc`: a box on a page, a cell range, byte offsets, an anchor), so an answer built from it can be cited. Its fields are described in [go-fast-core](https://github.com/go-fast-docs/go-fast-core). `format: 'markdown'`, `'html'` (a page) and `'text'` give the document as a string.

**Errors** of reading are `ExtractError`s named by their kind (`error.kind`), each with a class: `NotFoundError`, `MalformedError`, `UnsupportedError`, `PasswordRequiredError`, `WrongPasswordError`, `KeyRequiredError`, `LimitExceededError`. `extractMany` does not throw for one file: its result has the `error`, and reading goes on. If the command itself fails or is killed, the results before that are whole, and the loop ends with an `ExtractError` that names the document its output is cut off in, if it is. A result with `skipped` (a reason) is not a failure: a member of an archive that no library reads (a picture, other binary data), a tar hard link to a member read under its own name, or a directory with no file of a known format. `extract` of such a directory rejects with an `ExtractError` of kind `skipped` with that reason.

**Options** are the command's flags in camel case: `spans: true` (styling and links within the text), `cells: true` (what the cells of a spreadsheet hold besides what they show: formulas, types and stored values), `rounded: true` (numbers as a spreadsheet shows them, rounded by their formats, and not with every digit stored), `images: 'none' | 'meta' | 'data' | 'files'`, `imagesDir: 'out/images'` (the folder for `'files'`, which it stands for: pictures saved to files, which Markdown, HTML and JSON link to from the working directory), `emphasis: false` (Markdown and HTML with links and no bold or italic; `spans: false` leaves out the links too), `locMarkers: true` (places in Markdown, HTML and text, for chunking), `fragment: true` (in HTML, an `<article>` in place of a page), the limits (`maxTextBytes`, ...), and others: see `gofast -h` and `index.d.ts`. `password` opens an encrypted file; it reaches the command through its environment, not its command line, where other users of the machine could read it.

**Time.** The command gives each file a limit of time, 30 s by default (`-timeout` in `gofast -h`), so that one file does not hold up the others: one that takes longer rejects with a `LimitExceededError`, or is a result with that error. `extractMany(paths, { timeout: 60_000 })` sets it, in milliseconds a file (`0`: no limit); in `extract` and `extractBytes` a `timeout` is over the whole call instead, and no other limit of time applies. Up to version 0.9.0 a call without one had no limit of time; it can now reject with `LimitExceededError`, and a `timeout` of its own, longer than the file needs, lets it through.

Three things are not failures of reading and come as Node gives them, from `extract` and `extractBytes` as a rejection and from `extractMany` as an error thrown in the loop: an `AbortError` when `signal` stops the command; the system's error (`code` `ENOENT` or `EACCES`) when the command cannot be started; and a `TypeError` for an option that does not exist. A `timeout` (`extract`, `extractBytes`) that passes gives an `ExtractError` (its `detail`: "gofast ended with SIGTERM"). None is thrown where it cannot be caught, and neither is an `ExtractError`.

A path is given to the command as it is; `'-'` alone is the command's name for its standard input, which this package leaves empty, so a file named `-` is given as `'./-'`.

The source, the command's documentation and the changelog are at [go-fast-docs/go-fast](https://github.com/go-fast-docs/go-fast). The package's version is the version of the command it runs.
