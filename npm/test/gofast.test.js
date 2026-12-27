// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

'use strict';
// Tests of the package against a real gofast command: the one installed
// with it, or the one GOFAST_BINARY names. Run with `node --test` from a
// project where go-fast-docs is installed.

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { execFileSync } = require('node:child_process');

const gofast = require('go-fast-docs');

// The command's test workbook, encrypted with the password "s3cret".
const ENCRYPTED = path.join(__dirname, '..', '..', 'cmd', 'gofast', 'testdata', 'encrypted.xlsx');

function tmp() {
  return fs.mkdtempSync(path.join(os.tmpdir(), 'gofast-'));
}

test('extract gives the model', async () => {
  const p = path.join(tmp(), 'a.md');
  fs.writeFileSync(p, '# Title\n\nSome **bold** text.\n');
  const doc = await gofast.extract(p);
  assert.equal(doc.source.format, 'md');
  const blocks = doc.parts[0].blocks;
  assert.deepEqual(blocks.map((b) => b.kind), ['heading', 'paragraph']);
  assert.equal(blocks[1].text, 'Some bold text.');
  assert.ok(!('spans' in blocks[1]));
  assert.ok('spans' in (await gofast.extract(p, { spans: true })).parts[0].blocks[1]);
});

test('extract gives Markdown and text', async () => {
  const p = path.join(tmp(), 'a.html');
  fs.writeFileSync(p, '<h1>Title</h1><p>Para.</p>');
  assert.equal(await gofast.extract(p, { format: 'markdown' }), '# Title\n\nPara.\n');
  assert.match(await gofast.extract(p, { format: 'html' }), /^<!DOCTYPE html>[^]*Title<\/h1>/);
  assert.match(await gofast.extract(p, { format: 'html', fragment: true }), /^<article/);
  assert.match(await gofast.extract(p, { format: 'text' }), /Para\./);
});

test('excludeNotes leaves out notes', async () => {
  const p = path.join(tmp(), 'a.html');
  fs.writeFileSync(p, '<p title="Tip.">Text.</p>'); // a title is a note of the kind attribute
  assert.match(await gofast.extract(p, { format: 'markdown' }), /Tip\./);
  assert.match(await gofast.extract(p, { format: 'markdown', excludeNotes: ['comment', 'deletion'] }), /Tip\./);
  assert.equal(await gofast.extract(p, { format: 'markdown', excludeNotes: ['attribute'] }), 'Text.\n');
  assert.equal(await gofast.extract(p, { format: 'markdown', excludeNotes: true }), 'Text.\n');
});

test('formatting and pictures in Markdown', async () => {
  const dir = tmp();
  const p = path.join(dir, 'a.html');
  const gif = 'R0lGODlhAQABAAAAACH5BAEAAAAALAAAAAABAAEAAAIBRAA7';
  fs.writeFileSync(p, `<p>Some <b>bold</b> <a href="https://example.org">link</a>.</p><img alt="a dot" src="data:image/gif;base64,${gif}">`);
  assert.equal(await gofast.extract(p, { format: 'markdown' }), 'Some **bold** [link](<https://example.org>).\n\n<!-- image -->\na dot\n');
  assert.match(await gofast.extract(p, { format: 'markdown', emphasis: false }), /^Some bold \[link\]/);
  assert.match(await gofast.extract(p, { format: 'markdown', spans: false }), /^Some bold link\./);
  const imagesDir = path.join(dir, 'pictures');
  const md = await gofast.extract(p, { format: 'markdown', imagesDir });
  const [saved, ...others] = fs.readdirSync(imagesDir);
  assert.deepEqual(others, []);
  assert.match(saved, /^[0-9a-f]{32}\.gif$/);
  assert.ok(md.includes('![a dot](') && md.includes(`/${saved})`));
  const { image } = (await gofast.extract(p, { imagesDir })).parts[0].blocks[1];
  assert.ok(image.src.endsWith(`/${saved}`) && !('data' in image));
});

