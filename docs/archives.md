# Archives

The command reads **each file of an archive as a document of its own**. Its `Source.Name` is the archive's name and the path inside it: `data.zip/reports/q3.pdf`. Archives inside archives are opened too, down to `-max-depth`.

A file read from an archive gives the same document as the file read on its own, except for its name. Over 449 files of every format, packed as zip (stored and deflated), tar and tar.gz, the documents were identical.

**Members that are not read** are reported on standard error with the reason, and the exit status is then 1:
- an encrypted zip member (the encryption of zip members is not read, with a password or without: kind `unsupported`);
- a sparse tar member (its bytes in the archive are not its content);
- a zip member said to be larger than its compressed bytes allow (deflate makes at most 1,032 bytes of one);
- a compression method Go does not decode (only stored and deflated are read);
- a name that is not a path inside the archive (an element `..`);
- a member past one of the bounds below;
- an archive nested past `-max-depth`.

**Members that are skipped** are noted on standard error (not under `-quiet`) and counted as skipped in the summary line; they are not failures, and do not change the exit status:
- a member no library reads: binary data, such as a picture, audio or an executable (what `Detect` gives no library for). A zip of a site or a project holds pictures; nothing that could be read is lost with them;
- a tar hard link to a member before it, which is another name for that member, read under its own name.

A hard link to a file not in the archive is a member not read. Directories, symbolic links and devices are skipped silently.

Every other member is read, whatever its name: a member with no extension, or one no library names, is decided by its bytes, as a file named on the command line is. A directory differs: it stands only for the files of a known extension ([The command](command.md)).

A member's name is cleaned: no leading `/` or drive (a letter and a colon before a slash or backslash, `C:\`), and no `.` element or control character. A colon anywhere else is part of the name: `1:30 notes.txt` keeps it.

**A member's name that is not UTF-8** is read by a rule of its archive's format, and the member's document says so with the warning `input.repaired`: the reading is an assumption, not a fact of the file. A name that is valid UTF-8 is kept as it is, with or without the zip's UTF-8 flag.

- **In a zip** (written without the UTF-8 flag in the writer's OEM code page, as older Windows tools do), the name is the one the member's Info-ZIP Unicode Path field (`0x7075`) gives, when it has one and its checksum is that of the name: nothing is assumed then. Otherwise it is read as code page 437, the encoding the zip format gives a name without the flag ("its name in the archive is not UTF-8 and its encoding is not stated; it was read as code page 437, which may not be the encoding it was written in"). é è ê ë à â ä ç ù û ü ô ö î ï and É have the same bytes in code pages 437 and 850, so most French names are right; È, Ê, À, Ô and the other capitals differ between the two, and a name written in windows-1252 is wrong throughout.
- **In a tar** (written on a system whose locale was not UTF-8; a PAX name is UTF-8 already), the name is read as windows-1252, which is Latin-1 for every letter ("... it was read as windows-1252, ..."): `été.txt` and `Résumé de réunion.txt` written in a Latin-1 locale are read as they were written. The five bytes windows-1252 gives no character (0x81, 0x8D, 0x8F, 0x90, 0x9D) are written `%81`, `%8D`, `%8F`, `%90`, `%9D` in the name, and the warning says so.

Under both rules each byte from 0x80 has its own text, so two such names never become one. A member that is left out and whose name was read so says it with its reason (on standard error and in the `-envelope` line; as one document, its child has `input.repaired` beside the warning that says why it was left out).

**Bounds**, against archives built to exhaust memory or time:

| Bound | Flag | Default |
|---|---|---|
| One member, decompressed (held in memory to be read; a member stored uncompressed in a zip or plain tar is read in place) | `-max-member-bytes` | 1 GiB |
| Everything decompressed from one archive and the archives in it (for an archive read as one document, `Limits.MaxDecodedBytes` when the caller sets it) | `-max-archive-bytes` | 64 GiB |
| Decompressed members held in memory at once by all the workers | `-max-memory-bytes` | 4 GiB (a larger member is still read, alone; an archive inside an archive stays held until its members are read; so does a `.gz` or `.tar.gz` file, below) |
| Members of an archive read as one document (`Extractor.Extract`, or an archive embedded in a document), those read and those left out; the members past it are counted, in `limit.exceeded` | `Extractor.MaxArchiveMembers` | 10,000 |

A `.gz` or `.tar.gz` file of up to 1 GiB is read into memory and held while it is walked, counted under `-max-memory-bytes`: go-fast-core's `inflate` decompresses it about twice as fast as `compress/gzip`, which reads a larger file a piece at a time. The 1 GiB trades memory for speed: a 187 MB `.tar.gz` of 2,457 ODT files is walked in 0.46 s instead of 1.0 s, with a peak of 430 MB instead of 72 MB (the file, and the garbage collector's headroom over it). Zip members are decompressed with `inflate` too, a piece at a time, whatever their size. The one file a `.gz` holds has no stated size: its buffer starts at the size of the compressed file and doubles as it fills, and it is counted under `-max-memory-bytes` as it grows, so a `.gz` takes there what was read of it (at most twice that), like a zip member.

A zip cut short, which has lost the directory at its end, is read by its members' own headers (go-fast-core's `ziprecover`, as every go-fast library reads one). The members found are read; the one the file ends inside is reported as not read, and the archive is then reported damaged, saying how many members were found. Finding where members end is bounded by `-max-archive-bytes`.

A `.gz` of one file that is cut short, whose checksum or length at its end is missing or does not match, or that has bytes after its end that are no gzip data, is read the same way: what was decompressed before the damage is the document, which says so with `input.repaired` ("the gzip file it is in is damaged (the file is cut short): this is what was decompressed before the damage, 1356642 bytes"), and the archive is then reported damaged (an error, exit status 1). A `.tar.gz` cut short gives the members before the cut, and then the same report. Read as one document (`Extractor.Extract`), the archive has the warning `input.repaired` at error and its member is its child.

A zip whose members overlap is refused: no real archive shares bytes between members, and it is how the zip bombs that reach petabytes are built.

As one document (`Extractor.Extract`, or embedded in a document), an archive has format `zip`, `tar` or `gzip`. It has one empty `body` part, with `part.no_text` at info, and its members are its children. A member left out (encrypted, a name that is not a path inside the archive, damaged) is a child with a warning that says why. At most 10,000 members are children (`Extractor.MaxArchiveMembers`), read or left out; the rest are counted in a `limit.exceeded` warning on the archive's document. The bound is 10,000 where go-fast-odf, go-fast-rtf, go-fast-msbin and go-fast-pdf list at most 4,096 embedded objects, because an archive's members are documents in their own right, which an ordinary archive holds by the thousand; it is go-fast-xml's bound on the documents one file hands over.
