# Copyright 2025-2026 Andrew O'Shei
# SPDX-License-Identifier: Apache-2.0

"""Compare go-fast with other tools: every format, every tool, one way.

    python -I bench.py LISTS OUT [--runs 5] [--workers 1,24] [--only FORMAT,...] [--tools TOOL,...] [--texts] [--trial]

LISTS has a list of files for each format (docx.list, pdf.list ...). For each
run the formats, the tools and the files are put in an order of their own
(the seed is the run's number), and each tool reads the whole format in one
command (pytools.py or gofast-worker). Measured from outside: the wall time,
the processor time, and the peak of the resident memory of the command and
all it starts, sampled every 20 ms. A run waits for a quiet machine, and is made
again, up to 5 times, if others used more than 5 % of its processor time and
more than 2 s. OUT/runs.jsonl has a line for each run and names no file. A run
that is in it is not made again, so the program can be stopped and started.
--texts keeps the texts, in one more run of each tool that is not timed.
--trial does not wait for quiet. A tool whose first run takes over 10 minutes has 3 runs.
"""
import argparse, collections, json, os, random, subprocess, sys, threading, time
import psutil

HERE = os.path.dirname(os.path.abspath(__file__))
ENV = os.environ.get("BENCH_ENV", os.path.expanduser("~/Documents/go-fast-libraries/bench-env"))
PDF, OFFICE, TEXT, RAG = (f"{ENV}/{e}/bin/python" for e in (".venv", ".venv-ooxml", ".venv-text", ".venv-rag"))

# The tools of each format and the environment that has each.
TOOLS = {
    "docx": {"python_docx": OFFICE, "docx2txt": OFFICE, "markitdown": OFFICE, "kreuzberg": TEXT, "pandoc": TEXT},
    "xlsx": {"openpyxl": OFFICE, "calamine": OFFICE, "markitdown": OFFICE, "kreuzberg": TEXT},
    "pptx": {"python_pptx": OFFICE, "markitdown": OFFICE, "kreuzberg": TEXT},
    "doc": {"kreuzberg": TEXT},
    "xls": {"xlrd": OFFICE, "calamine": OFFICE, "kreuzberg": TEXT},
    "ppt": {"kreuzberg": TEXT},
    "odt": {"odfpy": TEXT, "pandoc": TEXT, "kreuzberg": TEXT},
    "ods": {"calamine": OFFICE, "kreuzberg": TEXT, "odfpy": TEXT},
    "odp": {"odfpy": TEXT},  # kreuzberg 4.10 does not read it
    "rtf": {"striprtf": TEXT, "pandoc": TEXT, "kreuzberg": TEXT},
    "pdf": {"pymupdf": PDF, "pypdfium2": PDF, "pypdf": PDF, "pdfplumber": PDF, "pdftotext": PDF, "kreuzberg": TEXT, "markitdown": RAG, "pymupdf4llm": RAG},
    "html": {"selectolax": TEXT, "bs4_lxml": TEXT, "resiliparse": TEXT, "html2text": TEXT, "inscriptis": TEXT, "markitdown": TEXT, "kreuzberg": TEXT, "pandoc": TEXT},
    "epub": {"ebooklib": TEXT, "markitdown": TEXT, "pandoc": TEXT, "kreuzberg": TEXT},
    "eml": {"stdlib_email": TEXT, "mail_parser": TEXT, "kreuzberg": TEXT},
    "xml": {"lxml_text": TEXT, "kreuzberg": TEXT},
}


# What go-fast is asked for: see gogofast/main.go.
GOFAST = {"go-fast": "markdown", "go-fast-text": "text", "go-fast-all": "all", "go-fast-visible": "visible"}
# Web pages only: what the page itself marks hidden is left out, as a browser does.
HTML_ONLY = {"go-fast-visible"}

# A process that holds more is ended, and the file it had is a failure; so is
# the largest one where all together hold more than the second.
PROCESS_MAX, ALL_MAX = 4 << 30, 32 << 30

# Too slow for one worker: measured with as many as there are threads only.
MANY_ONLY = {"pymupdf4llm"}


def command(tool, python, lst, out, workers, texts):
    c = [f"{HERE}/gofast-worker", GOFAST[tool]] if tool in GOFAST else [python, "-I", f"{HERE}/pytools.py", tool]
    return c + [lst, out, str(workers)] + ([texts] if texts else [])


def busy():
    with open("/proc/stat") as f:
        v = [int(x) for x in f.readline().split()[1:9]]
    return (sum(v) - v[3] - v[4]) / os.sysconf("SC_CLK_TCK")


def quiet():
    """Waits until less than 5 % of the machine is busy; the busy cores then."""
    for _ in range(1200):
        b = busy()
        time.sleep(3)
        rate = (busy() - b) / 3
        if rate < 0.05 * os.cpu_count():
            return rate
    sys.exit("the machine did not become quiet within an hour")