test('extractBytes', async () => {
  const doc = await gofast.extractBytes(Buffer.from('<p>From bytes.</p>'));
  assert.equal(doc.source.name, '-');
  assert.equal(doc.parts[0].blocks[0].text, 'From bytes.');
});

test('errors', async () => {
  const d = tmp();
  await assert.rejects(gofast.extract(path.join(d, 'missing.pdf')), gofast.NotFoundError);
  const bad = path.join(d, 'bad.pdf');
  fs.writeFileSync(bad, '%PDF-1.4 garbage');
  await assert.rejects(gofast.extract(bad), (e) => {
    assert.ok(e instanceof gofast.MalformedError && e instanceof gofast.ExtractError);
    assert.equal(e.kind, 'malformed');
    assert.equal(e.path, bad);
    assert.ok(e.detail);
    return true;
  });
  await assert.rejects(gofast.extract(bad, { noSuchOption: true }), TypeError);
  await assert.rejects(gofast.extract(bad, { format: 'xml' }), TypeError);
});

test('password', async () => {
  await assert.rejects(gofast.extract(ENCRYPTED), gofast.PasswordRequiredError);
  await assert.rejects(gofast.extract(ENCRYPTED, { password: 'wrong' }), gofast.WrongPasswordError);
  const doc = await gofast.extract(ENCRYPTED, { password: 's3cret' });
  assert.equal(doc.source.format, 'xlsx');
});

test('password for bytes', async () => {
  // An encrypted file given as bytes is told by them, and opened.
  const data = fs.readFileSync(ENCRYPTED);
  await assert.rejects(gofast.extractBytes(data), gofast.PasswordRequiredError);
  assert.equal((await gofast.extractBytes(data, { password: 's3cret' })).source.format, 'xlsx');
});

test('the password is not on the command line', () => {
  const { args, env } = gofast._command({ password: 's3cret' }, 1);
  assert.ok(!args.includes('s3cret'));
  assert.equal(env[gofast._PASSWORD_ENV], 's3cret');
});

test('extractMany', async () => {
  const d = tmp();
  fs.mkdirSync(path.join(d, 'd'));
  fs.writeFileSync(path.join(d, 'd', 'one.txt'), 'One.\n');
  fs.writeFileSync(path.join(d, 'd', 'two.txt'), 'Two.\n');
  const bad = path.join(d, 'bad.pdf');
  fs.writeFileSync(bad, '%PDF-1.4 garbage');
  // A zip with one stored member, in.txt: "In the zip.\n".
  const zip = path.join(d, 'a.zip');
  fs.writeFileSync(zip, storedZip('in.txt', Buffer.from('In the zip.\n')));
  const results = [];
  for await (const r of gofast.extractMany([path.join(d, 'd'), bad, path.join(d, 'missing.txt'), zip], { workers: 2 })) {
    results.push(r);
  }
  assert.deepEqual(results.map((r) => r.path), [
    path.join(d, 'd', 'one.txt'), path.join(d, 'd', 'two.txt'), bad, path.join(d, 'missing.txt'), `${zip}/in.txt`,
  ]);
  assert.deepEqual(results.map((r) => r.ok), [true, true, false, false, true]);
  assert.ok(results[2].error instanceof gofast.MalformedError);
  assert.ok(results[3].error instanceof gofast.NotFoundError);
  assert.equal(results[4].document.parts[0].blocks[0].text, 'In the zip.');
  const md = [];
  for await (const r of gofast.extractMany([path.join(d, 'd')], { format: 'markdown' })) md.push(r.document);
  assert.deepEqual(md, ['One.\n', 'Two.\n']);
  for await (const r of gofast.extractMany([])) assert.fail(`nothing expected, got ${r.path}`);
});

