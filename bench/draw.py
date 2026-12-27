# Copyright 2025-2026 Andrew O'Shei
# SPDX-License-Identifier: Apache-2.0

"""Draw the files of the comparison from Common Crawl (RULES.md).

    python -I draw.py find INDEXDIR            the rows of each format, from all parts of the index
    python -I draw.py fetch INDEXDIR SET KNOWN [MANIFEST...]  the files, SET/<format>/<number>.<format>

CRAWL and SEED are in the environment. KNOWN has a SHA-256 in each line: files we
have already are left out, and so are addresses in the manifests named after it. SET has
manifest.tsv (file, SHA-256, size, URL, archive, offset, length), a list for each
format, and counts.json. Nothing is printed but counts.
"""
import collections, concurrent.futures as cf, glob, gzip, hashlib, io, json, os, random, sys, time, urllib.request
# Round 1 was CC-MAIN-2026-47 with the seed 20261222.
CRAWL, SEED, PER_HOST = os.environ["CRAWL"], int(os.environ["SEED"]), 5
BASE = "https://data.commoncrawl.org/"
OOXML, ODF = "application/vnd.openxmlformats-officedocument.", "application/vnd.oasis.opendocument."
WANT = {"docx": 500, "xlsx": 500, "pptx": 300, "doc": 500, "xls": 300, "ppt": 200, "odt": 300, "ods": 200, "odp": 100, "rtf": 500,
        "pdf": 1000, "html": 3000, "epub": 200, "xml": 1000, "eml": 300}
KIND = {OOXML + "wordprocessingml.document": "docx", OOXML + "spreadsheetml.sheet": "xlsx", OOXML + "presentationml.presentation": "pptx",
        "application/msword": "doc", "application/vnd.ms-excel": "xls", "application/vnd.ms-powerpoint": "ppt",
        ODF + "text": "odt", ODF + "spreadsheet": "ods", ODF + "presentation": "odp", "application/rtf": "rtf", "text/rtf": "rtf",
        "application/pdf": "pdf", "text/html": "html", "application/xhtml+xml": "html", "application/epub+zip": "epub",
        "application/xml": "xml", "application/rss+xml": "xml", "application/atom+xml": "xml", "message/rfc822": "eml"}
# Of the kinds the crawl has most of, every nth record, by its place in its archive.
EVERY = {"text/html": 20011, "application/xhtml+xml": 20011, "application/pdf": 101, "application/xml": 11, "application/rss+xml": 11, "application/atom+xml": 11}


def is_kind(kind, b):
    if kind in ("docx", "xlsx", "pptx", "odt", "ods", "odp", "epub"):
        return b[:4] == b"PK\x03\x04"
    if kind in ("doc", "xls", "ppt"):
        return b[:8] == b"\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1"
    if kind == "rtf":
        return b[:5] == b"{\\rtf"
    if kind == "pdf":
        return b"%PDF-" in b[:1024]
    if kind == "xml":
        return b.lstrip(b"\xef\xbb\xbf\xff\xfe \t\r\n\0")[:1] == b"<"
    return bool(b.strip())


def get(url, **headers):
    for attempt in range(6):
        try:
            with urllib.request.urlopen(urllib.request.Request(url, headers=headers), timeout=90) as r:
                return r.read()
        except Exception:
            time.sleep(10 * (attempt + 1))
    return None


