// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

/** go-fast-core's document model, as JSON: see https://github.com/go-fast-docs/go-fast-core. */
export type Document = Record<string, any>;

export type Format = 'json' | 'markdown' | 'html' | 'text';

export interface Options {
  /** What to give: the JSON model (default), or Markdown, HTML or text as a string. */
  format?: Format;
  /** Opens an encrypted file; passed to the command in its environment, never on its command line. */
  password?: string;
  /** Milliseconds before the command is stopped (extract and extractBytes): the promise rejects with an ExtractError. Without it a file has the command's own limit of time (-timeout in `gofast -h`), and one that passes it gives a LimitExceededError. */
  timeout?: number;
  /** Stops the command when aborted: the promise rejects, or the generator throws, with an AbortError. */
  signal?: AbortSignal;
  /** Report bold, italic and the like, and links, as spans. Markdown and HTML have them unless this is false. */
  spans?: boolean;
  /** In Markdown and HTML, bold, italic, struck out, code, superscript and subscript (default true); false leaves them out and keeps the links. */
  emphasis?: boolean;
  /** What the cells of a spreadsheet hold besides what they show: formulas, types and stored values. */
  cells?: boolean;
  /** Numbers of a spreadsheet and of charts as the document shows them, rounded by their formats, and not with every digit they are stored with. */
  rounded?: boolean;
  /** Pictures: meta (a block for each, with its place, size and alternative text; the default), data (their bytes too), files (saved to `imagesDir`, which must be given and stands for it) or none (no block for a picture; its alternative text is kept as a note). */
  images?: 'none' | 'meta' | 'data' | 'files';
  /** A folder pictures are saved to: the Markdown and the HTML link to the files, and the JSON names them in `src`, as they are reached from the working directory. */
  imagesDir?: string;
  /** In Markdown, HTML and text, embedded documents (default true); "separate": each as a document of its own. */
  children?: boolean | 'separate';
  furniture?: boolean;
  stored?: boolean | string | string[];
  partMarkers?: boolean;
  /** In Markdown and text, a line before each block with its place, and in HTML data attributes, so that a chunk keeps its citation. */
  locMarkers?: boolean;
  /** In HTML, an `<article>` to put into another page, not a page of its own. */
  fragment?: boolean;
  excludeDisplay?: boolean | string | string[];
  /** Markdown, HTML and text without notes (comments, deleted text, speaker's notes), or without some kinds: ['comment', 'deletion']. */
  excludeNotes?: boolean | string | string[];
  charset?: string;
  /** Files of private keys, for files encrypted for a certificate. */
  keys?: string | string[];
  /** go-fast-xml profile files. */
  xmlProfiles?: string | string[];
  xmlAttributes?: boolean;
  maxInputBytes?: number;
  maxDecodedBytes?: number;
  maxTextBytes?: number;
  maxDepth?: number;
  maxMemberBytes?: number;
  maxArchiveBytes?: number;
  maxMemoryBytes?: number;
}

export interface ManyOptions extends Omit<Options, 'timeout'> {
  /** Files read at once (default: the number of processors). */
  workers?: number;
  /** The longest one file may take, in milliseconds, with the files embedded in it (a member of an archive is a file): one that takes longer is a result with a LimitExceededError, and the next is read. 0: no limit; default: the command's (-timeout in `gofast -h`). */
  timeout?: number;
}

/**
 * One result of extractMany: a document; the error of a file, or of a
 * member of an archive, that could not be read; or `skipped`, the reason
 * something gave no document without being a failure (a member of an
 * archive that no library reads, such as a picture; a tar hard link to a
 * member read under its own name; a directory with no file of a known
 * format).
 */
export type Result =
  | { path: string; ok: true; document: Document | string }
  | { path: string; ok: false; error: ExtractError }
  | { path: string; ok: false; skipped: string };

/**
 * Read one document: the JSON model, or Markdown, HTML or text as a string.
 * Rejects with an ExtractError (a subclass naming why) for a document
 * that cannot be read or a command that is killed, a RangeError for a path that gives several, an
 * AbortError when `signal` stops the command, and the system's error
 * (code ENOENT, EACCES) when the command cannot be started.
 */
export function extract(file: string, opts?: Options & { format?: 'json' }): Promise<Document>;
export function extract(file: string, opts: Options & { format: 'markdown' | 'html' | 'text' }): Promise<string>;
/** Read one document from its bytes; its format is told from them. */
export function extractBytes(data: Uint8Array | ArrayBuffer, opts?: Options & { format?: 'json' }): Promise<Document>;
export function extractBytes(data: Uint8Array | ArrayBuffer, opts: Options & { format: 'markdown' | 'html' | 'text' }): Promise<string>;
/**
 * Read many files, directories and archives with one command, in order,
 * as they are read. A file that cannot be read is a result with `error`.
 * The generator throws, from the loop, an AbortError when `signal` stops
 * the command, the system's error (code ENOENT, EACCES) when the command
 * cannot be started, and an ExtractError when the command itself fails or
 * is killed: the results before it are whole.
 */
export function extractMany(paths: Iterable<string>, opts?: ManyOptions): AsyncGenerator<Result, void, undefined>;
/** The version of the gofast command, as "v0.7.3". */
export function version(): string;
/** The path of the gofast command this package runs. */
export function binaryPath(): string;

export class ExtractError extends Error {
  /** Why: not_found, malformed, unsupported, password_required, wrong_password, key_required, limit_exceeded, skipped or failed. */
  kind: string;
  /** The path given, "-" for bytes, null when the command itself failed (for one killed while it wrote or read a document, that document's where it is known). */
  path: string | null;
  /** The command's message. */
  detail: string;
  stderr: string;
}
export class NotFoundError extends ExtractError {}
export class MalformedError extends ExtractError {}
export class UnsupportedError extends ExtractError {}
export class PasswordRequiredError extends ExtractError {}
export class WrongPasswordError extends ExtractError {}
export class KeyRequiredError extends ExtractError {}
export class LimitExceededError extends ExtractError {}
