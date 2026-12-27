# Copyright 2025-2026 Andrew O'Shei
# SPDX-License-Identifier: Apache-2.0

"""Score the texts of bench.py --texts (RULES.md, "Text found"); prints figures only.

    python -I score.py OUT/texts SCORES.json [BROWSER_TEXTS]

A word is a run of letters and digits with a letter in it, case-folded; a number is
one without. For each file and tool the yardstick is what at least two of the other
tools give (for web pages, what a browser shows), and the figures are the shares of
it that the tool gives:

Two tools that read a format with one library are one witness (ENGINE): they share
its faults, and calamine's letters set apart ("t i t l e") in some .xls files are
kreuzberg's too. A word that a tool leaves divided at the end of a line
("distribu-", "tion") is joined, in every text alike.

  words    each word once. A text that a tool repeats (merged cells, feeds that
           hold an article twice) counts as one that is given once.
  counted  each word as often as the second most of the others gives it.
  exact    each number once, and apart: counted only if the tool gives the value the
           others give, to the 15 digits a spreadsheet keeps. 12.35 is not 12.349999.
           29.5 % is 0.295, as the same number. The time 00:00:00 that some tools write
           after every date is no number.
  shown    the same, but counted too if the tool gives it as a cell shows it: rounded,
           or in thousands or millions. What "shown" has over "exact" is digits or
           scale that a reader of the text does not get.
           The name of a mail's field ("Subject:") is a label the tool writes.
  extra    (web pages, precision) words that the page states and a browser does not
           show, the descriptions of images and the labels of buttons and fields,
           are neither found nor extra: tools that give them are not marked down.

Links apart (web pages): where two links to different addresses follow each other
with nothing between them, a browser's text runs them together ("ContactAbout"),
though they are two texts. A tool that writes the two words apart gives the word, and
its words are not extra; one that runs them together gives it too. Only the places
where such links meet in the page's source count: a word that a tool breaks anywhere
else is still a word it does not give.

Tags of HTML in a text are not words (a feed holds its articles as HTML, which some
tools give as it is), nor is what a tool writes in place of a picture, nor an
address. A file a tool failed on is one of which it gives nothing. Files with fewer
than 20 words in the yardstick are left out. The mean over files.
"""
import collections, html, json, os, re, sys
from concurrent.futures import ProcessPoolExecutor

# The library each tool reads a format with, where another tool uses it too.
ENGINE = {
    "pdf": {"kreuzberg": "pdfium", "pypdfium2": "pdfium", "markitdown": "pdfminer", "pdfplumber": "pdfminer", "pymupdf": "mupdf", "pymupdf4llm": "mupdf"},
    "xls": {"kreuzberg": "calamine"}, "ods": {"kreuzberg": "calamine"}, "xlsx": {"kreuzberg": "calamine", "markitdown": "openpyxl"},
    "pptx": {"markitdown": "python_pptx"}, "eml": {"mail_parser": "stdlib_email"},
}
DIVIDED = re.compile(r"(?<=[^\W\d_])[-\u2010\u00ad][ \t]*(?:<br ?/?>|\r?\n\s*)(?=[^\W\d_])")


def engine(fmt, t):
    return "go-fast" if t.startswith("go-fast") else ENGINE.get(fmt, {}).get(t, t)


WORD = re.compile(r"[^\W_]+")
NOT_TEXT = re.compile(r"<!--.*?-->|\*\*==> picture .*? <==\*\*|</?[a-zA-Z][^<>]*>|(?:https?|mailto|data):[^\s)>\"\]]+|\]\([^)\n]*\)", re.S)
SUPER = re.compile(r"</?su[bp]>")
SET = os.path.join(os.path.dirname(os.path.abspath(__file__)), "set")
ESCAPE = re.compile(r"\\([!-/:-@\[-`{-~])|&(?:nbsp|amp|lt|gt|quot|#\d+);")


NUM = re.compile(r"\d+(?:[.,'\u00a0\u202f]\d+)*(?:[eE][-+]?\d+)?")
SPACED = re.compile(r"(?<![\d.,])\d{1,3}(?:[ \u00a0\u202f]\d{3})+(?:[.,]\d+)?(?![\d])")
PERCENT = re.compile(f"({NUM.pattern})[ \u00a0\u202f]?%")
MIDNIGHT = re.compile(r"[T ]00:00:00(?:\.0+)?")
STATED = re.compile(r"""\b(?:alt|title|aria-label|placeholder|value|label|content|summary)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))""", re.I)


