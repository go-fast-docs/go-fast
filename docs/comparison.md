# Beside other tools

gofast v0.13.1 and 26 other tools read the same 8,900 files, drawn by script from Common Crawl after that release. Nobody had opened them, and
the rules were fixed before the draw. The full tables, the rules, the scripts and the raw figures are in [`bench`](../bench).

| Format | Files | go-fast, text | go-fast, Markdown | Fastest other tool | Words found | Best other tool | Exact numbers | Best other tool |
|---|---|---|---|---|---|---|---|---|
| pdf | 1,000 | 0.55 s | 0.58 s | 1.16 s, pypdfium2 | 97.0 | 97.1, pdftotext and pypdfium2 | 98.4 | 98.8, pypdfium2 |
| docx | 500 | 0.15 s | 0.16 s | 0.38 s, kreuzberg | 99.9 | 98.6, markitdown | 99.7 | 95.6, pandoc |
| xlsx | 500 | 0.30 s | 0.31 s | 1.93 s, kreuzberg | 99.7 | 99.5, kreuzberg | 99.5 | 99.4, kreuzberg |
| pptx | 300 | 0.10 s | 0.10 s | 0.11 s, kreuzberg | 99.9 | 99.8, markitdown | 97.6 | 98.9, markitdown |
| doc | 500 | 0.06 s | 0.06 s | 0.14 s, kreuzberg | – | – | – | – |
| xls | 300 | 0.07 s | 0.08 s | 0.10 s, calamine | 99.5 | 97.3, calamine and kreuzberg | 99.0 | 97.4, calamine |
| ppt | 200 | 0.08 s | 0.08 s | 0.06 s, kreuzberg | – | – | – | – |
| odt | 300 | 0.24 s | 0.25 s | 0.24 s, kreuzberg | 100.0 | 99.9, odfpy | 100.0 | 96.1, odfpy |
| ods | 200 | 0.73 s | 0.76 s | 1.28 s, calamine | 100.0 | 98.0, calamine and kreuzberg | 99.7 | 99.3, calamine and kreuzberg |
| odp | 100 | 0.04 s | 0.04 s | 0.68 s, odfpy | – | – | – | – |
| rtf | 500 | 0.12 s | 0.21 s | 1.12 s, striprtf | 99.8 | 98.0, striprtf | 100.0 | 97.6, striprtf |
| html | 3,000 | 0.26 s | 0.34 s | 0.75 s, kreuzberg | 99.7 | 99.0, markitdown | 98.6 | 99.0, html2text |
| xml | 1,000 | 0.11 s | 0.12 s | 0.08 s, lxml | 99.4 | 99.9, kreuzberg | 99.4 | 100.0, kreuzberg |
| epub | 200 | 0.11 s | 0.13 s | 0.14 s, ebooklib | 99.9 | 98.8, ebooklib | 99.7 | 97.2, ebooklib |
| eml | 300 | 0.07 s | 0.07 s | 0.07 s, Python's email | 98.5 | 96.4, kreuzberg | 98.3 | 96.8, Python's email |

- **Times** are those of gofast v0.16.0, measured again for every tool on 2026-12-26 on the same files ([`bench/speed-2026-12-26`](../bench/speed-2026-12-26/REPORT.md)). They are for all files of the format with 24 workers on a 12-core Ryzen 9 9900X: the median of five runs, each tool in one long-lived process that
  reads the files from memory. Tools that give text alone are to be compared with the first column.
- **Words found** and **exact numbers** are v0.13.1's: the share, in per cent, of what at least two other tools agree on; for web pages, of what a browser shows (scored again on 2026-12-24: [`RULES.md`](../bench/RULES.md)); for the
  numbers of `.ods`, of the values the files store. They are for go-fast's plain text. "–": fewer than three tools read the format, so there is nothing to agree on.
- **Where go-fast is behind:** the time of `.ppt` and of XML; the words and numbers of XML and PDF; the numbers of `.pptx`; and, by 0.4, those of web pages (in Markdown, 99.0, it is level). With one worker,
  kreuzberg is faster on `.pptx` too (0.53 s, go-fast 0.59 s) and on `.ppt` by more (0.17 s, go-fast 0.32 s), and lxml on XML (0.27 s, go-fast 0.48 s).
- With a yardstick in which go-fast has no say, the best other tool finds 97.6 % of the words in PDF (pdftotext; go-fast 97.0), and markitdown is
  level on the words of `.docx` and 0.1 ahead on its numbers.