def find(out):
    import polars as pl
    os.makedirs(out, exist_ok=True)
    parts = [l for l in gzip.decompress(get(f"{BASE}crawl-data/{CRAWL}/cc-index-table.paths.gz")).decode().split() if "subset=warc" in l]
    kind = pl.col("content_mime_detected")
    some = pl.any_horizontal([(kind == m) & (pl.col("warc_record_offset") % EVERY.get(m, 1) == 0) for m in KIND])
    for p in parts:
        dest = f"{out}/{p.rsplit('/', 1)[1][:10]}.tsv"
        if os.path.exists(dest):
            continue
        for attempt in range(6):
            try:
                d = (pl.scan_parquet(BASE + p).filter((pl.col("fetch_status") == 200) & pl.col("content_truncated").is_null() & some)
                     .select("url", "content_mime_detected", "warc_filename", "warc_record_offset", "warc_record_length").collect())
                break
            except Exception:
                time.sleep(20 * (attempt + 1))
        else:
            sys.exit("the index does not answer")
        d.write_csv(dest + ".tmp", separator="\t")
        os.rename(dest + ".tmp", dest)


def fetch(index, out, known, *drawn):
    from warcio.archiveiterator import ArchiveIterator
    import csv
    with open(known) as f:
        seen = set(f.read().split())
    have = len(seen)
    before = set()  # the addresses of earlier rounds: a page may differ in a byte and be the same page
    for m in drawn:
        with open(m, encoding="utf-8") as f:
            for l in f:
                before.add(l.split("\t")[3])
    rows = collections.defaultdict(list)
    for p in sorted(glob.glob(index + "/*.tsv")):
        with open(p, encoding="utf-8", newline="") as f:
            for r in csv.DictReader(f, delimiter="\t"):
                rows[KIND[r["content_mime_detected"]]].append(r)
    count = {}

    def body(r):
        o, n = int(r["warc_record_offset"]), int(r["warc_record_length"])
        b = get(BASE + r["warc_filename"], Range=f"bytes={o}-{o + n - 1}")
        for rec in ArchiveIterator(io.BytesIO(b or b"")):
            if rec.rec_type == "response":
                return rec.content_stream().read()

    os.makedirs(out, exist_ok=True)
    with open(f"{out}/manifest.tsv", "w", encoding="utf-8") as man, cf.ThreadPoolExecutor(6) as ex:
        for k, (kind, want) in enumerate(WANT.items()):
            os.makedirs(f"{out}/{kind}", exist_ok=True)
            rs, hosts, c, files = rows[kind], collections.Counter(), collections.Counter(found=len(rows[kind])), []
            random.Random(SEED + k).shuffle(rs)
            todo = []
            for r in rs:
                if r["url"] in before:
                    c["address drawn before"] += 1
                    continue
                h = r["url"].split("/")[2]
                hosts[h] += 1
                if hosts[h] <= PER_HOST:
                    todo.append(r)
            c["after the limit of a host"] = len(todo)
            at = 0
            while len(files) < want and at < len(todo):  # in the order drawn, whatever comes first
                batch = todo[at:at + min(60, want - len(files))]
                at += len(batch)
                for r, b in zip(batch, ex.map(body, batch)):
                    if b is None:
                        c["not fetched"] += 1
                        continue
                    h = hashlib.sha256(b).hexdigest()
                    if h in seen:
                        c["had already"] += 1
                    elif not is_kind(kind, b):
                        c["not of the format"] += 1
                    else:
                        name = f"{kind}/{len(files) + 1:05}.{kind}"
                        with open(f"{out}/{name}", "wb") as w:
                            w.write(b)
                        files.append(os.path.abspath(f"{out}/{name}"))
                        c["bytes"] += len(b)
                        man.write("\t".join([name, h, str(len(b)), r["url"], r["warc_filename"], r["warc_record_offset"], r["warc_record_length"]]) + "\n")
                    seen.add(h)
            with open(f"{out}/{kind}.list", "w") as w:
                w.write("\n".join(files) + "\n")
            count[kind] = dict(c, files=len(files))
            print(kind, count[kind], flush=True)
    with open(f"{out}/counts.json", "w") as w:
        json.dump({"crawl": CRAWL, "seed": SEED, "known": have, "formats": count}, w, indent=1)


if __name__ == "__main__":
    {"find": find, "fetch": fetch}[sys.argv[1]](*sys.argv[2:])
