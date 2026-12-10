# pptx import: design

Status: draft for review. Date: 2026-12-08.

Evidence for the decisions below is in `2026-12-08-pptx-import-validation/`: four agent reports run against one real sample and hand-built fixtures. R1 is `R1-heuristics.md` (fallback layer), R2 `R2-target-format.md` (what tuipresent can express, escaping), R3 `R3-pitfalls.md` (OOXML and prior art), R4 `R4-fixtures.md` (the placeholder path).

## 1. Goal

`tuipresent -import deck.pptx` converts a PowerPoint file into a tuipresent markdown deck the user can edit and present. The output must be a deck that loads, keeps every slide and every speaker note, and does not break on arbitrary slide text.

Non-goals (each is a possible follow-up, none is built now):

- Visual fidelity: fonts, colors, shapes, gradients, animations and slide transitions are dropped.
- Charts, SmartArt and OLE objects: skipped with a warning. Video is not recognised: its poster frame converts as a picture.
- Deriving a tuipresent theme from the pptx theme colors.
- Presenting a `.pptx` directly (`tuipresent deck.pptx`).
- A flag to include hidden slides, or to convert unsupported image formats by shelling out to `sips` or `soffice`.
- Legacy `.ppt`, Strict OOXML, password-protected files: refused with a clear error.

## 2. Interface

```
tuipresent -import deck.pptx [-out DECK.md] [-theme NAME] [-force] [-dry-run] [-w N] [-h N]
```

- Output: `DECK.md`, default `<input stem>.md` in the current directory. Images go to `<output stem>_assets/` next to it, named `image01.png`, `image02.jpg`, and so on, and the deck references them by relative path.
- `-out` (existing flag, so far for `-export`) is the output deck path. `-theme` is written into the front matter. `-w`/`-h` (existing, default 100x30) set the size of the advisory overflow check (section 7). `-dry-run` prints the summary line, as `would write ...`, and touches nothing; it fails wherever the real run would (an existing output, a missing output directory). `-force` overwrites.
- Without `-force`, an existing output file is an error, and so is an existing assets directory when the deck has images (a deck without images creates no assets directory and does not look for one). With it, only files the import writes are replaced. Nothing is ever deleted. The deck is written last, through a temporary file and a rename, so a failed import never leaves a half-written deck.
- `-import` cannot be combined with `-check`, `-dump`, `-export`, `-notes`, `-install-skill` or `-print-skill` (usage error, exit 2).
- stdout: one summary line, `wrote deck.md: 8 slides, 3 warnings, 2 images (deck_assets/)`; the warning count is every warning printed on stderr, overflow warnings included, and the images clause is left out when there are none. stderr: one `slide N: message` line per warning.
- Exit codes: 0 success (warnings allowed); 1 the file cannot be converted, or the produced deck fails verification (section 7); 2 bad usage.

## 3. Architecture

Three units with one job each.

| Unit | Job | Depends on |
|---|---|---|
| `internal/pptx` | Open the file and return a neutral model: `Presentation{SlideSize, Slides}`; each slide has `Hidden`, `Notes`, and `Shapes`, with placeholder kind, resolved paragraphs and runs (text, bold, italic, link, break), resolved list level and bullet kind, resolved font size, frame in slide-relative units, and picture, table and group data. It hides zip, XML, relationships, layout and master inheritance, `mc:AlternateContent` and Strict detection. | stdlib only |
| `internal/convert` | Turn the model into deck markdown plus an asset list plus warnings. Contains the placeholder mapper, the fallback classifier, the escaper and the markdown writer. Pure: no file or terminal access. | `internal/pptx` |
| `cmd/tuipresent/import.go` | Flags, the front matter, file writing, the verification pass, the summary. | the two above, `internal/deck`, `internal/render`, `internal/report` |

Data flow: `.pptx` -> `pptx.Open` -> model -> `convert.Deck` -> markdown + assets + warnings -> write assets, verify, write deck.

Why this split: the reader can be tested without any markdown, the converter can be tested with hand-built models, and the CLI file has no logic worth testing beyond flags.

## 4. Reader requirements (`internal/pptx`)

All from R3 and R4 unless noted.

