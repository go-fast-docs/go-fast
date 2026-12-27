# Copyright 2025-2026 Andrew O'Shei
# SPDX-License-Identifier: Apache-2.0

"""Tests of the package against a real gofast command: the one installed
with it, or the one GOFAST_BINARY names."""

from __future__ import annotations

import io
import os
import subprocess
import sys
import zipfile
from pathlib import Path

import pytest

import gofast

HERE = Path(__file__).resolve().parent
# The command's test workbook, encrypted with the password "s3cret".
ENCRYPTED = HERE.parent.parent / "cmd" / "gofast" / "testdata" / "encrypted.xlsx"


def test_extract_json(tmp_path: Path) -> None:
    p = tmp_path / "a.md"
    p.write_text("# Title\n\nSome **bold** text.\n")
    doc = gofast.extract(p)
    assert doc["source"]["format"] == "md"
    blocks = doc["parts"][0]["blocks"]
    assert [b["kind"] for b in blocks] == ["heading", "paragraph"]
    assert blocks[1]["text"] == "Some bold text."
    assert "spans" not in blocks[1]
    assert "spans" in gofast.extract(p, spans=True)["parts"][0]["blocks"][1]


def test_extract_markdown_and_text(tmp_path: Path) -> None:
    p = tmp_path / "a.html"
    p.write_text("<h1>Title</h1><p>Para.</p>")
    assert gofast.extract(p, format="markdown") == "# Title\n\nPara.\n"
    page = gofast.extract(p, format="html")
    assert page.startswith("<!DOCTYPE html>") and "Title</h1>" in page
    assert gofast.extract(p, format="html", fragment=True).startswith("<article")
    assert "Para." in gofast.extract(p, format="text")


def test_markdown_formatting_and_pictures(tmp_path: Path) -> None:
    p = tmp_path / "a.html"
    gif = "R0lGODlhAQABAAAAACH5BAEAAAAALAAAAAABAAEAAAIBRAA7"
    p.write_text(f'<p>Some <b>bold</b> <a href="https://example.org">link</a>.</p><img alt="a dot" src="data:image/gif;base64,{gif}">')
    assert gofast.extract(p, format="markdown") == "Some **bold** [link](<https://example.org>).\n\n<!-- image -->\na dot\n"
    assert "Some bold [link]" in gofast.extract(p, format="markdown", emphasis=False)
    assert "Some bold link." in gofast.extract(p, format="markdown", spans=False)
    folder = tmp_path / "pictures"
    md = gofast.extract(p, format="markdown", images_dir=str(folder))
    (saved,) = folder.iterdir()
    assert saved.suffix == ".gif" and saved.read_bytes().startswith(b"GIF89a")
    assert f"/{saved.name})" in md and "![a dot](" in md
    image = gofast.extract(p, images_dir=str(folder))["parts"][0]["blocks"][1]["image"]
    assert image["src"].endswith("/" + saved.name) and "data" not in image


def test_exclude_notes(tmp_path: Path) -> None:
    p = tmp_path / "a.html"
    p.write_text('<p title="Tip.">Text.</p>')  # a title is a note of the kind attribute
    assert "Tip." in gofast.extract(p, format="markdown")
    assert "Tip." in gofast.extract(p, format="markdown", exclude_notes=["comment", "deletion"])
    assert gofast.extract(p, format="markdown", exclude_notes=["attribute"]) == "Text.\n"
    assert gofast.extract(p, format="markdown", exclude_notes=True) == "Text.\n"


def test_extract_bytes() -> None:
    doc = gofast.extract_bytes(b"<p>From bytes.</p>")
    assert doc["source"]["name"] == "-"
    assert doc["parts"][0]["blocks"][0]["text"] == "From bytes."


def test_errors(tmp_path: Path) -> None:
    with pytest.raises(gofast.NotFound) as e:
        gofast.extract(tmp_path / "missing.pdf")
    assert isinstance(e.value, FileNotFoundError)
    bad = tmp_path / "bad.pdf"
    bad.write_bytes(b"%PDF-1.4 garbage")
    with pytest.raises(gofast.Malformed) as e:
        gofast.extract(bad)
    assert e.value.kind == "malformed" and e.value.path == str(bad) and e.value.message
    with pytest.raises(TypeError):
        gofast.extract(bad, no_such_option=True)
    with pytest.raises(ValueError):
        gofast.extract(bad, format="xml")


