# TARGET report: can tuipresent express the Keynote sample?

Golden deck: `/tmp/pptx-validate/target/golden.md`. Scratch tests are in `/tmp/pptx-validate/target/t/`, `cases.py` and `cases2.py`.

## 1. Verdicts
- **Overall: PASS-WITH-CAVEATS.** `-check` says "8 slides fit" at 80x24, 100x30 and 120x40, with no warnings. I read the `-dump` frames at all three sizes.
- **Title, eyebrow, subtitle: PASS-WITH-CAVEATS.** The eyebrow has no construct. I used `<!-- subtitle: AGENDA -->`, which renders in italics *under* the title. The order is inverted but nothing is lost.
- **2x2 and 4-up rows: PASS.** The 2x2 is two consecutive `column_layout: [1,1]` blocks, which keeps row alignment. They need a spacer paragraph between them: `<!-- reset_layout -->` plus a line containing `&#8203;`. The 4-up works at 80 columns: 15 wide, wrapping at 13.
- **Big stats: PASS-WITH-CAVEATS.** Only the slide title can be block-letter size. In a column, `# 6.5 hrs` is just a bold accent line.
- **Pull-quote and closing slides: PASS.** Both use `jump_to_middle`. The attribution is separate paragraphs.
- **Speaker notes: PASS** in the multi-line form with escaping (§2).
- **Front-matter cover: FAIL for this use.** `title:` inserts a cover with no body and no notes, so the notes chunk after it became a blank extra slide (9 slides, slide 2 blank). The cover also can't wrap its subtitle: 76 chars overflowed by 4 columns at 80. Use a normal first slide.

## 2. Findings (most important first)
- **No hard line breaks.** Soft breaks, two trailing spaces and a trailing `\` all collapse to a space, and `<br>` is stripped. Emit one markdown paragraph per pptx paragraph or `<a:br>`.
- **Escaping rule: use numeric entities `&#NN;`, verified with -dump.**
  - Always escape `&` as `&amp;`, `<` as `&lt;` and `>` as `&gt;`.
    - Raw `x<y>z` becomes `xz`, `<b>` is stripped, and an inline `<!-- x -->` vanishes.
    - A whole-line `<!-- pause|speaker_note|end_slide -->` executes, and any other `<!-- foo -->` is hidden.
  - Escape these anywhere in the text: `` ` ``, `*`, `_`, `~`, `=`, `+`, `[`, `]`, `#`, `|`, `!` and `\` as `&#96; &#42; &#95; &#126; &#61; &#43; &#91; &#93; &#35; &#124; &#33; &#92;`.
    - `2*3*4` renders as `234` if raw.
    - Backslash escapes work for most of these, but **not** `\~` or `\=` (the backslash prints), and `\[x\]{.faint}` still leaks the faint mark.
  - At line start, also escape `-` as `&#45;`, and `1.` as `1&#46;` or `1&#41;`.
    - `---` becomes a rule.
    - `1)` becomes `1.`.
  - Strip leading whitespace, because 4 or more spaces become code.
  - Escape `[` in `[x]: url`, which is silently swallowed as a link definition.
  - `![a](b)` alone on a line becomes an Image block.
- **Fences are the dangerous case.** A raw ``` or `~~~` line opens a fence and swallows all later `end_slide`s. I measured 1 slide instead of 2. Use `&#96;` and `&#126;`.
- **Notes.** Always emit `<!-- speaker_note:` / text / `-->`.
  - Replace any `-->` in the text with `--&gt;`. A mid-note `-->` truncates the note and leaks the following lines into the slide body (verified).
  - A line in the note that is a whole directive also ends it.
  - The notes view renders markdown: tags are stripped and entities decode. Use the same entity escaping and blank-line paragraphs.
  - Decode XML entities such as `&apos;` before re-escaping.
- **Characters.** Curly quotes, em dashes, `·`, `…`, emoji and CJK render unchanged, with no smartypants.
- **Titles never wrap.** A 98-char title overflowed by 27 columns at 80. `cw` is 72, 92 and 110 at 80, 100 and 120 columns. Demote long titles to a body paragraph.
- **`title_size: 2` is near-useless.** It needs about 12 or fewer characters at 80 columns (15 at 100, 18 at 120). `’` has no glyph and falls back with a warning.
- **Columns.** There is no hard cap on column count.
  - I tested up to 8. 5 fit at 80 columns, 6 overflow by 2, and 8 overflow at both 80 and 100.
  - A `##` heading carries a `▌ ` prefix, which wrapped "NEXT QUARTER" in the 4-up. Use `**bold**`.
- **Footer.** With `author` but no `title`, the footer shows a stray leading `  ·  Jon Bowman`.
- **Dropped or approximated.**
  - The "KEYNOTE" brand eyebrow.
  - Slide 6's four coloured bars (their heights and hex colours).
  - Slide 7's progress rail (46% fill) and coloured markers.
  - The slide 5 dot shapes, which become `*` bullets.
  - The big decorative `“`, which becomes inline curly quotes.
  - All fonts and colours.

## 3. Recommended design changes
- Don't use front-matter `title:` for the converter's cover. Emit a normal `jump_to_middle` slide so its notes survive.
- Build one escape function with the §2 rules and unit-test it, including one test per leading-construct case. Apply it to body text and notes.
- Map eyebrow to `subtitle`, a small-text grid to `column_layout` (one row at a time, plus a spacer), and a stat grid to `#` or bold plus caption.
- Guard the output:
  - Demote titles longer than about 70 chars.
  - Never emit `title_size`.
  - Cap columns at 4, or split into more rows.
- Optionally run `-check -w 80 -h 24` on the result and warn on overflow.

## 4. Not validated
- **Real terminal rendering.** `-dump` shows layout only. I couldn't judge colour or the look of `#` stats.
- **Notes view.** I ran it only partly in a pty, so the notes behaviour comes from `parse.go` and two snapshots.
- **Images, pauses and other decks.** The sample has no images, and I tested only one deck.