def readings(tok):
    """The values a number as written can have, each with its decimals: 1,234 is 1234 or 1.234."""
    m, _, e = tok.lower().partition("e")
    seps = re.findall(r"[^\d]", m)
    out = {(float(re.sub(r"[^\d]", "", m)), 0)} if seps and all(len(p) == 3 for p in re.split(r"[^\d]", m)[1:]) or not seps else set()
    if seps and seps[-1] in ".," and seps.count(seps[-1]) == 1:
        whole, _, frac = m.rpartition(seps[-1])
        out.add((float(re.sub(r"[^\d]", "", whole) + "." + frac), len(frac)))
    if not e:
        return out
    k = int(e)
    return {(v * 10.0**k, max(0, d - k)) for v, d in out} if abs(k) < 300 else set()


def numbers(path):
    try:
        with open(path, encoding="utf-8", errors="replace") as f:
            s = MIDNIGHT.sub(" ", ESCAPE.sub(lambda m: m[1] or " ", NOT_TEXT.sub(" ", f.read())))
    except FileNotFoundError:
        return set()
    s += " | " + " | ".join(re.sub(r"\s", "", m) for m in SPACED.findall(s))  # 1 941 is 1941 too
    out = {r for t in set(NUM.findall(s)) if len(t) < 40 for r in readings(t)}
    return out | {(v / 100, d + 2) for t in set(PERCENT.findall(s)) if len(t) < 40 for v, d in readings(t)}


def inexact(want, got):
    """Those of the values want that got does not give, equal to the 15 digits a spreadsheet keeps."""
    have = {float(f"{v:.15g}") for v, _ in got}
    return [v for v in want if float(f"{v:.15g}") not in have]


def lacking(want, got):
    """Those of the values want that got does not give, as they are or as they are shown."""
    shown = {}
    for v, d in got:
        shown.setdefault(min(d, 15), set()).add(round(v, min(d, 15)))
    return [v for v in want if not any(round(x, d) in s for d, s in shown.items() for x in ((v, v * 100, v / 1000, v / 1e6) if d or v >= 10 or v % 1 else (v,)))]


FIELD = re.compile(r"^(?:subject|from|to|cc|date):", re.I | re.M)


SKIP_TAG = re.compile(r"""<!--.*?-->|<(script|style)\b.*?</\1\s*>|<(/?)([a-zA-Z][^\s/>]*)((?:[^>"']++|"[^"]*"|'[^']*')*+)>""", re.S | re.I)
HREF = re.compile(r"""(?:^|\s)href\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))""", re.I)
CHARSET = re.compile(rb"""charset\s*=\s*["']?([\w-]+)""", re.I)
FIRST, LAST = re.compile(r"[^\W_]+"), re.compile(r"[^\W_]+$")


def links_meet(raw):
    """The pairs of words that end one link and begin the next, to another address, with nothing between."""
    try:
        s = raw.decode(CHARSET.search(raw[:4096])[1].decode(), "replace")
    except (TypeError, LookupError):
        s = raw.decode("utf-8", "replace")
    segments, pos, link = [], 0, None  # texts, each with the address of its link
    for m in SKIP_TAG.finditer(s):
        if m.start() > pos:
            segments.append((html.unescape(s[pos : m.start()]), link))
        pos = m.end()
        if m[3] and m[3].lower() == "a":
            h = None if m[2] else HREF.search(m[4])
            link = (h[1] or h[2] or h[3] or "").strip() or None if h else None
    joined = []  # the texts of one link that follow each other are one
    for t, h in segments:
        if joined and joined[-1][1] == h:
            joined[-1][0] += t
        else:
            joined.append([t, h])
    pairs = set()
    for (a, x), (b, y) in zip(joined, joined[1:]):
        if x and y and (p := LAST.search(a[-200:])) and (q := FIRST.match(b)):
            pairs.add((p[0].casefold(), q[0].casefold()))
    return pairs


def apart(tokens, want, pairs):
    """The words of want that these tokens give as the words of links that meet, how often, and those words."""
    found, used = collections.Counter(), set()
    if not pairs:
        return found, used
    longest = max(map(len, want), default=0)
    for i in range(len(tokens) - 1):
        x, j = tokens[i], i + 1
        while j < len(tokens) and (tokens[j - 1], tokens[j]) in pairs and len(x) + len(tokens[j]) <= longest:
            x += tokens[j]
            j += 1
            if x in want:
                found[x] += 1
                used.update(tokens[i:j])
    return found, used


def words(path):
    return collections.Counter(tokens(path))


