# One comparison for all of go-fast: the rules, fixed before any file was drawn (2026-12-22)

## Files
- Source: Common Crawl, crawl CC-MAIN-2026-47, which no earlier set of ours was drawn from (used before: CC-MAIN-2025-43
  and CC-MAIN-2026-43), by the media type the crawl detected. Fetched whole only (status 200, not truncated).
- Drawn by script with a fixed seed, at most 5 files from one host. Aim for each format: 500 docx, 500 xlsx, 300 pptx, 500 doc,
  300 xls, 200 ppt, 300 odt, 200 ods, 100 odp, 500 rtf, 1,000 pdf, 3,000 html, 200 epub, 1,000 xml. Fewer if the crawl has fewer.
- Of web pages, PDF and XML, which the crawl has millions of, every nth record is a candidate (draw.py, EVERY). The crawl cuts
  files off at a size of its own, and those are left out: large files are fewer than in the world, and the tables say so.
- Left out, by script, before any tool runs: empty files, files with the same SHA-256, files whose hash is in a set we have
  already, files whose first bytes are not those of the format. Never because a tool failed.
- Blind: nobody opens, lists, names or diffs a file. Only counts leave the runner. After publication the set joins the learning set.
- Email: message/rfc822 as the crawl has it, 300 files; if there are fewer than 100, email is left out and the table says so.

## Tools
- Pinned versions, in the results. The settings of each are in pytools.py, for anyone to correct: its defaults, or the faster way
  its documentation names for reading text (openpyxl read_only). Which tool reads which format: TOOLS in bench.py. A tool that
  does not read a format is not in its table. Tried on 12 development files of each format, for errors in the program only.
- pandoc and pdftotext are commands: one process a file, as their Python packages run them; the start is in their time.
- go-fast: the released libraries (gofast v0.12.0 and its pins), default settings, Markdown output. No setting is chosen from these files.
- Every tool reads each file from memory in one long-lived process, and gives its text (Markdown where that is what it makes).
- Threads: 1 worker, and 24 (pymupdf4llm with 24 only). No tool runs a pool of its own beside them; where that cannot be turned off, the table says so.

## Runs
- At least 5 runs of each tool on each format, the order of tools and of files shuffled anew (seeds recorded). Slow tools
  (over 10 minutes a run) run 3 times, and the table says so.
- Reported: the median and its range, processor time, peak memory, failures, timeouts (60 s a file, the same for all).
- Failure: an error, a crash, a timeout, or no text where two other tools have some. What a tool writes in place of a picture is
  not text (score.py): counted as text, it would have hidden that go-fast finds none in scanned pages (changed with the next). A file on which a tool fails counts against
  it, and its time stays in the total. A file that every tool fails on counts for each.
- A quiet machine: a run that other work disturbed is made again (bench/measure.py of go-fast-html).

- Changed after the freeze and before any timed run (2026-12-22): a process that holds more than 4 GB is ended and its file is a
  failure, for every tool the same. One pandoc process took 46 GB for one file and stopped the whole run.

## Text found
- Recall and precision of words against a reference that is not in the comparison, named for each format, called a yardstick
  and not the truth. For web pages: the text a browser shows (Chromium, no network, no scripts).
  For the other formats there is no neutral reader here: of the words that two other tools agree on, the share each tool gives.
  A tool is never judged by a word that only it, or only one other, gives.

## Published
- The runner, the list of URLs and hashes, the versions, the raw figures. Where go-fast is not the best, the table shows it.
- Fixes found through this set come after its results are published, never between two runs of it.

## Rounds
- Round 1 (CC-MAIN-2026-47, manifest in FROZEN.txt) was opened on 2026-12-22, before publication, on the maintainer's decision: it showed
  files go-fast fails on. It is a learning set from then on. Its figures (scores3.json) are published beside those of round 2.
- Round 2 is a set drawn anew, from another crawl, after the fixes are released; nobody opens it before its results are published.

## Changed after round 1 was opened (2026-12-22), for round 1's re-score and round 2, alike for every tool
- Tools that read a format with one library are one witness for the yardstick (ENGINE in score.py).
- Words divided at the end of a line are joined; the label of a mail's field is no word; what a web page states in alt, title,
  aria-label and the like is neither found nor extra.
- Numbers have two scores. "exact": the tool gives the value the others give, equal to 15 digits (12.35 is not 12.349999;
  29.5 % is 0.295). "shown": counted too where it gives the value as a cell shows it, rounded or in thousands or millions.
  Both are published. An earlier re-score had only "shown", under the name "numbers": it hid what go-fast rounded away.
- For ods the exact score cannot see rounding: calamine and kreuzberg are one witness and odfpy gives what cells show, so only
  numbers that no cell rounds are in the yardstick. d/stored.py takes the values the files store (office:value) instead, and
  its figures are the ones to publish as exact for ods.
- striprtf is given the text in the code page the file names; odfpy reads ods too, so that ods has a third witness.
- go-fast is asked for page headers and footers (RenderOptions.Furniture), which the other tools always give. For web pages it
  has a second row with what the page itself marks hidden left out (ExcludeDisplay).

## Added when round 1 was presented (2026-12-23)
- go-fast has three rows: text alone, Markdown, and everything with the data of the pictures. A tool that gives text alone is to be
  compared with the first. Web pages have a fourth, without what the page hides.
- Words and exact numbers have a second column, "no vote": one yardstick for all tools, what two engines other than go-fast agree on.
  In the first column go-fast is a witness where another tool is judged, which can favour go-fast; in the second each other tool
  helps to set what it is judged by, which favours them. Only formats with three engines beside go-fast have it. Where the two
  columns name another best tool, go-fast is not called the best.
- Headings, tables and links are counted in what each tool wrote: the files that have at least one in Markdown.

## Round 2, fixed before its files were drawn (2026-12-23)
- Source: Common Crawl CC-MAIN-2026-51, from which no set of ours was drawn; seed 20261223; the aims for each format, the limit of a
  host and the checks are those of round 1. Left out besides: files whose hash is in round 1, and addresses drawn in round 1.
- go-fast is the released gofast v0.13.1 with its pins, installed from the module proxy, in the rows named above.
- Runs: 5 of each tool, 3 of one that takes over 10 minutes, with 1 worker and with 24; at night, on a machine with no other work.
- Nobody opens, lists, names or diffs a file or a text of round 2 before its results are published. Only counts leave the programs.
- The scorer, the settings of the tools and these rules do not change between the first timed run and the results. A fault of the
  runner found in between is mended, written down here with the time, and what it touched is run again for every tool.

## Changed after round 2 was published (2026-12-24)
- Links apart, for the words of web pages. Where two links to different addresses follow each other with nothing between them, a
  browser's text runs them together ("ContactAboutServices"), and a tool that writes the words apart was marked down twice: for a
  word it did not give, and for words that are extra. Such words are now found, and not extra. A tool that runs them together is not
  marked down either. The page's source says where such links meet; a word that a tool breaks at any other place is not found, as before.
- Why: go-fast's text ran such links together until go-fast-html #141, which writes them apart, and by the old rule that lost it 0.35 in
  round 2 (99.66 to 99.31) though no word was lost. By the new one it gains 0.10 (99.67 to 99.77). The texts scored here are those of the
  rounds, made before that change.
- Every tool was scored again by it, in both rounds, from the same texts. It gives most to the tools that wrote these links apart:
  in round 2 0.5 to bs4_lxml, selectolax, html2text, markitdown and go-fast's Markdown each, and nothing to go-fast's plain text.
