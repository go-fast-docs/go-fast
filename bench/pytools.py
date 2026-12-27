# Copyright 2025-2026 Andrew O'Shei
# SPDX-License-Identifier: Apache-2.0

"""Read every file of a list with one Python tool: the worker of bench.py.

    python -I pytools.py TOOL LIST OUTDIR WORKERS [TEXTDIR]

WORKERS processes load the tool, wait for each other, and then take the next
file of the list as they are free. A call that takes over 60 s is ended and is a
timeout; a process that dies is a crash of the file it had, and another
takes its place. OUTDIR/results.jsonl has a line for each file: the seconds
of the call after its bytes are read, the kind of failure or null, the
characters of the text. OUTDIR/run.json has the seconds from the moment all
processes were ready to the last file's end. With TEXTDIR the texts are kept.
"""
import re, io, json, multiprocessing as mp, os, signal, subprocess, sys, time
from multiprocessing.connection import wait

LIMIT = int(os.environ.get("BENCH_LIMIT", "60"))  # another only for the test


def html_text(h):
    from selectolax.lexbor import LexborHTMLParser
    t = LexborHTMLParser(h)
    for n in t.css("script, style, noscript, template"):
        n.decompose()
    return t.body.text(separator="\n") if t.body else ""


def rows(it):
    return "\n".join("\t".join("" if v is None else str(v) for v in r) for r in it)


# Each returns a function of a file's bytes and its extension without a dot.

def python_docx():
    import docx
    def f(b, ext):
        d = docx.Document(io.BytesIO(b))
        out = [p.text for p in d.paragraphs]
        for t in d.tables:
            out += ["\t".join(c.text for c in r.cells) for r in t.rows]
        return "\n".join(out)
    return f


def docx2txt():
    import docx2txt as m
    return lambda b, ext: m.process(io.BytesIO(b))


def openpyxl():
    import openpyxl as m
    def f(b, ext):
        wb = m.load_workbook(io.BytesIO(b), read_only=True, data_only=True)
        try:
            return "\n\n".join(rows(ws.iter_rows(values_only=True)) for ws in wb.worksheets)
        finally:
            wb.close()
    return f


def calamine():
    import python_calamine as m
    def f(b, ext):
        wb = m.load_workbook(io.BytesIO(b))
        return "\n\n".join(rows(wb.get_sheet_by_name(n).to_python()) for n in wb.sheet_names)
    return f


def xlrd():
    import xlrd as m
    def f(b, ext):
        wb = m.open_workbook(file_contents=b, logfile=io.StringIO(), on_demand=True)
        return "\n\n".join(rows(s.row_values(r) for r in range(s.nrows)) for s in wb.sheets())
    return f


def python_pptx():
    import pptx
    def f(b, ext):
        out = []
        for slide in pptx.Presentation(io.BytesIO(b)).slides:
            for s in slide.shapes:
                if s.has_text_frame:
                    out.append(s.text_frame.text)
                if getattr(s, "has_table", False) and s.has_table:
                    out += ["\t".join(c.text for c in r.cells) for r in s.table.rows]
        return "\n".join(out)
    return f


def markitdown():
    # Its file-type model starts a thread for each core in every process:
    # held to one, as the worker of every other tool is.
    import onnxruntime as rt
    session = rt.InferenceSession
    def one_thread(*a, **k):
        so = k.get("sess_options") or rt.SessionOptions()
        so.intra_op_num_threads = so.inter_op_num_threads = 1
        k["sess_options"] = so
        return session(*a, **k)
    rt.InferenceSession = one_thread
    from markitdown import MarkItDown, StreamInfo
    md = MarkItDown(enable_plugins=False)
    return lambda b, ext: md.convert_stream(io.BytesIO(b), stream_info=StreamInfo(extension="." + ext)).text_content


MIME = {"eml": "message/rfc822", "rtf": "application/rtf", "html": "text/html", "xml": "application/xml", "epub": "application/epub+zip",
        "odt": "application/vnd.oasis.opendocument.text", "ods": "application/vnd.oasis.opendocument.spreadsheet",
        "odp": "application/vnd.oasis.opendocument.presentation",
        "docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
        "xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
        "pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
        "doc": "application/msword", "xls": "application/vnd.ms-excel", "ppt": "application/vnd.ms-powerpoint", "pdf": "application/pdf"}


def kreuzberg():
    from kreuzberg import extract_bytes_sync
    return lambda b, ext: extract_bytes_sync(b, mime_type=MIME[ext]).content


def pandoc():
    # One process a file, as its Python packages run it.
    def f(b, ext):
        r = subprocess.run(["pandoc", "-f", {"xml": "docbook"}.get(ext, ext), "-t", "plain", "--wrap=none"], input=b, capture_output=True, timeout=LIMIT)
        if r.returncode:
            raise MemoryError if r.returncode == -signal.SIGKILL else RuntimeError("pandoc")
        return r.stdout.decode("utf-8", "replace")
    return f