def tokens(path):
    try:
        with open(path, encoding="utf-8", errors="replace") as f:
            s = f.read()
    except FileNotFoundError:
        return []
    s = SUPER.sub("", DIVIDED.sub("", s))  # m<sup>2</sup> is the m2 of a tool that marks nothing
    s = ESCAPE.sub(lambda m: m[1] or " ", NOT_TEXT.sub(" ", FIELD.sub("", s) if "/eml/" in path else s)).replace("*", "").replace("\xad", "")
    return [w.casefold() for w in WORD.findall(s)]


def agreed(others):
    """What at least two of these give, as often as the second most does."""
    c = collections.defaultdict(list)
    for o in others:
        for w, n in o.items():
            c[w].append(n)
    return {w: sorted(n)[-2] for w, n in c.items() if len(n) > 1}


def witnesses(fmt, t, got):
    """What each engine but that of t gives: a word as often as the tool of it that gives most."""
    by = {}
    for o, g in got.items():
        if engine(fmt, o) != engine(fmt, t):
            by[engine(fmt, o)] = by.get(engine(fmt, o), collections.Counter()) | g
    return list(by.values())


def one(a):
    base, tools, name, ref = a
    fmt = os.path.basename(base)
    said = {t: tokens(f"{base}/{t}/{name}") for t in tools}
    got = {t: collections.Counter(x) for t, x in said.items()}
    browser = words(f"{ref}/{name}") if ref else None
    nums = {t: numbers(f"{base}/{t}/{name}") for t in tools}
    stated, pairs = set(), set()
    if ref:
        with open(f"{SET}/html/{name[:-4]}", "rb") as f:
            raw = f.read()
        src, pairs = html.unescape(raw.decode("utf-8", "replace")), links_meet(raw)
        stated = {w.casefold() for m in STATED.finditer(src) for w in WORD.findall(m[1] or m[2] or m[3] or "")}
    out = {}
    for t in tools:
        want, g = browser if ref else agreed(witnesses(fmt, t, got)), got[t]
        w = {x: n for x, n in want.items() if not x.isdigit()}
        by = {}
        for o in tools:
            if engine(fmt, o) != engine(fmt, t):
                by.setdefault(engine(fmt, o), set()).update(v for v, _ in nums[o])
        d = [v for v, n in collections.Counter(v for s in by.values() for v in s).items() if n > 1]
        if len(w) < 20:
            continue
        found, used = apart(said[t], {x for x, n in w.items() if g[x] < n}, pairs)
        r = {"words": sum(x in g or x in found for x in w) / len(w), "counted": sum(min(g[x] + found[x], n) for x, n in w.items()) / sum(w.values()), "nothing": int(not g)}
        if len(d) >= 5:
            r["exact"], r["shown"] = 1 - len(inexact(d, nums[t])) / len(d), 1 - len(lacking(d, nums[t])) / len(d)
        if ref:
            mine = [x for x in g if not x.isdigit() and (x in browser or x not in stated and x not in used)]
            p = sum(x in browser for x in mine) / len(mine) if mine else 0.0
            r["precision"], r["f1"] = p, 2 * p * r["words"] / (p + r["words"]) if p + r["words"] else 0.0
        out[t] = r
    return out


def main():
    texts, dest, browser = sys.argv[1], sys.argv[2], sys.argv[3] if len(sys.argv) > 3 else None
    res = {}
    for fmt in sorted(os.listdir(texts)):
        base, ref = f"{texts}/{fmt}", browser if fmt == "html" else None
        tools = sorted(os.listdir(base))
        if not ref and len({engine(fmt, t) for t in tools}) < 3:
            continue
        names = sorted(os.listdir(ref) if ref else {n for t in tools for n in os.listdir(f"{base}/{t}")})
        s = collections.defaultdict(lambda: collections.defaultdict(list))
        with ProcessPoolExecutor(8) as ex:
            for r in ex.map(one, [(base, tools, n, ref) for n in names], chunksize=8):
                for t, m in r.items():
                    for k, v in m.items():
                        s[t][k].append(v)
        res[fmt] = {t: {k: sum(v) if k == "nothing" else sum(v) / len(v) for k, v in m.items()} | {"files": len(m["words"]), "under_half": sum(x < 0.5 for x in m["words"])} for t, m in s.items()}
        for t, m in sorted(res[fmt].items(), key=lambda x: -x[1]["words"]):
            print(f"{fmt:5} {t:13} files {m['files']:4}", " ".join(f"{k} {100 * m[k]:5.1f}" for k in ("words", "counted", "exact", "shown", "precision", "f1") if k in m), f" nothing {m['nothing']} under half {m['under_half']}", flush=True)
    with open(dest, "w") as f:
        json.dump(res, f, indent=1)


if __name__ == "__main__":
    main()
