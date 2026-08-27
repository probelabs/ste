# Third-Party Notices

## ASD-STE100 dictionary data (`internal/dictionary/ste100.json`)

The embedded dictionary is an ASD-STE100 **Issue 9** (January 2025)
dictionary, converted to the `ste-dictionary/v1` JSON format from the
extraction published by
[sourdough-bread/asd-ste100-checker](https://github.com/sourdough-bread/asd-ste100-checker)
(`ste100/dictionary/data/dictionary.json`, extracted from the official
`ASD-STE100-ISSUE-9.pdf`). That project is licensed Apache-2.0 and ships the
extraction with an explicit redistribution-risk acknowledgment; this project
follows the same precedent.

**ASD-STE100 is copyright ASD (Aerospace, Security and Defence Industries
Association of Europe) and a registered European Union Trade Mark
(No. 017966390).** The standard is free to obtain from
[asd-ste100.org](https://www.asd-ste100.org) but its text limits reproduction
without ASD's written authority, outside listed categories of organisations.
This project is **not affiliated with, endorsed by, or sponsored by ASD**,
makes no claim of official compliance or certification, and ships this data
as an unofficial convenience. By redistributing or using this data you
acknowledge and accept the associated redistribution risk.

If your organisation holds the official standard, you can replace the
embedded data at runtime with `--dictionary <file>` or `STE_DICTIONARY`
using your own extraction in the `ste-dictionary/v1` format.

## Sample dictionary (`internal/dictionary/sample.json`)

An unofficial, hand-written subset of common approved words for demos,
tests, and bootstrapping. Original to this project.
