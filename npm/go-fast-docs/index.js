// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

'use strict';
// go-fast-docs: read documents of many formats into one model of text
// and tables, each block traced to its source, by running the gofast command
// installed with this package (one platform package carries it).

const { spawn } = require('node:child_process');
const fs = require('node:fs');
const path = require('node:path');

const PLATFORMS = {
  'linux-x64': '@go-fast-docs/linux-x64',
  'linux-arm64': '@go-fast-docs/linux-arm64',
  'darwin-x64': '@go-fast-docs/darwin-x64',
  'darwin-arm64': '@go-fast-docs/darwin-arm64',
  'win32-x64': '@go-fast-docs/win32-x64',
  'win32-arm64': '@go-fast-docs/win32-arm64',
};

/**
 * The path of the gofast command this package runs: the one the
 * environment variable GOFAST_BINARY names, or the one of this
 * platform's package.
 */
function binaryPath() {
  if (process.env.GOFAST_BINARY) return process.env.GOFAST_BINARY;
  const key = `${process.platform}-${process.arch}`;
  const pkg = PLATFORMS[key];
  if (!pkg) {
    throw new Error(`go-fast-docs has no gofast command for ${key}; set GOFAST_BINARY to one`);
  }
  let dir;
  try {
    dir = path.dirname(require.resolve(`${pkg}/package.json`));
  } catch {
    throw new Error(`the package ${pkg}, which holds the gofast command for ${key}, is not installed ` +
      '(installed without optional dependencies?); reinstall go-fast-docs, or set GOFAST_BINARY');
  }
  const bin = path.join(dir, 'bin', process.platform === 'win32' ? 'gofast.exe' : 'gofast');
  if (!fs.existsSync(bin)) throw new Error(`no gofast command at ${bin}`);
  return bin;
}

/** A document that could not be read; `kind` says why. */
class ExtractError extends Error {
  constructor(message, { path: p = null, kind = 'failed', stderr = '' } = {}) {
    super(p ? `${p}: ${message}` : message);
    this.name = 'ExtractError';
    this.path = p;
    this.kind = kind;
    this.detail = message;
    this.stderr = stderr;
  }
}

const KINDS = {
  password_required: 'PasswordRequiredError',
  wrong_password: 'WrongPasswordError',
  key_required: 'KeyRequiredError',
  limit_exceeded: 'LimitExceededError',
  unsupported: 'UnsupportedError',
  malformed: 'MalformedError',
  not_found: 'NotFoundError',
};
const errorClasses = {};
for (const [kind, name] of Object.entries(KINDS)) {
  errorClasses[name] = { [name]: class extends ExtractError {
    constructor(message, opts = {}) {
      super(message, { ...opts, kind });
      this.name = name;
    }
  } }[name];
}

function errorOf(p, err, stderr = '') {
  const kind = err.kind || 'failed';
  const C = KINDS[kind] ? errorClasses[KINDS[kind]] : ExtractError;
  return new C(err.message || '', { path: p, kind, stderr });
}

// The options, by name: the command's flag and what the value is.
const OPTIONS = {
  spans: ['spans', 'bool'],
  cells: ['cells', 'bool'],
  rounded: ['rounded', 'bool'],
  emphasis: ['emphasis', 'bool'],
  images: ['images', 'str'],
  imagesDir: ['images-dir', 'str'],
  children: ['children', 'boolOrStr'],
  furniture: ['furniture', 'bool'],
  stored: ['stored', 'boolOrList'],
  partMarkers: ['part-markers', 'bool'],
  locMarkers: ['loc-markers', 'bool'],
  fragment: ['fragment', 'bool'],
  excludeDisplay: ['exclude-display', 'boolOrList'],
  excludeNotes: ['exclude-notes', 'boolOrList'],
  charset: ['charset', 'str'],
  keys: ['key', 'list'],
  xmlProfiles: ['xml-profile', 'list'],
  xmlAttributes: ['xml-attributes', 'bool'],
  maxInputBytes: ['max-input-bytes', 'int'],
  maxDecodedBytes: ['max-decoded-bytes', 'int'],
  maxTextBytes: ['max-text-bytes', 'int'],
  maxDepth: ['max-depth', 'int'],
  maxMemberBytes: ['max-member-bytes', 'int'],
  maxArchiveBytes: ['max-archive-bytes', 'int'],
  maxMemoryBytes: ['max-memory-bytes', 'int'],
};
const OWN = new Set(['format', 'password', 'timeout', 'workers', 'signal']);

