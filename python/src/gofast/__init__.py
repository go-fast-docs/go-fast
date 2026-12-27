# Copyright 2025-2026 Andrew O'Shei
# SPDX-License-Identifier: Apache-2.0

"""Read documents of many formats into one model of text and tables, each
block traced to its source: PDF, Word, Excel, PowerPoint, OpenDocument, RTF,
email, HTML, Markdown, EPUB, XML and more.

The reading is done by the ``gofast`` command, installed with this
package; each call runs it. The model is go-fast-core's, as JSON: see
https://github.com/go-fast-docs/go-fast-core.

    import gofast

    doc = gofast.extract("report.pdf")              # a dict
    text = gofast.extract("notes.docx", format="markdown")
    for r in gofast.extract_many(["a.pdf", "mail/", "archive.zip"]):
        if r.ok:
            print(r.path, r.document["source"]["format"])
        else:
            print(r.path, r.error or r.skipped)
"""

from __future__ import annotations

import collections
import json
import os
import re
import subprocess
import threading
from dataclasses import dataclass
from typing import Any, Iterable, Iterator, Literal, Union

from ._binary import binary_path

__all__ = [
    "extract",
    "extract_bytes",
    "extract_many",
    "Result",
    "ExtractError",
    "PasswordRequired",
    "WrongPassword",
    "KeyRequired",
    "LimitExceeded",
    "Unsupported",
    "Malformed",
    "NotFound",
    "binary_path",
    "version",
]

# The version of this package, which is the version of the gofast command
# it carries; written when the wheel is built.
__version__ = "0.0.0.dev0"

Format = Literal["json", "markdown", "html", "text"]
StrPath = Union[str, "os.PathLike[str]"]


class ExtractError(Exception):
    """A document that could not be read.

    ``kind`` says why, as the command names it (each subclass has one);
    ``path`` is the path given, ``"-"`` for bytes; ``message`` is the
    command's message.
    """

    kind = "failed"

    def __init__(self, message: str, *, path: str | None = None, kind: str | None = None, stderr: str = ""):
        super().__init__(f"{path}: {message}" if path else message)
        self.message = message
        self.path = path
        if kind:
            self.kind = kind
        self.stderr = stderr


class PasswordRequired(ExtractError):
    """The file is encrypted, and no password was given."""

    kind = "password_required"


class WrongPassword(ExtractError):
    """The file is encrypted, and the password given does not open it."""

    kind = "wrong_password"


class KeyRequired(ExtractError):
    """The file is encrypted for a certificate, and no key opens it."""

    kind = "key_required"


class LimitExceeded(ExtractError):
    """A limit stopped the reading (a size, a depth, the text)."""

    kind = "limit_exceeded"


class Unsupported(ExtractError):
    """The file is of a kind, or uses a feature, that is not read."""

    kind = "unsupported"


class Malformed(ExtractError):
    """The file is damaged beyond what can be read."""

    kind = "malformed"


class NotFound(ExtractError, FileNotFoundError):
    """There is no file at the path."""

    kind = "not_found"


_ERRORS = {c.kind: c for c in (PasswordRequired, WrongPassword, KeyRequired, LimitExceeded, Unsupported, Malformed, NotFound)}


def _error(path: str | None, err: dict[str, str], stderr: str = "") -> ExtractError:
    kind = err.get("kind", "failed")
    return _ERRORS.get(kind, ExtractError)(err.get("message", ""), path=path, kind=kind, stderr=stderr)


@dataclass(frozen=True)
class Result:
    """One line of what ``extract_many`` read.

    ``path`` is the path given, or a member's path under its archive's
    (a path that is not valid UTF-8 has U+FFFD for each byte that is
    not, so it cannot be matched to the path given byte for byte).
    ``document`` is the document: a dict for JSON, a string for Markdown,
    HTML and text. ``error`` is set for a file, or a member of an archive,
    that could not be read. ``skipped`` (a reason) is set for what gave
    no document and is not a failure: a member of an archive that no
    library reads (a picture, other binary data), a tar hard link to a
    member read under its own name, a directory with no file of a known
    format. ``ok`` is true only for a document.
    """

    path: str
    document: Any = None
    error: ExtractError | None = None
    skipped: str | None = None

    @property
    def ok(self) -> bool:
        return self.error is None and self.skipped is None