def pdftotext():
    def f(b, ext):
        r = subprocess.run(["pdftotext", "-", "-"], input=b, capture_output=True, timeout=LIMIT)
        if r.returncode:
            raise RuntimeError("pdftotext")
        return r.stdout.decode("utf-8", "replace")
    return f


def pymupdf():
    import pymupdf as m
    m.TOOLS.mupdf_display_errors(False)
    def f(b, ext):
        with m.open(stream=b, filetype=ext) as d:
            return "\n".join(p.get_text() for p in d)
    return f


def pymupdf4llm():
    import pymupdf, pymupdf4llm as m
    pymupdf.TOOLS.mupdf_display_errors(False)
    def f(b, ext):
        with pymupdf.open(stream=b, filetype=ext) as d:
            return m.to_markdown(d, show_progress=False)
    return f


def pypdfium2():
    import pypdfium2 as m
    def f(b, ext):
        d = m.PdfDocument(b)
        try:
            return "\n".join(p.get_textpage().get_text_range() for p in d)
        finally:
            d.close()
    return f


def pypdf():
    import logging, pypdf as m
    logging.disable(logging.CRITICAL)
    return lambda b, ext: "\n".join(p.extract_text() for p in m.PdfReader(io.BytesIO(b)).pages)


def pdfplumber():
    import logging, pdfplumber as m
    logging.disable(logging.CRITICAL)
    def f(b, ext):
        with m.open(io.BytesIO(b)) as d:
            out = []
            for p in d.pages:
                out.append(p.extract_text() or "")
                p.close()
            return "\n".join(out)
    return f


def bs4_lxml():
    from bs4 import BeautifulSoup
    def f(b, ext):
        s = BeautifulSoup(b, "lxml")
        for t in s(["script", "style", "noscript", "template"]):
            t.decompose()
        return s.get_text("\n")
    return f


def selectolax():
    return lambda b, ext: html_text(b)


def html2text():
    import html2text as m
    from bs4 import UnicodeDammit
    def f(b, ext):
        h = m.HTML2Text()
        h.body_width = 0
        return h.handle(UnicodeDammit(b, is_html=True).unicode_markup or "")
    return f


def inscriptis():
    from inscriptis import get_text
    from bs4 import UnicodeDammit
    return lambda b, ext: get_text(UnicodeDammit(b, is_html=True).unicode_markup or "")


def resiliparse():
    from resiliparse.extract.html2text import extract_plain_text
    from resiliparse.parse.html import HTMLTree
    from resiliparse.parse.encoding import detect_encoding, bytes_to_str
    return lambda b, ext: extract_plain_text(HTMLTree.parse(bytes_to_str(b, detect_encoding(b))), main_content=False)


def striprtf():
    from striprtf.striprtf import rtf_to_text
    def f(b, ext):
        # It takes text: the file's bytes are in the code page the file names.
        m = re.search(rb"\\ansicpg(\d+)", b[:4096])
        try:
            s = b.decode(f"cp{m[1].decode()}" if m else "cp1252", errors="replace")
        except LookupError:
            s = b.decode("latin-1")
        return rtf_to_text(s, errors="ignore")
    return f


def odfpy():
    from odf import opendocument, teletype, text
    def f(b, ext):
        d = opendocument.load(io.BytesIO(b))
        return "\n".join(teletype.extractText(e) for tag in (text.H, text.P) for e in d.getElementsByType(tag))
    return f


def ebooklib():
    from ebooklib import epub, ITEM_DOCUMENT
    return lambda b, ext: "\n".join(html_text(i.get_content()) for i in epub.read_epub(io.BytesIO(b)).get_items_of_type(ITEM_DOCUMENT))


def lxml_text():
    from lxml import etree
    return lambda b, ext: "\n".join(etree.fromstring(b, etree.XMLParser(resolve_entities=False, no_network=True)).itertext())


def stdlib_email():
    import email, email.policy
    def f(b, ext):
        m = email.message_from_bytes(b, policy=email.policy.default)
        out = [f"{h}: {m[h]}" for h in ("subject", "from", "to", "cc", "date") if m[h]]
        body = m.get_body(preferencelist=("plain", "html"))
        if body is not None:
            c = body.get_content()
            out.append(html_text(c) if body.get_content_type() == "text/html" else c)
        return "\n".join(out)
    return f


def mail_parser():
    import mailparser
    def f(b, ext):
        m = mailparser.parse_from_bytes(b)
        return "\n".join([m.subject or "", str(m.from_ or ""), str(m.to or ""), str(m.date or "")] + (m.text_plain or [html_text(h) for h in m.text_html]))
    return f