def measure(cmd, trial):
    env = dict(os.environ, OMP_NUM_THREADS="1", OPENBLAS_NUM_THREADS="1", MKL_NUM_THREADS="1", RAYON_NUM_THREADS="1", TOKIO_WORKER_THREADS="1")
    for attempt in range(1 if trial else 5):
        rate = 0.0 if trial else quiet()
        b0, own0, t0 = busy(), time.process_time(), time.perf_counter()
        p = subprocess.Popen(cmd, env=env, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE, text=True)
        peak, done, err, ended = 0, threading.Event(), [], []

        def sample():
            nonlocal peak
            try:
                me = psutil.Process(p.pid)
                while True:
                    rss, most, big = 0, 0, None
                    for q in me.children(recursive=True):
                        try:
                            n = q.memory_info().rss
                            rss += n
                            if n > most:
                                most, big = n, q
                        except psutil.Error:
                            pass
                    rss += me.memory_info().rss
                    if big and (most > PROCESS_MAX or rss > ALL_MAX):
                        try:
                            big.kill()  # the file it had is a failure
                            ended.append(most)
                        except psutil.Error:
                            pass
                    peak = max(peak, rss)
                    if done.wait(0.02):
                        break
            except psutil.Error:
                pass
        reader = threading.Thread(target=lambda: err.append(collections.deque(p.stderr, 3)))
        sampler = threading.Thread(target=sample)
        reader.start(), sampler.start()
        _, status, use = os.wait4(p.pid, 0)
        wall = time.perf_counter() - t0
        done.set()
        sampler.join(), reader.join()
        p.returncode = os.waitstatus_to_exitcode(status)
        cpu = use.ru_utime + use.ru_stime
        others = max(0.0, busy() - b0 - cpu - (time.process_time() - own0) - rate * wall)
        m = {"rc": p.returncode, "wall_s": wall, "cpu_s": cpu, "peak_mb": max(peak, use.ru_maxrss * 1024) / 1e6, "others_cpu_s": others, "attempt": attempt + 1, "ended_for_memory": len(ended)}
        if p.returncode:
            m["stderr"] = "".join(err[0])[-300:]
            return m
        if others <= 2 or others <= 0.05 * cpu:
            return m
    return m | {"disturbed": not trial}


def main():
    a = argparse.ArgumentParser()
    a.add_argument("lists"), a.add_argument("out")
    a.add_argument("--runs", type=int, default=5), a.add_argument("--workers", default="1,24")
    a.add_argument("--only"), a.add_argument("--tools"), a.add_argument("--texts", action="store_true"), a.add_argument("--trial", action="store_true")
    a = a.parse_args()
    os.makedirs(a.out, exist_ok=True)
    log = os.path.join(a.out, "runs.jsonl")
    done, slow = set(), set()
    if os.path.exists(log):
        with open(log) as f:
            for r in map(json.loads, f):
                done.add((r["format"], r["tool"], r["workers"], r["run"]))
                if r["wall_s"] > 600:
                    slow.add((r["format"], r["tool"], r["workers"]))
    formats = [f for f in TOOLS if os.path.exists(f"{a.lists}/{f}.list") and (not a.only or f in a.only.split(","))]
    for run in ([0] if a.texts else []) + list(range(1, a.runs + 1)):  # run 0 keeps the texts
        jobs = [(f, t, w) for f in formats for t in [*GOFAST, *TOOLS[f]] if (run or t != "go-fast-all") and (f == "html" or t not in HTML_ONLY) and (not a.tools or t in a.tools.split(","))
                for w in ([os.cpu_count()] if run == 0 else map(int, a.workers.split(","))) if w > 1 or t not in MANY_ONLY]
        random.Random(run).shuffle(jobs)
        for f, t, w in jobs:
            if (f, t, w, run) in done or run > 3 and (f, t, w) in slow:
                continue
            with open(f"{a.lists}/{f}.list", encoding="utf-8") as r:
                files = [l for l in r.read().splitlines() if l]
            random.Random(run).shuffle(files)
            work = os.path.join(a.out, "work")
            os.makedirs(work, exist_ok=True)
            with open(f"{work}/list", "w", encoding="utf-8") as o:
                o.write("\n".join(files) + "\n")
            for n in ("results.jsonl", "run.json"):
                if os.path.exists(f"{work}/{n}"):
                    os.remove(f"{work}/{n}")
            texts = os.path.join(a.out, "texts", f, t) if run == 0 else None
            m = measure(command(t, TOOLS[f].get(t), f"{work}/list", work, w, texts), a.trial or run == 0)
            line = {"format": f, "tool": t, "workers": w, "run": run, "files": len(files)} | m
            if m["rc"] == 0:
                with open(f"{work}/run.json") as r:
                    line["read_s"] = json.load(r)["read_s"]
                with open(f"{work}/results.jsonl") as r:
                    res = [json.loads(l) for l in r]
                line["failed"] = dict(collections.Counter("timeout" if x["err"] == "timeout" else "crash" if x["err"] == "crash" else "error" for x in res if x["err"]))
                line["no_text"] = sum(not x["err"] and x["blank"] for x in res)
                line["chars"] = sum(x["chars"] for x in res)
                line["slowest_s"] = max(x["s"] for x in res)
            if m["wall_s"] > 600:
                slow.add((f, t, w))
            with open(log, "a") as o:
                o.write(json.dumps(line) + "\n")
            print(f"{run} {f:5} {t:13} {w:2}  {m['wall_s']:8.2f} s  {m['peak_mb']:7.0f} MB ", line.get("failed", m.get("stderr", "")), line.get("no_text", ""), flush=True)


if __name__ == "__main__":
    main()
