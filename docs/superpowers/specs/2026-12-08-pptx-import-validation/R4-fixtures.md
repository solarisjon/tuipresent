# FIXTURES report: placeholder-driven (structural) path

Scratch: `/tmp/pptx-validate/fixtures/` (`gen.py`, `ooxml.py`, `extract.py`, `fixture-{a-title,b-bullets,c-mixed}.pptx` at 16/18/24 KB, `out/*.md`, `pdf/`).
All three convert with `soffice --headless --convert-to pdf` (LibreOffice 26.8.3.1; 2/3/4 pages, hidden slide skipped). Re-generation is byte-identical (fixed zip dates, sorted entries). Extractor output passes `tuipresent -check` and `-dump` with no stray backslashes.

## 1. Verdicts
- **Title vs body from `<p:ph type>` only: PASS.** Title size exists only in layout/master. Slide placeholders carry empty `<p:spPr/>`, so there is no geometry to use anyway.
- **Order and notes via `sldIdLst` and rels: PASS.** Filename order is wrong on fixture C, and `notesSlide{N}` guessing attaches the wrong note.
- **Bullets, indentation, autonum → `1.`: PASS-WITH-CAVEATS.** Slide-only parsing bullets the subtitle and section-header body (`- Where we are today`), because `buNone` lives only in the layout.
- **Hyperlinks and bold/italic: PASS.**
- **Tables: PASS-WITH-CAVEATS.** They render, but cells flatten.
- **Pictures and alt text: PASS-WITH-CAVEATS.** EMF degrades to a labelled box, but sizing is a problem.
- **"No geometry needed" overall: PASS-WITH-CAVEATS.** Z-order and two-column slides need policy, not geometry.

## 2. Findings
1. **Bullet-ness is inherited.** Resolve the layout placeholder (idx, else type), then master `bodyStyle`, reading only `lvlNpPr/bu*` (about 40 lines). Subtitle and section text must not be bulleted.
2. **The cover cannot carry notes** (`parse.go:45`). A ctrTitle slide mapped to front matter silently loses its notes.
3. **Two escape dialects.**
   - Titles: tuipresent's own parser, `\` escapes only; `\&` shows literally.
   - Body: `\=` and `\~` stay literal; `&#61;&#61;` and `&#126;&#126;` work. `==x==` and `++x++` are consumed as marks.
4. **`a:br` is unrecoverable.** `\`, trailing spaces and `<br>` all become a space or fuse words (`multiline`). Use a space.
5. **A raw `-->` in notes truncates the note and leaks the rest onto the slide.** Escape it as `--\>`.
6. **Two body placeholders merge into one list**, even with `<!-- -->` between them. `column_layout [1,1]` works.
7. **Pictures.**
   - A `p:pic` can itself be a placeholder (`<p:ph idx=1>`).
   - An undecodable format referenced with alt text renders `[image: ALT]`; with empty alt it shows the file name.
   - `image:width:N%` replaces the alt text (§9.3).
   - A 0.6" icon scales to about 19 rows and crowds out text.
8. **dt/ftr/sldNum placeholders appear on slides.** Skip them. The date field's cached text is stale (LibreOffice shows today's date).
9. **Numbering.** `startAt` restarts, continuation survives nested items, alpha/roman flatten to `N.`. Levels must be clamped to previous+1.
10. **Recall.** Text recall against LibreOffice's PDF text is complete apart from the dropped footer and date.

## 3. Recommended policy defaults
| Decision | Default |
|---|---|
| Hidden slide | Skip, with a stderr line and its notes; `-import-hidden` opts in |
| Empty title | Untitled slide; never promote text; warn |
| ctrTitle on slide 1 | Front-matter cover only if there are no notes; else a regular slide with `subtitle`, `jump_to_middle`, `title_size` |
| Subtitle / author | Paragraphs joined with ` · `; `author` from core.xml `dc:creator` |
| Free text boxes, groups | spTree order after the hoisted title; groups flattened |
| Two bodies | `column_layout` if layout `type` is `twoObj`/`twoTxTwoObj`/`comparison`, else sequential |
| Internal links | Plain text |
| Table | Row 0 is the header; cell paragraphs joined with a space; merged cells empty |
| Unsupported image | Write the file, reference it with alt, warn |
| Icons | No width cap by default; optional flag derives `image:width:N%` from the pic's own `xfrm` |
| Non-table graphicFrame | Skip with warning |

## 4. Golden testdata
Keep all three plus `out/*.md` as expected output, and `gen.py`/`ooxml.py` for regeneration.
- **A:** cover, section header, notes.
- **B:** lists, numbering, links, escapes, two-up.
- **C:** shuffled files, hidden slide, empty title, table, pictures, group, text boxes.

## 5. Not validated
- **PowerPoint itself.** Only LibreOffice loaded the files, with no XSD offline.
- **Content not built:** charts, SmartArt, OLE, `mc:AlternateContent`, SVG blips, crops, RTL or vertical text, headerless or merged tables.
- **Placeholder decks from Google Slides or Keynote**, and slide-level `lstStyle` overrides.
- **The real `-notes` view.** Notes parsing was only checked via `-check`/`-dump`.
