# go-fast beside other tools

Two rounds of one comparison: 8,900 files each, in 15 formats, drawn by script from Common Crawl.

| Round | Crawl | go-fast | What it is |
|---|---|---|---|
| [1](round-1/REPORT.md) | CC-MAIN-2026-47 | v0.13.0 | A learning set: its files were opened, and go-fast was improved on them. Its times are preliminary |
| [2](round-2/REPORT.md) | CC-MAIN-2026-51 | v0.13.1 | The fair test: nobody had opened a file when the figures were made |

[`speed-2026-12-26`](speed-2026-12-26/REPORT.md) has the times and the memory again, with go-fast v0.16.0 ([`speed-2026-12-25`](speed-2026-12-25/REPORT.md): v0.15.0), and what each setting of Go's garbage collector
costs and gives. Its files are those of both rounds, so it says nothing new of the text.

[`RULES.md`](RULES.md) has the rules, with each change to them and its date.

## What is here

| File | What it is |
|---|---|
| `draw.py` | draws the files (round 1 used `round-1/draw.py`) |
| `bench.py`, `pytools.py`, `gogofast` | run the tools: the settings of each other tool are in `pytools.py`, go-fast's in `gogofast/main.go` |
| `gogc.py` | runs go-fast with three settings of Go's garbage collector; it reads the lists from the folders `set` and `set2` beside its own folder |
| `reference_html.py` | the text a browser shows for each web page |
| `score.py`, `novote.py`, `stored.py` | the shares of words and numbers; the same without go-fast's vote; the numbers `.ods` files store |
| `report.py` | writes the tables of a report |
| `versions.txt` | the versions of the tools and of the Python packages they use |
| `round-*/manifest.tsv.gz` | each file: SHA-256, size, address, and its place in the crawl |
| `round-*/runs*.jsonl` | every run: times, memory, failures. Run 0 writes the texts and is not timed |
| `round-*/scores.json`, `no-vote.txt`, `stored-ods.txt` | the scores |
| `round-*/FROZEN.txt` | the SHA-256 of the rules and scripts, written before the files were drawn or run |

The files themselves are not here: they belong to others. The archive, offset and length in the manifest fetch each from
`https://data.commoncrawl.org/`.

## What differs from what was run

- 410 of the 17,800 addresses are left out of the manifests (`left out`): they hold a mail address, or something that may be a key or a
  session. The SHA-256 and the place in the crawl are there. The manifest's own SHA-256 in `round-1/FROZEN.txt` is that of the complete one.
- In `RULES.md` a name is replaced by "the maintainer", so its SHA-256 is not the one in `round-2/FROZEN.txt`. Those of the scripts listed there are,
  but for `score.py`: the rule "links apart" was added to it after round 2 was published, and the web pages of both rounds were scored
  again (`RULES.md`, the last section). The frozen one is in this repository's history, at commit fc1fc8d.
- `novote.py` and `stored.py` take their folders as arguments; they had them written in. They give the same figures.
- `round-1/FROZEN.txt` is of the rules and `draw.py` as they were for round 1.
- For round 2, `report.py` was given only the timed runs with 24 workers, numbered 0, the number it reads; the two last sections of the
  report were added after it.

## Running it again

`score.py` reads the web pages from a folder `set` beside it. `bench.py` finds the Python of the other tools in `BENCH_ENV`, and
the program built from `gogofast` as `gofast-worker` beside it. `python -I bench.py SET OUT --texts --runs 5` runs everything (about six hours on a
12-core Ryzen 9 9900X), and the first lines of each script say how it is called.