test('a member no library reads is skipped', async () => {
  // A picture in an archive: no document, and no failure.
  const zip = path.join(tmp(), 'site.zip');
  const png = Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0, 0, 0, 0x0d, 0x49, 0x48, 0x44, 0x52, 0, 0, 0, 1]);
  fs.writeFileSync(zip, storedZipOf([['index.html', Buffer.from('<p>Home</p>')], ['logo.png', png]]));
  const results = [];
  for await (const r of gofast.extractMany([zip])) results.push(r);
  assert.deepEqual(results.map((r) => r.path), [`${zip}/index.html`, `${zip}/logo.png`]);
  assert.ok(results[0].ok && !('skipped' in results[0]));
  assert.equal(results[1].ok, false);
  assert.equal(results[1].skipped, 'binary data, which no library reads');
  assert.ok(!('error' in results[1]) && !('document' in results[1]));
});

test('a directory with nothing to read is skipped', async () => {
  const d = path.join(tmp(), 'empty');
  fs.mkdirSync(d);
  const results = [];
  for await (const r of gofast.extractMany([d])) results.push(r);
  assert.deepEqual(results, [{ path: d, ok: false, skipped: `no file of a known format in ${d}` }]);
  await assert.rejects(gofast.extract(d), (e) => {
    assert.ok(e instanceof gofast.ExtractError);
    assert.equal(e.kind, 'skipped');
    assert.equal(e.detail, `no file of a known format in ${d}`);
    return true;
  });
});

// The cases below ended the caller's process with an error no try/catch
// could see: now each is a rejection, or an error thrown in the loop.

test('extractBytes rejects when the command refuses large input early', async () => {
  // More than a pipe holds (64 KiB), and over the bound: the command
  // stops reading, and the rest of the write fails with EPIPE.
  const big = Buffer.alloc(8 << 20, 'a');
  await assert.rejects(gofast.extractBytes(big, { maxInputBytes: 1000 }), (e) => {
    assert.ok(e instanceof gofast.LimitExceededError, `${e.name}: ${e.message}`);
    assert.equal(e.kind, 'limit_exceeded');
    return true;
  });
  // An option's value the command refuses, before it reads anything.
  await assert.rejects(gofast.extractBytes(big, { images: 'bogus' }), (e) => {
    assert.ok(e instanceof gofast.ExtractError, `${e.name}: ${e.message}`);
    assert.match(e.message, /-images/);
    return true;
  });
});

test('extractBytes rejects when the signal aborts', async () => {
  const big = Buffer.alloc(32 << 20, 'a');
  // Aborted while the command runs: it has only begun to read the input.
  const running = new AbortController();
  const p = gofast.extractBytes(big, { signal: running.signal });
  running.abort();
  await assert.rejects(p, { name: 'AbortError' });
  // Aborted before the call.
  await assert.rejects(gofast.extractBytes(big, { signal: AbortSignal.abort() }), { name: 'AbortError' });
  await assert.rejects(gofast.extract(ENCRYPTED, { signal: AbortSignal.abort() }), { name: 'AbortError' });
});

// A command that writes its arguments beside it and answers as gofast does
// for a file that takes longer than -timeout: whether a limit has passed in
// the real one is a matter of the clock.
const LATE = `#!/bin/sh
printf '%s\\n' "$@" > "$0.args"
printf '%s\\n' '{"path":"a.txt","error":{"kind":"limit_exceeded","message":"not read within 1ns, the longest one file may take (-timeout)"}}'
echo 'gofast: 0 documents, 1 not read, in 0.0s' >&2
exit 1
`;

test('a file past its time limit', { skip: process.platform === 'win32' && 'needs a shell' }, async () => {
  const late = path.join(tmp(), 'late');
  fs.writeFileSync(late, LATE, { mode: 0o755 });
  const saved = process.env.GOFAST_BINARY;
  process.env.GOFAST_BINARY = late;
  try {
    const results = [];
    for await (const r of gofast.extractMany(['a.txt'], { timeout: 1e-6 })) results.push(r);
    assert.equal(results.length, 1);
    assert.ok(results[0].error instanceof gofast.LimitExceededError);
    assert.match(results[0].error.message, /-timeout/);
    assert.ok(fs.readFileSync(`${late}.args`, 'utf8').split('\n').includes('-timeout=0.000001ms'));
  } finally {
    if (saved === undefined) delete process.env.GOFAST_BINARY;
    else process.env.GOFAST_BINARY = saved;
  }
});