// The environment variable the password is passed in: a command line can
// be read by every user of the machine, the environment only by its own.
const PASSWORD_ENV = 'GOFAST_NODE_PASSWORD';

// limit is the command's -timeout; undefined leaves its default.
function command(opts, workers, limit) {
  const format = opts.format || 'json';
  if (!['json', 'markdown', 'html', 'text'].includes(format)) {
    throw new TypeError(`format ${JSON.stringify(format)}: json, markdown, html or text`);
  }
  const args = ['-envelope', '-quiet', '-format', format, '-j', String(workers)];
  if (limit !== undefined) args.push(`-timeout=${limit}`);
  for (const [name, value] of Object.entries(opts)) {
    if (OWN.has(name)) continue;
    if (!(name in OPTIONS)) {
      throw new TypeError(`unknown option ${JSON.stringify(name)}; the options are: ${[...Object.keys(OPTIONS), ...OWN].sort().join(', ')}`);
    }
    if (value === undefined || value === null) continue;
    const [flag, kind] = OPTIONS[name];
    if (typeof value === 'boolean') {
      if (!kind.startsWith('bool')) throw new TypeError(`${name}: not a yes-or-no option`);
      args.push(`-${flag}=${value}`);
    } else if (kind === 'list') {
      for (const v of Array.isArray(value) ? value : [value]) args.push(`-${flag}`, String(v));
    } else if (kind === 'boolOrList') {
      args.push(`-${flag}=${(Array.isArray(value) ? value : [value]).join(',')}`);
    } else if (kind === 'int') {
      if (!Number.isInteger(value)) throw new TypeError(`${name}: an integer`);
      args.push(`-${flag}=${value}`);
    } else {
      args.push(`-${flag}=${value}`);
    }
  }
  let env;
  if (opts.password !== undefined && opts.password !== null) {
    env = { ...process.env, [PASSWORD_ENV]: String(opts.password) };
    args.push('-password-env', PASSWORD_ENV);
  }
  return { format, args, env };
}

// The result a line of the command (a Buffer) is. A line that is none,
// which no line is unless the command is at fault or the line is longer
// than a string can be, is a result with an ExtractError, of the path the
// line names, or else the one given.
function decode(line, format, stderr = '', given = null) {
  try {
    const rec = JSON.parse(line.toString('utf8'));
    if (rec.error) return { path: rec.path, ok: false, error: errorOf(rec.path, rec.error, stderr) };
    if ('skipped' in rec) return { path: rec.path, ok: false, skipped: rec.skipped };
    const key = format === 'json' ? 'document' : format;
    if (!(key in rec)) throw new Error(`no ${key} in it`);
    return { path: rec.path, ok: true, document: rec[key] };
  } catch (e) {
    const p = pathOf(line) ?? given;
    return { path: p ?? '', ok: false, error: new ExtractError(`gofast wrote a line that cannot be read: ${e.message}`, { path: p, stderr }) };
  }
}

// The path a line begins with, if it holds that much; else null.
function pathOf(line) {
  const m = /^\{"path":("(?:[^"\\]|\\.)*")/.exec(line.subarray(0, 1 << 20).toString('utf8'));
  try {
    return m ? JSON.parse(m[1]) : null;
  } catch {
    return null;
  }
}

// The lines of a stream of Buffers, as Buffers without their line end,
// and whether each has one: the last has none if the command was stopped
// while it wrote it.
async function* linesOf(stream) {
  let held = [];
  for await (const chunk of stream) {
    let from = 0;
    for (let at = chunk.indexOf(10); at >= 0; at = chunk.indexOf(10, from)) {
      held.push(chunk.subarray(from, at));
      yield { line: Buffer.concat(held), whole: true };
      held = [];
      from = at + 1;
    }
    if (from < chunk.length) held.push(chunk.subarray(from));
  }
  if (held.length > 0) yield { line: Buffer.concat(held), whole: false };
}

const ended = (code, signal) => (signal ? `gofast ended with ${signal}` : `gofast ended with status ${code}`);

