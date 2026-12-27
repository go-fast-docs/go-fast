---
title: Node.js functions
weight: 7
description: The functions, results and errors of the go-fast-docs package for Node.js.
---

```sh
npm install go-fast-docs
```

The package needs Node.js 22 or later, works with `import` and `require`, and has types for TypeScript. It holds the `gofast` program and runs it. [Getting started with Node.js](../../start/nodejs/) has examples.

## extract

```js
await extract(file, options)
```

Reads one document. The promise gives an object for `format: 'json'`, which is the default, and a string for `'markdown'`, `'html'` and `'text'`.

- `options` are the [options of the command](../options/) in camel case.
- `timeout` is in milliseconds, for the whole call.
- `signal` is an `AbortSignal`. When it is aborted, the promise is rejected with an `AbortError`.
- A folder or an archive holds several documents, and gives a `RangeError`: use `extractMany`.

## extractBytes

```js
await extractBytes(data, options)
```

Reads one document from a `Uint8Array`, a `Buffer` or an `ArrayBuffer`. The kind of file is told from the content. JSON, YAML, CSV and Markdown cannot be told from plain text, and are read as text: write them to a file with the right name.

## extractMany

```js
for await (const result of extractMany(paths, options)) { }
```

Reads files, folders and archives with one run of the program. It gives a result for each document, in order, as soon as it is read.

- `workers` is how many files are read at once. The default is one for each processor.
- `timeout` is in milliseconds, for each file. A file that takes longer is a result with a `LimitExceededError`. `0` is no limit.
- To stop early, leave the loop.

A result is one of these:

| Result | Meaning |
|---|---|
| `{ path, ok: true, document }` | The document, as `extract` gives it. |
| `{ path, ok: false, error }` | The file could not be read. |
| `{ path, ok: false, skipped }` | There is no document, and nothing failed. `skipped` is the reason. |

## version and binaryPath

`version()` gives the version of the program, such as `'v0.17.1'`. `binaryPath()` gives the path of the program.

## Errors

`ExtractError` is the base of all: `NotFoundError`, `MalformedError`, `UnsupportedError`, `PasswordRequiredError`, `WrongPasswordError`, `KeyRequiredError` and `LimitExceededError`. [Errors](../errors/) says what each means.

| Field | Meaning |
|---|---|
| `kind` | Why, as a string: `'malformed'` and so on. |
| `path` | The file. |
| `detail` | What the program said. |
| `stderr` | All that the program wrote to standard error. |

## Another program

The environment variable `GOFAST_BINARY` names another `gofast` program to run in place of the one in the package.