def selftest():
    # Does what the file says: for the test of this program.
    def f(b, ext):
        w = b.decode().strip()
        if w == "error":
            raise ValueError("as asked")
        if w == "crash":
            os._exit(3)
        if w == "memory":
            keep = []
            while True:
                keep.append(bytearray(os.urandom(1 << 20)) * 64)
                time.sleep(0.01)
        if w == "sleep":
            time.sleep(1000)
        if w == "deaf":  # as code that never comes back to Python
            signal.pthread_sigmask(signal.SIG_BLOCK, [signal.SIGALRM])
            time.sleep(1000)
        return w
    return f


class Timeout(BaseException):  # no "except Exception" of a tool keeps it
    pass


def alarm(*_):
    raise Timeout()


def worker(tool, files, textdir, conn):
    signal.signal(signal.SIGALRM, alarm)
    f = globals()[tool]()
    conn.send(None)
    while (i := conn.recv()) is not None:
        path = files[i]
        ext = os.path.splitext(path)[1][1:].lower()
        with open(path, "rb") as r:
            b = r.read()
        t0 = time.perf_counter()
        text, err = "", None
        signal.alarm(LIMIT)
        try:
            text = f(b, ext) or ""
        except (Timeout, subprocess.TimeoutExpired):
            err = "timeout"
        except KeyboardInterrupt:
            raise
        except BaseException as e:
            err = type(e).__name__
        finally:
            signal.alarm(0)
        s = time.perf_counter() - t0
        if textdir and err is None:
            with open(os.path.join(textdir, os.path.basename(path) + ".txt"), "w", encoding="utf-8", errors="replace") as w:
                w.write(text)
        conn.send({"i": i, "s": s, "err": err, "chars": len(text), "blank": not text.strip()})


def main():
    tool, out, n = sys.argv[1], sys.argv[3], int(sys.argv[4])
    textdir = sys.argv[5] if len(sys.argv) > 5 else None
    with open(sys.argv[2], encoding="utf-8") as r:
        files = [l for l in r.read().splitlines() if l]
    os.makedirs(out, exist_ok=True)
    if textdir:
        os.makedirs(textdir, exist_ok=True)
    ctx = mp.get_context("spawn")

    def start():
        here, there = ctx.Pipe()
        p = ctx.Process(target=worker, args=(tool, files, textdir, there), daemon=False)
        p.start()
        there.close()
        return {"p": p, "c": here, "i": None, "t": 0.0, "ready": False}

    ws = [start() for _ in range(min(n, max(len(files), 1)))]
    for w in ws:
        try:
            w["c"].recv()  # the tool is loaded
        except EOFError:
            sys.exit(f"{tool} cannot be loaded")
        w["ready"] = True
    res, todo, t0 = {}, iter(range(len(files))), time.perf_counter()

    def give(w):
        w["i"], w["t"] = next(todo, None), time.perf_counter()
        w["c"].send(w["i"])

    for w in ws:
        give(w)
    while len(res) < len(files):
        for c in wait([w["c"] for w in ws if w["i"] is not None or not w["ready"]], timeout=1):
            w = next(w for w in ws if w["c"] is c)
            try:
                r = c.recv()
            except (EOFError, ConnectionResetError):
                if not w["ready"]:
                    sys.exit(f"{tool} cannot be loaded again")
                res[w["i"]] = {"i": w["i"], "s": time.perf_counter() - w["t"], "err": "crash", "chars": 0, "blank": True}
                w["p"].join()
                ws[ws.index(w)] = start()
                continue
            if r is None:
                w["ready"] = True
            else:
                res[r["i"]] = r
            give(w)
        for w in ws:  # code that does not come back to Python hears no alarm
            if w["ready"] and w["i"] is not None and w["i"] not in res and time.perf_counter() - w["t"] > LIMIT + 5:
                res[w["i"]] = {"i": w["i"], "s": time.perf_counter() - w["t"], "err": "timeout", "chars": 0, "blank": True}
                w["p"].kill()
                w["p"].join()
                ws[ws.index(w)] = start()
    s = time.perf_counter() - t0
    for w in ws:
        if not w["ready"]:
            w["p"].kill()
        elif w["i"] is not None:
            try:
                w["c"].send(None)
            except OSError:
                pass
        w["p"].join()
    with open(os.path.join(out, "results.jsonl"), "w") as o:
        for i in range(len(files)):
            o.write(json.dumps(res[i]) + "\n")
    with open(os.path.join(out, "run.json"), "w") as o:
        json.dump({"tool": tool, "files": len(files), "workers": n, "read_s": s}, o)


if __name__ == "__main__":
    main()