// The one document in the output of the command, all of it read. It
// throws what the caller's promise is rejected with.
function onlyOne(out, stderr, code, signal, cmd, file, what) {
  // Ended by a signal, it was at work on the one file it was given.
  if (signal) throw new ExtractError(ended(code, signal), { path: file, stderr });
  if (code !== 0 && code !== 1) throw new ExtractError(stderr.trim() || ended(code, signal), { stderr });
  const lines = [];
  for (let from = 0; from < out.length;) {
    const at = out.indexOf(10, from);
    const end = at < 0 ? out.length : at;
    if (end > from) lines.push(out.subarray(from, end));
    from = end + 1;
  }
  if (lines.length === 0) throw new ExtractError(stderr.trim() || 'gofast wrote nothing', { path: file, stderr });
  if (lines.length > 1) {
    throw new RangeError(`${what} gives ${lines.length} documents (an archive, a directory, or children: 'separate'): use extractMany`);
  }
  const r = decode(lines[0], cmd.format, stderr, file);
  if (r.error) throw r.error;
  if ('skipped' in r) throw new ExtractError(r.skipped, { path: r.path, kind: 'skipped', stderr });
  return r.document;
}

function runOne(cmd, input, opts, file, what) {
  return new Promise((resolve, reject) => {
    const child = spawn(binaryPath(), cmd.args, {
      env: cmd.env, stdio: [input ? 'pipe' : 'ignore', 'pipe', 'pipe'],
      timeout: opts.timeout, signal: opts.signal, windowsHide: true,
    });
    const out = [];
    const err = [];
    child.stdout.on('data', (b) => out.push(b));
    child.stderr.on('data', (b) => err.push(b));
    child.on('error', reject);
    if (input) {
      // The command may end before it has read all of the input: one
      // over its bound, an option it refuses, a run stopped by the
      // signal. The pipe then breaks (EPIPE) while the rest is written.
      // That is not the caller's error: the command's exit status and
      // message, or the abort, say what happened. Without this listener
      // the pipe's error would be thrown where no caller could catch it.
      child.stdin.on('error', (e) => {
        if (e.code !== 'EPIPE' && e.code !== 'ECONNRESET' && e.code !== 'EOF') reject(e);
      });
      child.stdin.end(input);
    }
    child.on('close', (code, signal) => {
      // What is thrown here no caller could catch: it rejects the promise.
      try {
        resolve(onlyOne(Buffer.concat(out), Buffer.concat(err).toString('utf8'), code, signal, cmd, file, what));
      } catch (e) {
        reject(e);
      }
    });
  });
}

// A call with a timeout of its own has no other limit of time.
const callLimit = (opts) => (opts.timeout === undefined || opts.timeout === null ? undefined : '0');

/**
 * Read one document. Resolves to the document: an object for format
 * "json" (go-fast-core's model), a string for "markdown", "html" and "text".
 * Rejects with an ExtractError (a subclass naming why) if it cannot be
 * read, or if the command is killed before it has written it, and a
 * RangeError for a path that gives several documents (a
 * directory, an archive): read those with extractMany. What is not a
 * failure of reading comes as Node gives it: an AbortError when
 * opts.signal stops the command, and the system's error (code ENOENT,
 * EACCES) when the command cannot be started. The command gives a file
 * a limit of time (-timeout in gofast -h), and one that passes it is a
 * LimitExceededError; with opts.timeout (milliseconds) that is the only
 * limit, over the whole call. The path "-" is
 * not a file's name here, as it is not for the command (its standard
 * input, empty in this package): give a file of that name as "./-".
 */
async function extract(file, opts = {}) {
  const cmd = command(opts, 1, callLimit(opts));
  cmd.args.push('--', String(file));
  return runOne(cmd, null, opts, String(file), JSON.stringify(String(file)));
}

/**
 * Read one document from its bytes; its format is told from them.
 * Rejects as extract does; so for data the command refuses before it has
 * read all of it (larger than maxInputBytes: a LimitExceededError).
 */
async function extractBytes(data, opts = {}) {
  const cmd = command(opts, 1, callLimit(opts));
  cmd.args.push('-');
  return runOne(cmd, Buffer.from(data), opts, '-', 'the data');
}