# The options, by keyword: the command's flag and what the value is.
_OPTIONS: dict[str, tuple[str, str]] = {
    "spans": ("spans", "bool"),
    "cells": ("cells", "bool"),
    "rounded": ("rounded", "bool"),
    "emphasis": ("emphasis", "bool"),
    "images": ("images", "str"),
    "images_dir": ("images-dir", "str"),
    "children": ("children", "bool_or_str"),
    "furniture": ("furniture", "bool"),
    "stored": ("stored", "bool_or_list"),
    "part_markers": ("part-markers", "bool"),
    "loc_markers": ("loc-markers", "bool"),
    "fragment": ("fragment", "bool"),
    "exclude_display": ("exclude-display", "bool_or_list"),
    "exclude_notes": ("exclude-notes", "bool_or_list"),
    "charset": ("charset", "str"),
    "keys": ("key", "list"),
    "xml_profiles": ("xml-profile", "list"),
    "xml_attributes": ("xml-attributes", "bool"),
    "max_input_bytes": ("max-input-bytes", "int"),
    "max_decoded_bytes": ("max-decoded-bytes", "int"),
    "max_text_bytes": ("max-text-bytes", "int"),
    "max_depth": ("max-depth", "int"),
    "max_member_bytes": ("max-member-bytes", "int"),
    "max_archive_bytes": ("max-archive-bytes", "int"),
    "max_memory_bytes": ("max-memory-bytes", "int"),
}

# The environment variable the password is passed in: a command line can
# be read by every user of the machine, the environment only by its own.
_PASSWORD_ENV = "GOFAST_PYTHON_PASSWORD"


def _command(fmt: str, workers: int, password: str | None, options: dict[str, Any],
             limit: str | None = None) -> tuple[list[str], dict[str, str] | None]:
    """The command line and the environment; limit is the command's -timeout."""
    if fmt not in ("json", "markdown", "html", "text"):
        raise ValueError(f"format {fmt!r}: json, markdown, html or text")
    args = [binary_path(), "-envelope", "-quiet", "-format", fmt, "-j", str(workers)]
    if limit is not None:
        args.append(f"-timeout={limit}")
    for name, value in options.items():
        if name not in _OPTIONS:
            raise TypeError(f"unknown option {name!r}; the options are: {', '.join(sorted(_OPTIONS))}, password")
        if value is None:
            continue
        flag, kind = _OPTIONS[name]
        if isinstance(value, bool):
            if kind not in ("bool", "bool_or_str", "bool_or_list"):
                raise TypeError(f"{name}: not a yes-or-no option")
            args.append(f"-{flag}={'true' if value else 'false'}")
        elif kind == "list":
            values = [value] if isinstance(value, (str, os.PathLike)) else list(value)
            for v in values:
                args += [f"-{flag}", os.fspath(v)]
        elif kind == "bool_or_list":
            values = [value] if isinstance(value, str) else list(value)
            args.append(f"-{flag}={','.join(values)}")
        elif kind == "int":
            if not isinstance(value, int):
                raise TypeError(f"{name}: an int")
            args.append(f"-{flag}={value}")
        else:
            args.append(f"-{flag}={value}")
    env = None
    if password is not None:
        env = dict(os.environ)
        env[_PASSWORD_ENV] = password
        args += ["-password-env", _PASSWORD_ENV]
    return args, env


def _decode(line: bytes, fmt: str, stderr: str = "", given: str | None = None) -> Result:
    """The result a line of the command is; an ExtractError for a line
    that is none, which no line is unless the command is at fault or its
    output was cut off: of the path the line names, or else given."""
    try:
        rec = json.loads(line)
        path = rec["path"]
        if "error" in rec:
            return Result(path, error=_error(path, rec["error"], stderr))
        if "skipped" in rec:
            return Result(path, skipped=rec["skipped"])
        return Result(path, document=rec["document" if fmt == "json" else fmt])
    except (ValueError, LookupError, TypeError, AttributeError, RecursionError) as e:
        raise ExtractError(f"gofast wrote a line that cannot be read: {e}", path=_path_of(line) or given, stderr=stderr) from e