def test_password() -> None:
    with pytest.raises(gofast.PasswordRequired):
        gofast.extract(ENCRYPTED)
    with pytest.raises(gofast.WrongPassword):
        gofast.extract(ENCRYPTED, password="wrong")
    doc = gofast.extract(ENCRYPTED, password="s3cret")
    assert doc["source"]["format"] == "xlsx"


def test_password_for_bytes() -> None:
    # An encrypted file given as bytes is told by them, and opened.
    data = ENCRYPTED.read_bytes()
    with pytest.raises(gofast.PasswordRequired):
        gofast.extract_bytes(data)
    assert gofast.extract_bytes(data, password="s3cret")["source"]["format"] == "xlsx"


def test_password_not_on_command_line() -> None:
    args, env = gofast._command("json", 1, "s3cret", {})
    assert "s3cret" not in args
    assert env is not None and env[gofast._PASSWORD_ENV] == "s3cret"


def test_extract_many(tmp_path: Path) -> None:
    (tmp_path / "d").mkdir()
    (tmp_path / "d" / "one.txt").write_text("One.\n")
    (tmp_path / "d" / "two.txt").write_text("Two.\n")
    z = tmp_path / "a.zip"
    with zipfile.ZipFile(z, "w") as f:
        f.writestr("in.txt", "In the zip.\n")
    bad = tmp_path / "bad.pdf"
    bad.write_bytes(b"%PDF-1.4 garbage")
    paths = [tmp_path / "d", bad, tmp_path / "missing.txt", z]
    results = list(gofast.extract_many(paths, workers=2))
    assert [r.path for r in results] == [
        str(tmp_path / "d" / "one.txt"), str(tmp_path / "d" / "two.txt"), str(bad),
        str(tmp_path / "missing.txt"), str(z) + "/in.txt",
    ]
    assert [r.ok for r in results] == [True, True, False, False, True]
    assert isinstance(results[2].error, gofast.Malformed)
    assert isinstance(results[3].error, gofast.NotFound)
    assert results[4].document["parts"][0]["blocks"][0]["text"] == "In the zip."
    md = list(gofast.extract_many([tmp_path / "d"], format="markdown"))
    assert [r.document for r in md] == ["One.\n", "Two.\n"]
    assert list(gofast.extract_many([])) == []


def test_skipped_member(tmp_path: Path) -> None:
    # A picture in an archive is skipped: no document, and no failure.
    z = tmp_path / "site.zip"
    with zipfile.ZipFile(z, "w") as f:
        f.writestr("index.html", "<p>Home</p>")
        f.writestr("logo.png", b"\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01")
    results = list(gofast.extract_many([z]))
    assert [r.path for r in results] == [str(z) + "/index.html", str(z) + "/logo.png"]
    assert results[0].ok and results[0].skipped is None
    skipped = results[1]
    assert not skipped.ok and skipped.error is None and skipped.document is None
    assert skipped.skipped == "binary data, which no library reads"


def test_directory_with_nothing_to_read(tmp_path: Path) -> None:
    d = tmp_path / "empty"
    d.mkdir()
    results = list(gofast.extract_many([d]))
    assert len(results) == 1 and not results[0].ok and results[0].error is None
    assert results[0].path == str(d) and results[0].skipped == f"no file of a known format in {d}"
    with pytest.raises(gofast.ExtractError) as e:
        gofast.extract(d)
    assert e.value.kind == "skipped" and e.value.message == f"no file of a known format in {d}"


def test_large_input_refused_early() -> None:
    # More than a pipe holds, and over the bound: the command stops reading.
    big = b"a" * (8 << 20)
    with pytest.raises(gofast.LimitExceeded) as e:
        gofast.extract_bytes(big, max_input_bytes=1000)
    assert e.value.kind == "limit_exceeded"
    with pytest.raises(gofast.ExtractError, match="-images"):
        gofast.extract_bytes(big, images="bogus")


@pytest.mark.skipif(not hasattr(os, "mkfifo"), reason="needs a named pipe")
def test_timeout(tmp_path: Path) -> None:
    # A named pipe nobody writes to: the command waits until it is stopped.
    fifo = tmp_path / "never.txt"
    os.mkfifo(fifo)
    with pytest.raises(subprocess.TimeoutExpired):
        gofast.extract(fifo, timeout=0.2)