// A command that answers with a whole line, a line that is not JSON,
// another whole one, and the start of a line it is killed within.
const KILLED = `#!/bin/sh
echo 'x.txt: an earlier failure' >&2
printf '%s\\n' '{"path":"a.txt","document":{"parts":[]}}'
printf '%s\\n' '{"path":"b \\"b\\".txt","document":{"parts":[}}'
printf '%s\\n' 'no line of gofast'
printf '%s\\n' '{"path":"c.txt","document":{"parts":[]}}'
printf '%s' '{"path":"d.txt","document":{"par'
kill -9 $$
`;

test('output that cannot be read', { skip: process.platform === 'win32' && 'needs a shell' }, async () => {
  const fake = path.join(tmp(), 'fake');
  const saved = process.env.GOFAST_BINARY;
  process.env.GOFAST_BINARY = fake;
  const isPlain = (p, message) => (e) => {
    assert.equal(e.constructor, gofast.ExtractError);
    assert.equal(e.path, p);
    assert.match(e.message, message);
    return true;
  };
  try {
    fs.writeFileSync(fake, KILLED, { mode: 0o755 });
    const got = [];
    await assert.rejects(async () => {
      for await (const r of gofast.extractMany(['a.txt', 'b "b".txt', 'c.txt', 'd.txt'])) got.push(r);
    }, isPlain('d.txt', /SIGKILL/));
    assert.deepEqual(got.map((r) => [r.path, r.ok]), [['a.txt', true], ['b "b".txt', false], ['', false], ['c.txt', true]]);
    assert.ok(got.every((r) => r.ok || r.error.constructor === gofast.ExtractError));
    await assert.rejects(gofast.extract('d.txt'), isPlain('d.txt', /SIGKILL/));
    for (const line of ['{"path":"d.txt","document":{"par', '', '[1]', 'null', '{"path":"d.txt"}']) {
      fs.writeFileSync(fake, `#!/bin/sh\ncat >/dev/null\nprintf '%s\\n' '${line}'\n`, { mode: 0o755 });
      await assert.rejects(gofast.extract('d.txt'), gofast.ExtractError);
      await assert.rejects(gofast.extractBytes(Buffer.from('x')), gofast.ExtractError);
    }
  } finally {
    if (saved === undefined) delete process.env.GOFAST_BINARY;
    else process.env.GOFAST_BINARY = saved;
  }
});

// As Windows ends a process, and as an interrupt ends the command: between
// two lines, with the status of a run that failed to read a file. What it
// says at its end tells them apart.
test('the command ended with status 1', { skip: process.platform === 'win32' && 'needs a shell' }, async () => {
  const fake = path.join(tmp(), 'fake');
  const saved = process.env.GOFAST_BINARY;
  process.env.GOFAST_BINARY = fake;
  const last = 'gofast: 1 document, 1 not read, 2 skipped, in 0.1s';
  try {
    for (const [said, whole] of [['b.txt: damaged', false], [`gofast: interrupted\n${last}`, false], [`b.txt: damaged\n${last}`, true],
      [`gofast: interrupted\nx: no such file\n${last}`, true]]) {
      fs.writeFileSync(fake, `#!/bin/sh
printf '%s\\n' '{"path":"a.txt","document":{}}' '{"path":"b.txt","error":{"kind":"malformed","message":"damaged"}}'
echo '${said}' >&2
exit 1
`, { mode: 0o755 });
      const got = [];
      const read = async () => {
        for await (const r of gofast.extractMany(['a.txt', 'b.txt', 'c.txt'])) got.push(r.ok);
      };
      if (whole) await read();
      else await assert.rejects(read, (e) => e.constructor === gofast.ExtractError && e.path === null && /before it had read every file/.test(e.message));
      assert.deepEqual(got, [true, false]);
    }
  } finally {
    if (saved === undefined) delete process.env.GOFAST_BINARY;
    else process.env.GOFAST_BINARY = saved;
  }
});