def _path_of(line: bytes) -> str | None:
    """The path a line begins with, if it holds that much."""
    m = re.match(rb'\{"path":("(?:[^"\\]|\\.)*")', line)
    try:
        return json.loads(m[1]) if m else None
    except ValueError:
        return None


def _ended(returncode: int) -> str:
    """How the command ended, when that is not as it should."""
    if returncode < 0:
        return f"gofast was ended by signal {-returncode}"
    return f"gofast exited with status {returncode}"


def _complete(stderr: str) -> bool:
    """Whether the command, with status 1, came to the end of its inputs:
    its last line then counts them. A status of 1 alone does not say so:
    that is also how Windows ends a process (taskkill), and how the
    command ends when it is interrupted."""
    *_, before, last = ["", "", *stderr.split("\n")[:-1]]
    return re.match(r"gofast: \d+ documents?, \d+ not read", last) is not None and before != "gofast: interrupted"


def _one(args: list[str], env: dict[str, str] | None, fmt: str, data: bytes | None, timeout: float | None, what: str) -> Any:
    p = subprocess.run(args, input=data, stdin=None if data is not None else subprocess.DEVNULL,
                       capture_output=True, env=env, timeout=timeout or None)
    stderr = p.stderr.decode("utf-8", "replace")
    if p.returncode < 0:  # it was at work on the one file it was given
        raise ExtractError(_ended(p.returncode), path=args[-1], stderr=stderr)
    if p.returncode not in (0, 1):
        raise ExtractError(stderr.strip() or _ended(p.returncode), stderr=stderr)
    results = [_decode(line, fmt, stderr, args[-1]) for line in p.stdout.splitlines() if line.strip()]
    if not results:
        raise ExtractError(stderr.strip() or "gofast wrote nothing", path=args[-1], stderr=stderr)
    if len(results) > 1:
        raise ValueError(f"{what} gives {len(results)} documents (an archive, a directory, or children='separate'): use extract_many")
    r = results[0]
    if r.error is not None:
        raise r.error
    if r.skipped is not None:
        raise ExtractError(r.skipped, path=r.path, kind="skipped", stderr=stderr)
    return r.document


def extract(path: StrPath, *, format: Format = "json", password: str | None = None,
            timeout: float | None = None, **options: Any) -> Any:
    """Read one document.

    Returns the document: a dict for ``format="json"`` (the model of
    go-fast-core), a string for ``"markdown"``, ``"html"`` (a
    page) and ``"text"``. Raises an ``ExtractError`` (a subclass saying why) if it cannot be read, or if the
    command is killed before it has written it, and
    ``ValueError`` for a path that gives several documents (a directory,
    an archive): read those with ``extract_many``.

    The command gives a file a limit of time (see ``gofast -h``,
    ``-timeout``); one that passes it raises ``LimitExceeded``. With
    ``timeout`` (seconds) that is the only limit, over the whole call;
    ``0`` is no limit, as in ``extract_many``.

    Two things are not failures of reading and are raised as Python
    gives them: ``subprocess.TimeoutExpired`` when ``timeout`` passes,
    the command having been stopped; and ``FileNotFoundError``
    or ``PermissionError`` (an ``OSError``) when the command cannot be
    started. ``TypeError`` is raised for an option that does not exist.

    The path ``"-"`` is not a file's name here, as it is not for the
    command, which reads its standard input for it (empty, in this
    package): give a file of that name as ``"./-"``.

    ``password`` opens an encrypted file; it is passed to the command in
    its environment, never on its command line. The other options are
    the command's flags, by name with ``_`` for ``-``: ``spans``,
    ``cells``, ``images`` (``"none"``, ``"meta"``, ``"data"``,
    ``"files"``), ``images_dir`` (the folder for ``"files"``, which it
    stands for: pictures are saved to it, whose files the
    Markdown and the HTML link to and the JSON names in ``src``, as they are reached
    from the working directory), ``emphasis`` (false: no bold, italic
    and the like in Markdown and HTML; ``spans=False`` leaves out links too),
    ``fragment`` (in HTML, an ``<article>`` in place of a page),
    ``children``, ``furniture``, ``stored``, ``part_markers``,
    ``loc_markers``, ``exclude_display``, ``exclude_notes`` (true, or kinds
    such as ``["comment", "deletion"]``), ``charset``, ``keys``,
    ``xml_profiles``, ``xml_attributes`` and the limits ``max_input_bytes``,
    ``max_decoded_bytes``, ``max_text_bytes``, ``max_depth``,
    ``max_member_bytes``, ``max_archive_bytes``, ``max_memory_bytes``
    (see ``gofast -h``).
    """
    args, env = _command(format, 1, password, options, None if timeout is None else "0")
    p = os.fspath(path)
    return _one(args + ["--", p], env, format, None, timeout, repr(p))