/**
 * Whether the command, with status 1, came to the end of its inputs: its
 * last line then counts them. A status of 1 alone does not say so: that is
 * also how Windows ends a process (taskkill), and how the command ends
 * when it is interrupted.
 */
function complete(stderr) {
  const [before, last] = ['', ...stderr.split('\n')].slice(-3);
  return /^gofast: \d+ documents?, \d+ not read/.test(last) && before !== 'gofast: interrupted';
}

/**
 * Read many files, directories and archives with one gofast command.
 * Yields a result for each document as it is read, in the order of the
 * paths given: { path, ok, document } or { path, ok: false, error } or
 * { path, ok: false, skipped } (a reason: what gave no document and is
 * not a failure, such as a picture in an archive). opts.timeout is the
 * longest one file may take, in milliseconds, with the files embedded in
 * it (a member of an archive is a file): one that takes longer is a
 * result with a LimitExceededError, and the next is read; 0 is no limit,
 * and the default is the command's. Leaving the loop early
 * stops the command. The generator throws, from the loop, an AbortError
 * when opts.signal stops the command, the system's error when the
 * command cannot be started, and an ExtractError when the command itself
 * fails or is killed: the results before it are whole, and its path is
 * that of the document the output is cut off in, if it is.
 */
async function* extractMany(paths, opts = {}) {
  const names = [...paths].map(String);
  if (names.length === 0) return;
  const limit = opts.timeout === undefined || opts.timeout === null ? undefined : `${Number(opts.timeout).toFixed(6)}ms`;
  const cmd = command(opts, opts.workers || require('node:os').availableParallelism(), limit);
  cmd.args.splice(cmd.args.indexOf('-quiet'), 1); // its last line says that it came to the end
  const child = spawn(binaryPath(), [...cmd.args, '--', ...names], {
    env: cmd.env, stdio: ['ignore', 'pipe', 'pipe'], signal: opts.signal, windowsHide: true,
  });
  // The command's messages are read as they come, so that it never waits
  // on them; the last of them are kept for an error.
  let tail = '';
  child.stderr.on('data', (b) => { tail = (tail + b.toString('utf8')).slice(-65536); });
  const closed = new Promise((resolve, reject) => {
    child.on('error', reject);
    child.on('close', (code, signal) => resolve({ code, signal }));
  });
  // The command's error (it cannot be started, the signal stopped it)
  // comes before anything awaits this promise: it is marked as handled
  // here, and thrown to the caller after the loop, by the await below.
  closed.catch(() => {});
  let finished = false;
  try {
    let cut = null; // the line the command was writing when it ended
    for await (const { line, whole } of linesOf(child.stdout)) {
      if (!whole) cut = line;
      else if (line.length > 0) yield decode(line, cmd.format);
    }
    const { code, signal } = await closed;
    finished = true;
    if (cut || (code !== 0 && !(code === 1 && complete(tail)))) {
      // What it wrote on standard error may be about the files before.
      let message = ended(code, signal);
      if (cut) message += '; its output is cut off within this document';
      else if (code === 1) message += ' before it had read every file';
      else if (!signal) message = tail.trim() || message;
      throw new ExtractError(message, { path: cut ? pathOf(cut) : null, stderr: tail });
    }
  } finally {
    if (!finished && child.exitCode === null) {
      child.kill();
      await closed.catch(() => {});
    }
  }
}

/** The version of the gofast command this package runs, as "v0.7.3". */
function version() {
  const out = require('node:child_process').execFileSync(binaryPath(), ['-version'], { encoding: 'utf8' });
  return out.trim().replace(/^gofast /, '');
}

const {
  NotFoundError,
  MalformedError,
  UnsupportedError,
  PasswordRequiredError,
  WrongPasswordError,
  KeyRequiredError,
  LimitExceededError,
} = errorClasses;

module.exports = {
  extract,
  extractBytes,
  extractMany,
  version,
  binaryPath,
  ExtractError,
  // Named one by one, so that ES modules see them (import { NotFoundError }).
  NotFoundError,
  MalformedError,
  UnsupportedError,
  PasswordRequiredError,
  WrongPasswordError,
  KeyRequiredError,
  LimitExceededError,
  // For the tests: the command line and environment for given options.
  _command: command, _PASSWORD_ENV: PASSWORD_ENV,
};