- Slide order comes from `ppt/presentation.xml` `<p:sldIdLst>` and its relationships, never from file names. Notes come from the slide's own relationships, and only from the notes slide's `body` placeholder (the slide-number field in a notes slide would otherwise be appended to the text).
- Match relationship types by suffix, not by full URI.
- Read XML with a token walk, not typed structs. Typed structs lose the order of runs, breaks and fields inside a paragraph, and silently drop `mc:AlternateContent` content. For `AlternateContent`, take the first `Choice`, else the `Fallback`.
- A Strict OOXML file (namespaces under `purl.oclc.org/ooxml`) fails with `Strict OOXML is not supported; save as a regular .pptx`. Without this check every element matches zero times and the result looks like an empty deck.
- Resolve inheritance in this order: slide, matching layout placeholder (by `idx`, else `type`), master, presentation `defaultTextStyle`. Resolve exactly two properties: whether a paragraph has a bullet (`buNone`, `buChar`, `buAutoNum`, `startAt`) and its font size. Inherited bullets are not in the slide XML, so without this a subtitle gets bulleted. Inherited sizes are the biggest failure of the fallback layer (R1: 37/64 correct with sizes unresolved).
- Fields (`a:fld`) count as runs. `slidenum` and `datetime*` fields are dropped; their cached text is stale or meaningless.
- `p:pic` is read separately from `p:sp`, since a picture can itself be a placeholder. A non-table `graphicFrame` is recorded as skipped.
- Groups are flattened in place; child frames are transformed to slide coordinates (`chOff`/`chExt`). Negative offsets (off-slide shapes) are kept in the model and ignored by the classifier.
- Safety. Zip entry names are never joined into a file path. `path.Clean` every relationship target and reject any that escapes the package. Directory entries are skipped. Limits: 20,000 entries; 32 MiB per XML part; 64 MiB per image; 512 MiB total read. Exceeding any limit fails the import.
- Images: name the output from a counter and the extension from the sniffed content (`image.DecodeConfig` for PNG, JPEG, GIF; a magic-byte check for the rest), not from the part name. A part declaring `image/jpg` is common.

## 5. Conversion rules (`internal/convert`)

### 5.1 Mode per slide

A slide is placeholder-driven if it has any text placeholder other than the footer, date and slide-number ones. Otherwise, if it has text, it goes to the fallback layer (5.3). The choice is per slide, so a deck can mix both.

### 5.2 Placeholder mapping

Shapes are emitted in `spTree` order, with the title hoisted to the top.

| pptx | deck |
|---|---|
| `title`, `ctrTitle` | setext title (`text` newline `===`) |
| `subTitle` | `<!-- subtitle: ... -->` if one paragraph of at most 72 cells, else a paragraph. Never bulleted. |
| `body`, `obj` paragraphs | bullet list unless the resolved bullet is none. Nested by the width of the parent's marker plus one space (2 for `*`, 3 for `1.`), with the level clamped to the previous level plus one. Bullets are written `* `. `buAutoNum` becomes numbered items written with explicit, incrementing numbers starting at `startAt` (default 1), so a list continues across nested items and restarts when `startAt` changes; alpha and roman styles flatten to `N.`. A list ends at a paragraph without a bullet, and lists of different kinds (ordered, bullet) are separated by a blank line. |
| title layout (`ctrTitle`), `secHead` layout | `<!-- jump_to_middle -->` |
| two body placeholders in a `twoObj`, `twoTxTwoObj` or `comparison` layout | `column_layout: [1, 1]`; otherwise the bodies follow each other (two body placeholders otherwise merge into one list) |
| free text box | paragraph(s); a paragraph with an explicit bullet is a list item like any other (only inherited bullets depend on the placeholder) |
| table (`a:tbl`) | pipe table; row 0 is the header; the paragraphs of a cell joined by a space; merged cells empty; a pipe in a cell is escaped (5.7) |
| picture | image line (5.6) |
| `dt`, `ftr`, `sldNum` placeholders | skipped |
| other `graphicFrame` (chart, SmartArt, OLE) | skipped, one warning |
| speaker notes | one multi-line `speaker_note` per slide (5.5) |

Slide text properties: bold becomes `**`, italic `*`, strikethrough `~~`, external hyperlinks `[text](url)`, internal links plain text. Markers sit against the non-space text and any edge whitespace goes outside them. `a:br` becomes a space: tuipresent has no hard line breaks (R2). Every pptx paragraph becomes one markdown paragraph.

### 5.3 Fallback layer (slides with no text placeholders)