def extract_bytes(data: bytes, *, format: Format = "json", password: str | None = None,
                  timeout: float | None = None, **options: Any) -> Any:
    """Read one document from its bytes; its format is told from them.

    As ``extract``, with the same exceptions; the document's
    ``source.name`` is ``"-"``. Data the command refuses before it has
    read all of it (larger than ``max_input_bytes``) raises the
    ``ExtractError`` that says why (``LimitExceeded``).
    """
    args, env = _command(format, 1, password, options, None if timeout is None else "0")
    return _one(args + ["-"], env, format, bytes(data), timeout, "the data")


def extract_many(paths: Iterable[StrPath], *, format: Format = "json", workers: int | None = None,
                 password: str | None = None, timeout: float | None = None, **options: Any) -> Iterator[Result]:
    """Read many files, directories and archives with one gofast command.

    Yields a ``Result`` for each document as it is read, in the order of
    the paths given (a directory's files in name order, an archive's
    members in its order). A file that cannot be read is a ``Result`` with
    its ``error``; reading goes on. ``workers`` is how many files are read
    at once (the command's default: the number of processors). ``timeout``
    is the longest one file may take, in seconds, with the files embedded
    in it (a member of an archive is a file): one that takes longer is a
    ``Result`` with a ``LimitExceeded``, and the next is read. ``0`` is no
    limit, and ``None`` the command's default. The other arguments are as
    for ``extract``.

    Stopping early (leaving the loop) stops the command. ``FileNotFoundError`` or ``PermissionError`` is
    raised, at the first result asked for, when the command cannot be
    started, and an ``ExtractError`` at the end when the command itself
    failed or was killed: the results before it are whole, and its
    ``path`` is that of the document the output is cut off in, if it is.
    """
    names = [os.fspath(p) for p in paths]
    if not names:
        return
    args, env = _command(format, workers or os.cpu_count() or 1, password, options,
                         None if timeout is None else f"{timeout:.9f}s")
    args.remove("-quiet")  # its last line says that it came to the end
    proc = subprocess.Popen(args + ["--", *names], stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                            stderr=subprocess.PIPE, env=env)
    # The command's messages, read as they come so that it never waits on
    # them; the last of them are kept for an error.
    tail: collections.deque[bytes] = collections.deque(maxlen=200)
    reader = threading.Thread(target=lambda: tail.extend(proc.stderr), daemon=True)  # type: ignore[arg-type]
    reader.start()
    finished = False
    try:
        assert proc.stdout is not None
        cut = None  # the line the command was writing when it ended
        for line in proc.stdout:
            if not line.endswith(b"\n"):
                cut = line
            elif line.strip():
                try:
                    result = _decode(line, format)
                except ExtractError as e:
                    result = Result(e.path or "", error=e)
                yield result
        proc.wait()
        reader.join()
        finished = True
        stderr = b"".join(tail).decode("utf-8", "replace")
        if cut is not None or proc.returncode != 0 and not (proc.returncode == 1 and _complete(stderr)):
            # What it wrote there may be about the files before.
            message = _ended(proc.returncode)
            if cut is not None:
                message += "; its output is cut off within this document"
            elif proc.returncode == 1:
                message += " before it had read every file"
            elif proc.returncode > 0:
                message = stderr.strip() or message
            raise ExtractError(message, path=_path_of(cut or b""), stderr=stderr)
    finally:
        if not finished and proc.poll() is None:
            proc.kill()
            proc.wait()
        if proc.stdout:
            proc.stdout.close()


def version() -> str:
    """The version of the gofast command this package runs, as ``v0.7.2``."""
    out = subprocess.run([binary_path(), "-version"], capture_output=True, check=True, text=True).stdout.strip()
    return out.removeprefix("gofast ").strip()