# A command that writes its arguments beside it and answers as gofast does
# for a file that takes longer than -timeout: whether a limit has passed in
# the real one is a matter of the clock.
LATE = """#!/bin/sh
printf '%s\\n' "$@" > "$0.args"
printf '%s\\n' '{"path":"a.txt","error":{"kind":"limit_exceeded","message":"not read within 1ns, the longest one file may take (-timeout)"}}'
echo 'gofast: 0 documents, 1 not read, in 0.0s' >&2
exit 1
"""


@pytest.mark.skipif(os.name == "nt", reason="needs a shell")
def test_file_past_its_time_limit(tmp_path: Path, monkeypatch: pytest.MonkeyPatch) -> None:
    late = tmp_path / "late"
    late.write_text(LATE)
    late.chmod(0o755)
    monkeypatch.setenv("GOFAST_BINARY", str(late))
    results = list(gofast.extract_many(["a.txt"], timeout=1e-9))
    assert len(results) == 1 and isinstance(results[0].error, gofast.LimitExceeded)
    assert "-timeout" in results[0].error.message
    assert "-timeout=0.000000001s" in Path(f"{late}.args").read_text().split()


# A command that answers with a whole line, a line that is not JSON,
# another whole one, and the start of a line it is killed within.
KILLED = """#!/bin/sh
echo 'x.txt: an earlier failure' >&2
printf '%s\\n' '{"path":"a.txt","document":{"parts":[]}}'
printf '%s\\n' '{"path":"b \\"b\\".txt","document":{"parts":[}}'
printf '%s\\n' 'no line of gofast'
printf '%s\\n' '{"path":"c.txt","document":{"parts":[]}}'
printf '%s' '{"path":"d.txt","document":{"par'
kill -9 $$
"""


@pytest.mark.skipif(os.name == "nt", reason="needs a shell")
def test_output_that_cannot_be_read(tmp_path: Path, monkeypatch: pytest.MonkeyPatch) -> None:
    def command(script: str) -> None:
        (tmp_path / "fake").write_text(script)
        (tmp_path / "fake").chmod(0o755)

    monkeypatch.setenv("GOFAST_BINARY", str(tmp_path / "fake"))
    command(KILLED)
    got = []
    with pytest.raises(gofast.ExtractError, match="signal 9") as e:
        for r in gofast.extract_many(["a.txt", 'b "b".txt', "c.txt", "d.txt"]):
            got.append(r)
    assert e.value.path == "d.txt"
    assert [(r.path, r.ok) for r in got] == [("a.txt", True), ('b "b".txt', False), ("", False), ("c.txt", True)]
    assert all(type(r.error) is gofast.ExtractError for r in got if not r.ok)
    with pytest.raises(gofast.ExtractError, match="signal 9") as e:
        gofast.extract("d.txt")
    assert e.value.path == "d.txt"
    for line in ('{"path":"d.txt","document":{"par', "", "[1]", '{"path":"d.txt"}', "[" * 100_000):
        command(f"#!/bin/sh\ncat >/dev/null\nprintf '%s\\n' '{line}'\n")
        with pytest.raises(gofast.ExtractError):
            gofast.extract("d.txt")
        with pytest.raises(gofast.ExtractError):
            gofast.extract_bytes(b"x")


@pytest.mark.skipif(os.name == "nt", reason="needs a shell")
def test_command_ended_with_status_1(tmp_path: Path, monkeypatch: pytest.MonkeyPatch) -> None:
    """As Windows ends a process, and as an interrupt ends the command:
    between two lines, with the status of a run that failed to read a
    file. What it says at its end tells them apart."""
    fake = tmp_path / "fake"
    monkeypatch.setenv("GOFAST_BINARY", str(fake))
    last = "gofast: 1 document, 1 not read, 2 skipped, in 0.1s"
    for said, whole in (("b.txt: damaged", False), (f"gofast: interrupted\n{last}", False), (f"b.txt: damaged\n{last}", True),
                        (f"gofast: interrupted\nx: no such file\n{last}", True)):
        fake.write_text(f"""#!/bin/sh
printf '%s\\n' '{{"path":"a.txt","document":{{}}}}' '{{"path":"b.txt","error":{{"kind":"malformed","message":"damaged"}}}}'
echo '{said}' >&2
exit 1
""")
        fake.chmod(0o755)
        got = []
        try:
            for r in gofast.extract_many(["a.txt", "b.txt", "c.txt"]):
                got.append(r.ok)
            assert whole
        except gofast.ExtractError as e:
            assert not whole and "before it had read every file" in e.message and e.path is None
        assert got == [True, False]


