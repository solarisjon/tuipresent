# HEURISTICS report: font-size/position fallback on the placeholder-less sample

Scratch: `/tmp/pptx-validate/heuristics/` (`extract.py`, `classify.py`, `evaluate.py`, `mutate.py`, `emit.py`).

## 1. Verdicts
- **Rules recover structure on the sample: PASS-WITH-CAVEATS.** 8/8 slides, 64/64 fields match my reading of the LibreOffice render. I wrote the rules after seeing all 8 slides, so that is a ceiling, not a generalisation estimate.
- **Thresholds relative to slide size: PASS.** Half-size and 4:3 rescales both give 64/64.
- **Emitted deck is sensible: PASS.** `-check` gives one warning (slide 3 subtitle, below).
- **"Keynote export" premise: FAIL.** `core.xml` says PptxGenJS. Shapes are named "Shape n"/"Text n", with 1 run per paragraph and explicit `sz` everywhere. This is clean generator output, not Keynote/Canva/Google.

| Slide | Human reading | Rules |
|---|---|---|
| 1 | eyebrow pill, title, subtitle, 2-line byline | exact |
| 2 | eyebrow, title, 2×2 cards (num/title/desc) | exact |
| 3 | section: eyebrow, title, subtitle | exact |
| 4 | quote glyph, quote, name, role; no title | exact |
| 5 | eyebrow, title, 3 bullets | exact |
| 6 | eyebrow, title, 4 stat cards | exact |
| 7 | eyebrow, title, 4 label+text columns | exact |
| 8 | title, subtitle, "name · email" row | exact |

## 2. Findings
- **Quote before title.** The quote is 5.4%H, and titles are 6.3–6.7%H. Only the 16.7%H glyph separates them. Naive "largest font" picks `“` as title on slide 4 (7/8).
- **Numeric text can't be a title.** On slide 2 the title is 54pt and "01" is 48pt (ratio 1.125), so size tolerance alone doesn't protect it.
- **Non-text shapes carry structure.** Cards are a filled rect containing ≥2 text boxes. Bullets are small filled squares left of ≥2 same-size lines. Dropping decorative shapes gives 60/64 (slides 2 and 5 lose structure).
- **Slide 6 bars are decoration.** Heights (360/432/275/212pt) don't track 6.5/72/140/31. Never infer a chart.
- **Inherited font size is the worst failure.** With `sz` removed, 37/64.
- **Box-extent gaps are fragile.** Boxes 2× taller give 48/64. Using title.top − eyebrow.top ≤ 1.5·T gives 58/64. Subtitle still breaks, so use y-order.
- **ALL-CAPS carries the eyebrow rule.** Mixed case gives 50/64.
- **Tight boxes flatter the column rule.** Slide 6 numbers are left-aligned in text-width boxes while captions are centred. Matching left-edge or centre within 0.01W works. Boxes 1.3× wider give 62/64.
- **z-order is mostly reading order.** Shuffled: 62–63/64.
- **Cover, section and closing are one structure:** eyebrow? + title + subtitle? + body, plus `jump_to_middle`. "First text top ≥ 0.2H" separates centred slides (0.26–0.37H) from top-anchored ones (0.09H).
- **Subtitle never wraps.** Slide 3's 107 chars overflow by 15 cols at 100 wide. Slide 8's 91 fit.
- **Eyebrow has no tuipresent slot.** Use a bold first body line, or drop it.
- **Sensitivity (one threshold at a time).** Tightest: `centred_top` (×0.5–×1.2), `glyph_min` (up to ×1.5). Next: `eyebrow_max_ratio`, `sub_gap`, `marker_max` (floor ×0.8). The rest tolerate ×0.4–×8.
- **Font sizes.** 14 distinct in 8 slides (2–5 per slide), 8 after a 10% merge. I need about 4 per-slide ranks (title > subtitle/body > caption, plus eyebrow), not absolute levels. One deck only, so "typical" is unmeasured.

## 3. Recommended changes
1. Resolve inherited `sz`/`algn` (master, layout, `defaultTextStyle`) before any heuristic. If unresolved, emit plain paragraphs and a warning.
2. Fallback = 7 predicates: quote glyph → title → eyebrow → subtitle → card/column groups → bullet markers → rows. No separate cover/section/closing/stat rules (stat and timeline emit identically as columns).
3. Prefer top-to-top distance and y-order over box-bottom gaps.
4. Subtitle only if ≤ ~85 chars, else a paragraph.
5. Collect ≥3 real Keynote/Google/Canva decks and refit with leave-one-out before freezing thresholds.

**Refuse to guess (plain paragraphs + warning):**
- Title-size ties.
- Column groups whose templates differ, or more than 5 clusters.
- Connector/diagram slides.
- Charts.
- Mixed-size multi-paragraph shapes.
- Slides with no resolvable sizes.
- Overlapping text boxes.

## 4. Not validated
- Real Keynote/Canva/Google output (none available).
- Groups (`chOff`/`chExt`): the extractor handles them, but the sample has no `grpSp`.
- Pictures, tables and charts (none in the sample).
- Multi-run paragraphs and `a:br` (none in the sample). `&amp;` parsed fine.
- Rotation, RTL, autofit overflow.
- Rendering in PowerPoint or Keynote (LibreOffice only).
- 4:3 was simulated by rescaling.