Conservative on purpose: guess only what the sample showed to be recoverable, and refuse the rest. Seven predicates, applied in order. Thresholds are relative to the slide size (`W` width, `H` height, `T` the title font size) and are named constants, so they can be refitted. Starting values come from the prototype in R1 and are fit to a single deck.

1. **Quote.** A shape whose entire text is one opening quotation mark (`"`, a curly quote, a guillemet) at a size of at least 0.10 `H`. It is dropped, and the nearest following text becomes an italic pull-quote wrapped in curly quotes. Later lines are paragraphs, the first of them bold (the attribution). The slide is centered. This runs first because the glyph is the largest text on the slide and would otherwise win the title.
2. **Title.** The largest text with at least two letters, excluding numeric text ("01", "72%", "6.5 hrs"). Sizes within 5% are equal; a tie between shapes that are not in the same column group means no title (refusal).
3. **Eyebrow.** All caps, at most 0.5 `T`, less than 1.5 `T` above the title, left edge within 0.10 `W`. It takes the `subtitle` slot.
4. **Subtitle.** The first remaining text under the title, at most 0.75 `T`, and as built within 1.8 `T` of it measured top to top (the title's own line is about 1.2 `T`, plus the 0.6 `T` gap; box-to-box distances proved fragile, R1), and not part of a stack of two or more same-size items. It takes the `subtitle` slot if the eyebrow has not, and the line is at most 72 cells; otherwise it is a paragraph.
5. **Cards and columns.** A filled rectangle containing two or more text boxes is one card. Text boxes sharing a row (tops within 0.25 of the font size) and a column edge or center within 0.01 `W` form columns. A row of 2 to 4 groups becomes `column_layout`. Rows of groups with the same template stack as consecutive column rows (a 2x2 grid is two rows).
6. **Bullet markers.** Small filled shapes (side at most 0.045 `H`) left of two or more same-size lines, within 0.03 `W`, mean a list.
7. **Centered.** If the first text starts at 0.20 `H` or lower, the slide is `jump_to_middle`. Top-anchored slides start near 0.09 `H`.

Everything left is paragraphs in y-then-x order (reading order by geometry; the z-order of a PptxGenJS-style deck is only mostly reading order).

Refuse to guess, emit plain paragraphs and one warning: a title-size tie; connector or diagram slides; overlapping text boxes; any slide where a font size cannot be resolved. (Mixed font sizes inside one text box, groups of differing shape, and more than 4 groups in a row used to refuse; real decks showed that was too strict, see 5.10.)

### 5.4 Policy defaults

| Case | Behavior |
|---|---|
| Hidden slide (`show="0"`) | Skipped, with a stderr line. Its notes go with it. |
| Empty title | Untitled slide; the slide's text is never promoted. One warning. |
| First slide / cover | Always a normal slide (`jump_to_middle`, title, subtitle). Front-matter `title:` is never used: a cover cannot carry notes (`parse.go`), and with `author` but no `title` the footer prints a stray separator. No `author`, `title` or `date` is written. |
| Front matter | Written by the CLI, not by `convert`: only `theme:`, and only when `-theme` is given. A built-in is `theme: NAME`; a theme file is a `theme:` mapping with a `path:` relative to the deck, which is how a deck reads it. An unknown theme name or an unreadable theme file is an error (exit 1), unlike the presenter, which only warns. |
| Title over 72 cells | Titles never wrap and would overflow. It becomes a bold paragraph, the slide is untitled, one warning. |
| `title_size` | Never emitted: it needs about 12 characters at 80 columns. |
| Slide with only notes | Kept (it is a valid blank slide that carries the notes). |
| Zero slides | Fail: `no slides to convert`. |

### 5.5 Speaker notes

Always the multi-line form (`<!-- speaker_note:`, text, `-->`). Notes use the body escaping (5.7) because the notes view renders them as markdown, plus: any `-->` in the text becomes `--&gt;` (a raw one truncates the note and leaks the remainder onto the slide). Paragraphs are separated by blank lines. XML entities are decoded before escaping.

### 5.6 Images

- PNG, JPEG, GIF: written as they are.
- SVG: PowerPoint stores a PNG fallback in `a:blip r:embed` and the SVG in `asvg:svgBlip`. Use the PNG. Some icons have no fallback (the blip has no `r:embed`); then the SVG itself is the picture, and falls under the next rule.
- EMF, WMF, TIFF, BMP, WebP, HEIC and SVG-only pictures: the file is written and a warning issued, one per slide and format that names up to three files and counts the rest. A picture that is small both ways (at most 12% of the slide's width and height: an icon) is not placed in the deck; the others are referenced (`sips` and `rsvg-convert` fail on EMF and WMF; only `soffice` converts them, as an uncropped page). tuipresent shows a labelled box for an image it cannot decode.
- Line: `![image:width:N%](deck_assets/image01.png)` where N is the picture's frame width over the slide width, rounded, from 10 to 100. A picture whose frame is not on the slide (a picture placeholder that inherits its frame from the layout) gets no width attribute and an empty alt. Without the attribute a 0.6-inch icon scales to about 19 rows and pushes the text off the slide. The width attribute replaces the alt text in the label (tuipresent §9.3), so alt text is not carried over; an undecodable image is labelled with its file name.
- The same part referenced twice, even from different slides, is written once. Files are numbered in order of first reference across the deck (`image01`, `image02`, ...), and the reference path is `Options.AssetsDir` plus the file name, relative to the deck.

### 5.7 Escaping

One function per text dialect, built once and unit-tested (R2, R3).

**Body text** (markdown rendered through glamour, then tuipresent's marks). Use numeric entities (`&#NN;`), verified by `-dump`; backslash escapes do not work for `~` and `=` and leak the `{.faint}` mark.

| Text | Escape |
|---|---|
| `&`, `<`, `>` anywhere | `&amp;`, `&lt;`, `&gt;` |
| `*`, `` ` ``, `~`, `[`, `]`, `\` | numeric entity |
| `_` | numeric entity, except between two letters or digits |
| a doubled `==` or `++` (tuipresent marks) | numeric entity on both |
| at line start: `#`, `-`, `+`, `>`, `1.`, `1)` | numeric entity for the first character (`1&#46;`) |
| `\|` in a table cell | `&#124;` |
| a run of three or more backticks or tildes | entities (a raw fence swallows every later `end_slide`: measured 1 slide instead of 2) |
| leading whitespace of 4 or more spaces | stripped |
| link destination | percent-encode spaces and parentheses; never entity-escape |

Characters not listed (curly quotes, em dash, `·`, `…`, emoji, CJK) pass through unchanged: there is no smart-punctuation step.

**Title and subtitle** (tuipresent's own inline parser): only `\` escapes, one of ``\ ` * ~ = _ [ ] # > - + ! . |``; `&` is left alone. A `-->` in a `subtitle` argument becomes `--\>`. Newlines become spaces.

The table is the required behavior, not the exact list: the oracle is the fuzz test in section 8. If it passes with fewer escapes, the table loses rows; if it fails, the table gains them.

### 5.8 Escaping as built

The escaper was built against the fuzz oracle and differs from the 5.7 tables in these ways; where they disagree, the code and its tests are right. Details and the oracle findings are in the escaper commits.

- A backslash is doubled (`\\`), not written as `&#92;`: glamour decodes the entity and then strips it.
- Autolinks are neutralised in body text and cells: the `:` of `://`, the `.` of `www.`, an `@` after a non-space. A bare URL otherwise vanishes or turns into a footnote row. A hyperlink in the pptx becomes `[text](url)` and stays clickable.
- A `:` followed by a space at line start is escaped (it would read as a definition list).
- Line-start markers (`#` runs, `-`, `+`, `N.`, `N)`) are escaped only when markdown would see them, so `#1 priority`, `-5 degrees`, `+20% growth` and `3.14` stay readable. `-` followed by `-` is always escaped.
- A doubled `==` or `++` is escaped only when the text holds two or more runs of it (a lone `a==b` and `C++` stay as typed); in a table cell every run is escaped.
- All leading whitespace is dropped.
- A title or subtitle escapes only what its parser treats as syntax: backslash, backtick, `*`, doubled `~~` and `==`, the `!` of a leading `<!--` or `![`, and the second `>` of `-->`. A title that is exactly `---` becomes `\---`.
- Callers: escape a whole paragraph in one call, because a lone `==`, `++` or address split across runs can still pair across calls. Link text goes through `EscapeBody`; the link destination needs `EscapeLinkDest` (spaces and parentheses percent-encoded, nothing else changed). Emit link text only, never a link, inside a table cell (glamour draws a footnote row).
- `Verify` counts slides that carry at least one note.

### 5.9 Behavior added while building

Not in the first draft of this spec, kept because a test or a review showed it was needed.

- `-out` naming the input `.pptx` is refused, with or without `-force` (it overwrote the input). A missing output directory is an error, in a dry run too.
- Warnings are one list, conversion and overflow together, sorted by slide (stable within a slide).
- On a fallback slide a chart frame is skipped with its own warning and the rest of the slide is still guessed; bars drawn as plain shapes are never read as data. Text whose centre is off the slide is dropped without a warning (the placeholder path keeps such text).
- An empty subtitle placeholder writes nothing; subtitle text that is not a one-line directive keeps its bold, italic and links.
- The reader also limits XML elements per part (2,000,000) and group nesting (64), beyond the four limits of section 4, and every asset is written through a temporary file and a rename, as the deck is.
- A comparison layout with four body placeholders (a heading and its content on each side) becomes two columns of two.
- An empty notes body (PowerPoint writes one when the notes pane was opened and left blank) is not a note: nothing is written and it is not counted.

### 5.10 Refinement after a real deck

A script-made PowerPoint deck (every slide only text boxes and filled rectangles) was refused on 7 of 11 slides. What changed:

- **Items are paragraphs.** Each non-blank paragraph of a text box is its own item, with its own font size and an estimated top (`box.top` plus the earlier paragraphs' `size * 1.2 * lines`, `lines` from `runes * 0.5 * size / box.width`). A heading and its bullets in one box no longer mix sizes. Items of one box stay together.
- **Typed bullets.** A paragraph with no real bullet that starts with `•`, `●`, `▪`, `■`, `◦`, `‣`, `∙`, or ASCII `-` or `*`, then whitespace, is a level-0 list item; the glyph is stripped. This applies to the placeholder path too. A bullet glyph alone is dropped.
- **Panels.** A shape with no text in it is a decoration whatever its text body (the reader change), so a filled rectangle behind a card is seen. A card is a panel holding two or more paragraphs.
- **Grids.** A regular grid keeps consecutive rows (5.3). An irregular grid whose groups line up in 2 to 4 columns is one `column_layout` per slide with each column's groups stacked top to bottom, guarded so groups that are not side by side, or that reach over another column, are not columns. Anything else is written group after group in row-band reading order. No template match is required and nothing refuses for the number of groups.
- **Reading order inside a card or group** is by row bands (a box joins a band while its top is above the band's bottom; a band is read left to right).
- **Chrome.** Text repeated verbatim (case and spacing ignored) in the top or bottom tenth of three or more slides that guess their structure is left out, with one warning per text naming the band and the slides.

## 6. Deck assembly

Per slide, in this order, separated by blank lines:

1. `<!-- jump_to_middle -->` if centered.
2. The setext title, if any: the escaped title, then a line of `===`.
3. `<!-- subtitle: ... -->` if any.
4. Body blocks: paragraphs, lists, tables, images, and `column_layout` groups. A column row is `column_layout`, a `column: N` line per cell, then `reset_layout`, which is written only when more body content or another row follows on the slide. Between two consecutive rows goes a spacer paragraph containing `&#8203;`, which keeps row alignment (verified in R2). At most 4 columns per row.
5. The speaker note, if any.

Slides are joined with `<!-- end_slide -->`. Every directive is on its own line, surrounded by blank lines, so adjacent paragraphs never merge into one (tuipresent §6.6).

## 7. Verification and warnings

After conversion and before the final write, the CLI parses the produced markdown with `deck.Parse` and checks two invariants:

- the parsed slide count equals the number of slides the converter emitted;
- the number of slides with notes is unchanged.

A mismatch means the escaper or the assembler has a bug (typically an unescaped fence or directive). The deck is still written, an `internal error` line says what differs and asks for a bug report, and the exit code is 1.

Then the same overflow measurement `-check` uses, at `-w` x `-h` (default 100x30), reports `slide N: overflows` lines as warnings. They never change the exit code; they tell the user which slides need a trim.

Warnings are `slide N: text` lines, sorted by slide. N is always the slide's 1-based position in the .pptx, hidden slides included, which is not always its position in the deck: `convert.Result.Sources` maps each deck slide to its .pptx position so that the overflow warnings use the same numbers. The footer, date and slide-number placeholders are skipped silently; every other skip (a hidden slide, a chart, SmartArt or OLE object, a picture that cannot be read, an image tuipresent cannot draw) and every refusal in 5.3 produces exactly one warning. A video is not recognised and produces none. Every refusal in 5.3 and every skip in 5.2, 5.4 and 5.6 produces exactly one.

## 8. Testing

All in Go, deterministic, no network, no external tools.

- **Reader unit tests.** Slide order from a reversed `sldIdLst`; notes found through the slide's relationships when the file names are shuffled; `a:fld` and `slidenum`; `mc:AlternateContent`; Strict detection; inheritance of bullets and sizes (title size present only in the layout and master); zip-slip names (`../x`, `..\x`), an oversized-declared entry, and the entry-count limit; a picture that is a placeholder; groups with scaling.
- **Escaper tests.** One test per row of 5.7 and per leading-construct case, a raw fence, a raw `-->` in a note.
- **Fuzz test of the escaper.** For arbitrary text built from markup characters, a deck containing it as a paragraph, a table cell, a list item, a title, a subtitle and a note must parse into exactly one slide, with no directive effect and the visible text (from the `-dump` rendering) equal to the input after whitespace normalization. This is the oracle for 5.7.
- **Golden tests.** Three small placeholder fixtures from R4 (cover, section and notes; lists, numbering, links and two-up; shuffled files, hidden slide, empty title, table, pictures, group and text boxes) and a fourth, placeholder-less fixture built in Go to mimic the structure of the real sample (eyebrow, 2x2 cards, 4-up stats, a quote slide, a bullets slide, a closing slide). Each converts to a checked-in `.md` golden. Fixtures are committed as testdata with fixed zip timestamps and sorted entries so regeneration is byte-identical.
- **Fallback perturbation tests.** The fourth fixture rescaled to half size and to 4:3 must classify identically; with `sz` removed it must refuse with a warning rather than guess; shuffled `spTree` order must still classify.
- **Round trip.** Every golden output passes `deck.Parse` and `-check` at 100x30 with the expected slide and note counts.
- **CLI tests.** Flag conflicts exit 2; an existing output without `-force` fails; `-dry-run` writes nothing; a file that is not a zip, a `.ppt`, and a Strict file give the stated errors.

## 9. Docs and release

The docs tests require every CLI flag to appear in `docs/guide/reference.md`, `docs/agent/LANGUAGE.md`, `docs/AGENT_GUIDE.md` and `docs/agent-skill/SKILL.md`, so `-import` goes in all four. It also goes in the README, `llms.txt`, `docs/agent/README.md` and a new section of `docs/guide/sharing.md` (converting from PowerPoint). The skill gains a short note so agents know they can convert an existing deck. The reused flags (`-out`, `-force`, `-dry-run`, `-theme`, `-w`, `-h`) get their help text and docs updated to say they apply to `-import`. `CHANGELOG.md` gets an Added entry. The README's Known limitations gets one line: the fallback layer is experimental and tuned on one deck.

## 10. Limits and risks

- **The fallback thresholds are fitted to one deck**, generated by PptxGenJS, not by Keynote, Canva or Google (R1, R3). The 64/64 result is a ceiling, not an estimate of how it will do elsewhere. The layer is conservative and documented as experimental. Before the thresholds are frozen, collect at least three real exports and refit with leave-one-out.
- **The placeholder path was tested on fixtures built by an agent and opened in LibreOffice only**, not PowerPoint (R4). Strictness differences are possible.
- **Not covered by any test data:** charts, SmartArt, OLE, `mc:AlternateContent` in real files, vertical or RTL text, merged table cells, Google Slides and Keynote placeholder decks.
- **Escaping is the largest correctness risk.** The fuzz test and the round-trip invariant exist for that reason.
- **Fidelity loss is by design.** Colors, fonts, decoration shapes and slide-level layout are dropped; a user converting a designed deck gets a plain, correct, editable deck.

## 11. Decisions this spec makes that you may want to change

1. The first slide is always a normal slide, never the front-matter cover; no `title:` or `author:` is written.
2. Hidden slides are skipped and there is no flag to include them.
3. Pictures carry `image:width:N%` from their frame size, and alt text is not kept.
4. Titles and subtitles over 72 cells are demoted to paragraphs.
5. Strict OOXML, legacy `.ppt` and password-protected files are refused, not converted.
6. `-import` reuses `-out`, `-force`, `-dry-run`, `-theme`, `-w` and `-h` rather than adding `-import-*` flags.
7. The four validation reports are committed with this spec.
