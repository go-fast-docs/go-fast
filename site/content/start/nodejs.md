---
title: Node.js
weight: 4
description: Read documents from Node.js and TypeScript with the go-fast-docs package.
---

```sh
npm install go-fast-docs
```

The package works with `import` and with `require`, and has types for TypeScript.

## Read one file

`extract` gives a promise of the document as an object. [The document model](../../model/) describes its fields:

```js {run=true}
import { extract } from 'go-fast-docs';

const doc = await extract('report.docx');

console.log(doc.metadata.title);
for (const part of doc.parts) {
  for (const block of part.blocks) {
    if (block.kind === 'heading') console.log(block.level, block.text);
  }
}
```

```text {output=true filename="Output"}
Annual report 2025
1 Annual report 2025
1 Visitors
1 Plans for 2026
```

With `format`, it gives a string:

```js {run=true}
import { extract } from 'go-fast-docs';

console.log(await extract('notice.html', { format: 'markdown' }));
```

```markdown {output=true filename="Output"}
# Opening hours

We are open from **Tuesday to Saturday**, 10:00 to 18:00.

Reading room

| Day | Hours |
| --- | --- |
| Tuesday | 10:00 to 20:00 |

Draft: closed on 2 May.
```

If you have the bytes and not a file, use `extractBytes`. The kind of file is told from the content:

```js {run=true}
import { readFile } from 'node:fs/promises';
import { extractBytes } from 'go-fast-docs';

const doc = await extractBytes(await readFile('report.pdf'));
console.log(doc.source.format, doc.parts.length, 'pages');
```

```text {output=true filename="Output"}
pdf 2 pages
```

## Read many files

`extractMany` takes files, folders and archives. It gives a result for each document as soon as it is read, in order, and reads several files at once. A file that cannot be read is a result with an `error`, and the loop goes on:

```js {run=true}
import { writeFile } from 'node:fs/promises';
import { extractMany } from 'go-fast-docs';

await writeFile('broken.pdf', 'not a PDF file');

for await (const result of extractMany(['broken.pdf', 'message.eml', 'report.pdf'])) {
  if (result.ok) console.log(result.path, 'has', result.document.parts.length, 'part(s)');
  else if (result.error) console.log(result.path, 'was not read:', result.error.kind);
  else console.log(result.path, 'was skipped:', result.skipped);
}
```

```text {output=true filename="Output"}
broken.pdf was not read: malformed
message.eml has 1 part(s)
report.pdf has 2 part(s)
```

One call of `extractMany` for a thousand files is much faster than a thousand calls of `extract`, because each call starts the `gofast` program once.

## Errors

The promise of `extract` is rejected with an error that says why a file could not be read. Each is an `ExtractError`:

| Error | Why |
|---|---|
| `NotFoundError` | there is no such file |
| `UnsupportedError` | no library reads this kind of file, or a feature it needs |
| `MalformedError` | the file is too damaged to read |
| `PasswordRequiredError`, `WrongPasswordError` | the file is encrypted |
| `KeyRequiredError` | the file is encrypted for a certificate |
| `LimitExceededError` | the file passed a limit of size or time |

```js {run=true}
import { extract, ExtractError, NotFoundError } from 'go-fast-docs';

try {
  await extract('missing.pdf');
} catch (error) {
  if (error instanceof NotFoundError) console.log('no such file');
  else if (error instanceof ExtractError) console.log('not read:', error.kind);
  else throw error;
}
```

```text {output=true filename="Output"}
no such file
```

## Options

The options are those of the [command](../command/), in camel case:

```js {run=true}
import { extract } from 'go-fast-docs';

const doc = await extract('visitors.xlsx', { cells: true, rounded: true });
console.log(doc.parts[0].blocks[0].table.rows[1]);
```

```text {output=true filename="Output"}
[ '2025-01-01', '1,410', '7.73%' ]
```

| Option | What it does |
|---|---|
| `spans: true` | adds bold, italic and links to the JSON |
| `cells: true` | adds the formulas and stored values of spreadsheet cells |
| `rounded: true` | gives numbers as the spreadsheet shows them |
| `images: 'data'` | adds the bytes of the pictures |
| `imagesDir: 'pictures'` | saves the pictures to a folder, and links to them |
| `password: '...'` | opens an encrypted file; it is never put on a command line |
| `timeout: 60_000` | the longest that a file may take, in milliseconds |
| `signal` | an `AbortSignal` that stops the reading |
| `workers: 8` | files read at once, in `extractMany` |

The [package's page](https://github.com/go-fast-docs/go-fast/blob/main/npm/go-fast-docs/README.md) has the details.
