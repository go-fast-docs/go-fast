# Copyright 2025-2026 Andrew O'Shei
# SPDX-License-Identifier: Apache-2.0

"""Write the tables of a round as Markdown (RULES.md, "Published").

    python -I report.py ROUND_DIR > REPORT.md

ROUND_DIR has texts/, score-*.json (score.py), novote-*.log (d/novote.py), runs.jsonl
(bench.py) and others.jsonl, the runs of the tools whose texts were made earlier.
"""
import glob, json, os, re, statistics, sys
from concurrent.futures import ProcessPoolExecutor
D = sys.argv[1]
NAMES = {"go-fast-text": "go-fast, text", "go-fast": "go-fast, Markdown", "go-fast-all": "go-fast, everything with picture data", "go-fast-visible": "go-fast, Markdown without what the page hides"}
MARKS = {"headings": re.compile(r"^#{1,6} \S", re.M), "tables": re.compile(r"^\|? ?:?-{3,}:? ?\|", re.M), "links": re.compile(r"(?<!!)\[(?:[^\[\]\n]|!\[[^\]\n]*\]\([^)\n]*\))+\]\([^)\s]")}


def marks(a):
    f, t, n = a
    with open(f"{D}/texts/{f}/{t}/{n}", encoding="utf-8", errors="replace") as r:
        s = r.read()
    return f, t, {k: bool(p.search(s)) for k, p in MARKS.items()}


def main():
    score, novote, runs = {}, {}, {}
    for p in sorted(glob.glob(f"{D}/score-*.json")):  # a later part ("x") replaces an earlier one
        with open(p) as r:
            score.update(json.load(r))
    for p in glob.glob(f"{D}/novote-*.log"):
        with open(p) as r:
            for l in r:
                if m := re.match(r"(\w+) +(\S+) +files +\d+ words +([\d.]+) exact +([\d.]+)", l):
                    novote[m[1], m[2]] = m[3], m[4]
    if os.path.exists(f"{D}/stored-ods.log"):  # the values the files store: RULES.md
        with open(f"{D}/stored-ods.log") as r:
            for l in r:
                m = re.match(r"ods stored values (\S+) files \d+ exact ([\d.]+)", l)
                score["ods"][m[1]]["exact"] = float(m[2]) / 100
    for p in (f"{D}/others.jsonl", f"{D}/runs.jsonl", f"{D}/timed/runs.jsonl"):
        if os.path.exists(p):
            with open(p) as r:
                for x in map(json.loads, r):
                    if x["workers"] == 24 and x["rc"] == 0 and (x["tool"] == "go-fast-all" or x["run"] == 0):
                        if p.endswith("others.jsonl") and x["tool"] in NAMES:
                            continue
                        runs.setdefault((x["format"], x["tool"]), []).append(x)
    formats = sorted(os.listdir(f"{D}/texts"))
    jobs = [(f, t, n) for f in formats for t in os.listdir(f"{D}/texts/{f}") for n in os.listdir(f"{D}/texts/{f}/{t}")]
    has = {}
    with ProcessPoolExecutor(8) as ex:
        for f, t, m in ex.map(marks, jobs, chunksize=200):
            c = has.setdefault((f, t), {"n": 0, **{k: 0 for k in MARKS}})
            c["n"] += 1
            for k in MARKS:
                c[k] += m[k]
    pct = lambda m, k: f"{100 * m[k]:.1f}" if k in m else "–"
    with open(f"{os.path.dirname(os.path.abspath(__file__))}/report-head.md") as r:
        print(r.read().rstrip())
    for f in formats:
        tools = {t for g, t in runs if g == f} | set(score.get(f, {}))
        s = score.get(f, {})
        order = sorted(tools, key=lambda t: (t not in NAMES, list(NAMES).index(t) if t in NAMES else 0, -s.get(t, {}).get("words", 0), t))
        nv, web = any(k[0] == f for k in novote), f == "html"
        head = ["tool", "words"] + (["words, no vote for go-fast"] if nv else []) + (["precision"] if web else []) + ["numbers, exact"] + (["exact, no vote"] if nv else []) + ["numbers, as shown", "headings", "tables", "links", "seconds", "peak MB", "failed"]
        n = next(x[0]["files"] for k, x in runs.items() if k[0] == f)
        print(f"\n## {f}, {n} files\n\n| " + " | ".join(head) + " |\n|" + "---|" * len(head))
        for t in order:
            m, h, r = s.get(t, {}), has.get((f, t)), runs.get((f, t), [])
            v = novote.get((f, t), ("–", "–"))
            row = [NAMES.get(t, t), pct(m, "words")] + ([v[0]] if nv else []) + ([pct(m, "precision")] if web else []) + [pct(m, "exact")] + ([v[1]] if nv else []) + [pct(m, "shown")]
            row += [str(h[k]) if h else "in JSON" for k in MARKS]
            row += [f"{statistics.median(x['read_s'] for x in r):.2f}", f"{max(x['peak_mb'] for x in r):.0f}", str(sum(r[0]["failed"].values()))] if r else ["–"] * 3
            print("| " + " | ".join(row) + " |")


if __name__ == "__main__":
    main()