// The real command counts what it read in its last line, which is looked
// for; a path may hold what it says when it is interrupted.
test('a batch to its end', async () => {
  const d = tmp();
  fs.writeFileSync(path.join(d, 'a.txt'), 'A.\n');
  const got = [];
  for await (const r of gofast.extractMany([path.join(d, 'gofast: interrupted\nx'), path.join(d, 'a.txt')])) got.push(r.ok);
  assert.deepEqual(got, [false, true]);
});

// JSON holds no time with an offset of 24 hours, which this message has.
const NO_JSON = 'From: a@example.com\nDate: Thu, 1 Feb 2024 10:00:00 +2400\nSubject: x\n\n' + 'A line of the message.\n'.repeat(20000);

test('a document that cannot be written', async () => {
  const d = tmp();
  fs.writeFileSync(path.join(d, 'a.txt'), 'A.\n');
  fs.writeFileSync(path.join(d, 'b.eml'), NO_JSON);
  fs.writeFileSync(path.join(d, 'c.txt'), 'C.\n');
  const results = [];
  for await (const r of gofast.extractMany([d])) results.push(r);
  assert.deepEqual(results.map((r) => r.ok), [true, false, true]);
  assert.equal(results[1].path, path.join(d, 'b.eml'));
  assert.match(results[1].error.message, /cannot be written as JSON/);
  await assert.rejects(gofast.extract(path.join(d, 'b.eml')), gofast.ExtractError);
  await assert.rejects(gofast.extractBytes(Buffer.from(NO_JSON)), gofast.ExtractError);
  assert.match(await gofast.extract(path.join(d, 'b.eml'), { format: 'text' }), /A line of the message/);
});

test('the time limit of a file', async () => {
  const d = tmp();
  fs.writeFileSync(path.join(d, 'a.txt'), 'A.\n');
  fs.writeFileSync(path.join(d, 'b.txt'), 'B.\n');
  const read = async (timeout) => {
    const results = [];
    for await (const r of gofast.extractMany([d], { timeout })) results.push(r);
    return results;
  };
  for (const timeout of [undefined, null, 0, 60_000, 50_000.5]) {
    assert.deepEqual((await read(timeout)).map((r) => r.ok), [true, true]);
  }
  assert.equal((await gofast.extract(path.join(d, 'a.txt'), { format: 'text', timeout: 60_000 })).trim(), 'A.');
  // A call with a timeout of its own has no other limit of time.
  const limits = (limit) => gofast._command({}, 1, limit).args.filter((a) => a.startsWith('-timeout'));
  assert.deepEqual(limits(undefined), []);
  assert.deepEqual(limits('0'), ['-timeout=0']);
});

test('extractMany throws in the loop when the signal aborts', async () => {
  const d = tmp();
  for (let i = 0; i < 200; i++) fs.writeFileSync(path.join(d, `${String(i).padStart(3, '0')}.txt`), `File ${i}.\n`);
  // Aborted while the command runs: it has just been started.
  const running = new AbortController();
  const it = gofast.extractMany([d], { workers: 1, signal: running.signal });
  const first = it.next();
  running.abort();
  await assert.rejects(first, { name: 'AbortError' });
  // Aborted before the call.
  await assert.rejects((async () => {
    for await (const r of gofast.extractMany([d], { signal: AbortSignal.abort() })) assert.ok(r.path);
  })(), { name: 'AbortError' });
});

