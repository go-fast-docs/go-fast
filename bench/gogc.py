# Copyright 2025-2026 Andrew O'Shei
# SPDX-License-Identifier: Apache-2.0

"""go-fast with GOGC 100, 200 and 400: the files of a library's formats in both rounds, one command, measured as bench.py does.

    python -I gogc.py OUT RUNS [--trial]
"""
import importlib.util, json, os, random, sys
HERE = os.path.dirname(os.path.abspath(__file__))
spec = importlib.util.spec_from_file_location("bench", f"{HERE}/bench.py"); B = importlib.util.module_from_spec(spec); spec.loader.exec_module(B)
LIBS = {"html": ["html"], "rtf": ["rtf"], "odf": ["odt", "ods", "odp"], "email": ["eml"], "ooxml": ["docx", "xlsx", "pptx"], "xml": ["xml"], "msbin": ["doc", "xls", "ppt"], "pdf": ["pdf"]}
out, runs, trial = sys.argv[1], int(sys.argv[2]), "--trial" in sys.argv
os.makedirs(f"{out}/work", exist_ok=True)
log = f"{out}/gogc.jsonl"
done = {(r["lib"], r["gogc"], r["workers"], r["run"]) for r in map(json.loads, open(log))} if os.path.exists(log) else set()
for run in range(1, runs + 1):
    jobs = [(l, g, w) for l in LIBS for g in (100, 200, 400) for w in (1, 24)]
    random.Random(run).shuffle(jobs)
    for l, g, w in jobs:
        if (l, g, w, run) in done:
            continue
        files = [x for s in ("set", "set2") for f in LIBS[l] for x in open(f"{HERE}/../{s}/{f}.list").read().splitlines() if x]
        if trial:
            files = files[::40]
        random.Random(run).shuffle(files)
        open(f"{out}/work/list", "w").write("\n".join(files) + "\n")
        os.environ["GOGC"] = str(g)
        m = B.measure(B.command("go-fast", None, f"{out}/work/list", f"{out}/work", w, None), trial)
        line = {"lib": l, "gogc": g, "workers": w, "run": run, "files": len(files), "bytes": sum(map(os.path.getsize, files))} | m
        open(log, "a").write(json.dumps(line) + "\n")
        print(run, l, g, w, round(m["wall_s"], 2), round(m["peak_mb"]), m["rc"], flush=True)