def test_batch_to_its_end(tmp_path: Path) -> None:
    """The real command counts what it read in its last line, which is
    looked for; a path may hold what it says when it is interrupted."""
    (tmp_path / "a.txt").write_text("A.\n")
    results = list(gofast.extract_many([tmp_path / "gofast: interrupted\nx", tmp_path / "a.txt"]))
    assert [r.ok for r in results] == [False, True]


# JSON holds no time with an offset of 24 hours, which this message has.
NO_JSON = "From: a@example.com\nDate: Thu, 1 Feb 2024 10:00:00 +2400\nSubject: x\n\n" + "A line of the message.\n" * 20000


def test_document_that_cannot_be_written(tmp_path: Path) -> None:
    for name, text in (("a.txt", "A.\n"), ("b.eml", NO_JSON), ("c.txt", "C.\n")):
        (tmp_path / name).write_text(text)
    results = list(gofast.extract_many([tmp_path]))
    assert [r.ok for r in results] == [True, False, True]
    assert results[1].path.endswith("b.eml") and "cannot be written as JSON" in results[1].error.message
    with pytest.raises(gofast.ExtractError, match="cannot be written as JSON"):
        gofast.extract(tmp_path / "b.eml")
    with pytest.raises(gofast.ExtractError, match="cannot be written as JSON"):
        gofast.extract_bytes(NO_JSON.encode())
    assert "A line of the message." in gofast.extract(tmp_path / "b.eml", format="text")


def test_time_limit_of_a_file(tmp_path: Path) -> None:
    (tmp_path / "a.txt").write_text("A.\n")
    (tmp_path / "b.txt").write_text("B.\n")
    for timeout in (None, 0, 60, 0.5e2):
        assert [r.ok for r in gofast.extract_many([tmp_path], timeout=timeout)] == [True, True]
    for timeout in (None, 0, 60):
        assert gofast.extract(tmp_path / "a.txt", format="text", timeout=timeout).strip() == "A."
    # A call with a timeout of its own has no other limit of time.
    command = lambda limit: [a for a in gofast._command("json", 1, None, {}, limit)[0] if a.startswith("-timeout")]
    assert command(None) == [] and command("0") == ["-timeout=0"]


def test_command_cannot_be_started(tmp_path: Path, monkeypatch: pytest.MonkeyPatch) -> None:
    (tmp_path / "a.txt").write_text("A.\n")
    monkeypatch.setenv("GOFAST_BINARY", str(tmp_path / "no-such-gofast"))
    with pytest.raises(FileNotFoundError):
        gofast.extract(tmp_path / "a.txt")
    with pytest.raises(FileNotFoundError):
        gofast.extract_bytes(b"A.")
    with pytest.raises(FileNotFoundError):
        list(gofast.extract_many([tmp_path]))
    with pytest.raises(FileNotFoundError):
        gofast.version()


def test_extract_many_stops_early(tmp_path: Path) -> None:
    for i in range(50):
        (tmp_path / f"{i:02}.txt").write_text(f"File {i}.\n")
    it = gofast.extract_many([tmp_path], workers=1)
    first = next(it)
    assert first.ok and first.path.endswith("00.txt")
    it.close()  # stops the command


def test_several_documents_refused(tmp_path: Path) -> None:
    (tmp_path / "a.txt").write_text("A.\n")
    (tmp_path / "b.txt").write_text("B.\n")
    with pytest.raises(ValueError, match="extract_many"):
        gofast.extract(tmp_path)


def test_version_and_command() -> None:
    v = gofast.version()
    assert v.startswith("v") or v.startswith("(devel)")
    out = subprocess.run([sys.executable, "-m", "gofast", "-version"], capture_output=True, text=True, check=True).stdout
    assert out.strip() == "gofast " + v