test('a command that cannot be started', async () => {
  const saved = process.env.GOFAST_BINARY;
  process.env.GOFAST_BINARY = path.join(tmp(), 'no-such-gofast');
  try {
    const d = tmp();
    fs.writeFileSync(path.join(d, 'a.txt'), 'A.\n');
    await assert.rejects(gofast.extract(path.join(d, 'a.txt')), { code: 'ENOENT' });
    await assert.rejects(gofast.extractBytes(Buffer.alloc(1 << 20, 'a')), { code: 'ENOENT' });
    await assert.rejects((async () => {
      for await (const r of gofast.extractMany([d])) assert.fail(`nothing expected, got ${r.path}`);
    })(), { code: 'ENOENT' });
  } finally {
    if (saved === undefined) delete process.env.GOFAST_BINARY;
    else process.env.GOFAST_BINARY = saved;
  }
});

test('extractMany stops early', async () => {
  const d = tmp();
  for (let i = 0; i < 50; i++) fs.writeFileSync(path.join(d, `${String(i).padStart(2, '0')}.txt`), `File ${i}.\n`);
  for await (const r of gofast.extractMany([d], { workers: 1 })) {
    assert.ok(r.ok && r.path.endsWith('00.txt'));
    break; // stops the command
  }
});

test('several documents are refused by extract', async () => {
  const d = tmp();
  fs.writeFileSync(path.join(d, 'a.txt'), 'A.\n');
  fs.writeFileSync(path.join(d, 'b.txt'), 'B.\n');
  await assert.rejects(gofast.extract(d), /extractMany/);
});

test('ES modules see every name', async () => {
  const m = await import('go-fast-docs');
  for (const name of ['extract', 'extractBytes', 'extractMany', 'version', 'binaryPath', 'ExtractError',
    'NotFoundError', 'MalformedError', 'UnsupportedError', 'PasswordRequiredError', 'WrongPasswordError',
    'KeyRequiredError', 'LimitExceededError']) {
    assert.equal(typeof m[name], 'function', name);
  }
});

test('version and the command', () => {
  const v = gofast.version();
  assert.ok(v.startsWith('v') || v.startsWith('(devel)'), v);
  const bin = path.join(path.dirname(require.resolve('go-fast-docs/package.json')), 'bin', 'gofast.js');
  assert.equal(execFileSync(process.execPath, [bin, '-version'], { encoding: 'utf8' }).trim(), `gofast ${v}`);
});

// A zip archive of one member, stored (not compressed).
function storedZip(name, data) {
  return storedZipOf([[name, data]]);
}

// A zip archive of the members given as [name, data], stored.
function storedZipOf(members) {
  const locals = [];
  const centrals = [];
  let offset = 0;
  for (const [name, data] of members) {
    const crc = crc32(data);
    const n = Buffer.from(name);
    const local = Buffer.alloc(30);
    local.writeUInt32LE(0x04034b50, 0); local.writeUInt16LE(10, 4);
    local.writeUInt32LE(crc, 14); local.writeUInt32LE(data.length, 18); local.writeUInt32LE(data.length, 22);
    local.writeUInt16LE(n.length, 26);
    const central = Buffer.alloc(46);
    central.writeUInt32LE(0x02014b50, 0); central.writeUInt16LE(20, 4); central.writeUInt16LE(10, 6);
    central.writeUInt32LE(crc, 16); central.writeUInt32LE(data.length, 20); central.writeUInt32LE(data.length, 24);
    central.writeUInt16LE(n.length, 28); central.writeUInt32LE(offset, 42);
    locals.push(local, n, data);
    centrals.push(central, n);
    offset += 30 + n.length + data.length;
  }
  const directory = Buffer.concat(centrals);
  const end = Buffer.alloc(22);
  end.writeUInt32LE(0x06054b50, 0); end.writeUInt16LE(members.length, 8); end.writeUInt16LE(members.length, 10);
  end.writeUInt32LE(directory.length, 12); end.writeUInt32LE(offset, 16);
  return Buffer.concat([...locals, directory, end]);
}

function crc32(buf) {
  let c = 0xffffffff;
  for (const b of buf) {
    c ^= b;
    for (let k = 0; k < 8; k++) c = (c >>> 1) ^ (0xedb88320 & -(c & 1));
  }
  return (c ^ 0xffffffff) >>> 0;
}
