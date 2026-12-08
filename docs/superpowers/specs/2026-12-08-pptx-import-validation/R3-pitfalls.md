# PITFALLS: can stdlib `archive/zip` + `encoding/xml` read .pptx reliably?

Probes: `/tmp/pptx-validate/pitfalls/` (`order_probe.py`, `goprobe/main.go`, `img/`; throwaway).

## 1. Verdicts
- **Stdlib is enough: PASS-WITH-CAVEATS.** pandoc's pptx reader needs only zip, XML and rels (`Readers/Pptx/{Parse,Slides,Shapes}.hs`, jgm/pandoc main, 4377782). Go needs the guards below.
- **Slide order from `sldIdLst` + rels: PASS.** The sample can't discriminate (filename order equals real order). In a copy I mutated (reversed `sldIdLst`), filename order diverged and the rels route stayed correct.
- **Notes via slide rels: PASS.** Sample: 8/8 `slideN→notesSlideN`. Swapped rels in a mutated copy returned the right notes only via rels.
- **Title vs body without layout/master: PASS-WITH-CAVEATS.** pandoc reads the slide's own `<p:ph type=title|ctrTitle>`. It reads layout/master only to inherit bullets.
- **"Hard parts are known": PASS-WITH-CAVEATS.** The items below were new.
- **Sample is representative: FAIL.** `core.xml` says `dc:creator=PptxGenJS`; it is not Keynote output.

## 2. Findings (most important first)
- **PptxGenJS sample quirks.** `app.xml` falsely claims PowerPoint. Zip is all STORED with directory entries. `[Content_Types].xml` lists `slideMaster2..8`, which don't exist. Resolve by rels only; skip names ending `/`.
- **Fallback heuristic fails here.** 6/8 slides have a small kicker above the title ("AGENDA"), so topmost≠title. Slide 4's largest font is a 135pt decorative `“`, so largest≠title. "Largest font, ≥2 chars" gets 8/8. Bullet-like items are separate text boxes plus a dot shape, with `buNone` and no `lvl`. Some shapes sit at negative offsets.
- **Typed `encoding/xml` loses order.** `<a:p>` with r,br,fld,r gave R=2 Br=1 Fld=1 (order lost). Use a token walk or `xml:",any"`. `<a:t>` spaces survive without `xml:space`, so don't trim per run.
- **`mc:AlternateContent`:** absent from the sample, but a typed `spTree` silently drops it (probe: 3 shapes, 2 seen). pandoc takes the first understood `Choice`, else `Fallback`.
- **`a:fld`:** in the sample only in notes (`slidenum`×8) and the notes master. Naive "all `a:t`" notes read returns `"…text | 1"`. Take only `ph type="body"`. In slides, treat `a:fld` like a run.
- **Strict OOXML yields silent zero matches.** Transitional-URI tags matched 0 elements under `purl.oclc.org/ooxml/...`. Detect and fail loudly. Match rel Types by suffix, as pandoc does. (Strict is Office 2013+; secondary source fileformats.org.)
- **Zip safety.** `archive/zip` accepts `../../evil.png` and `..\x` names (`ErrInsecurePath` only under `GODEBUG=zipinsecurepath=0`; probe err=nil). A 64 MiB bomb of 66 KB (1011:1) opens fine. Go caps reads at the declared size (`reader.go:301`), but that size is attacker-set. Never join entry names into paths; name outputs `imageNN.<sniffed-ext>`; `path.Clean` rel Targets and reject escapes; `LimitReader` plus total/entry-count caps.
- **Other tools.** markitdown and pptx2md sort by (top,left); pandoc uses `spTree` order, flattening groups in place. markitdown ignores levels/bullets. pandoc maps `lvl`/`buAutoNum` to nested/ordered lists, keeps hidden slides (class `hidden`) and resolves links via rels. It silently drops pictures with a missing rel; markitdown fakes a `.jpg` name. LibreOffice has no Impress text/markdown filter. Marp has no pptx import.

**Images (macOS tests):**
- PNG/JPEG/GIF: emit directly. Sniff magic bytes with `image.DecodeConfig`; the sample declares `image/jpg`.
- SVG: PowerPoint 2016+ stores a PNG fallback in `a:blip r:embed` and the SVG in `asvg:svgBlip` ([MS-ODRAWXML]; markitdown docstring). Use the PNG.
- EMF/WMF: `sips` and `rsvg-convert` fail (`sips` prints a path but exits 13 with no file). `soffice --convert-to png` works (~1 s) but gives an uncropped 816×1056 page.
- TIFF/BMP: `sips` converts to PNG (tested). Go stdlib can't decode either. WebP/HEIC: `sips` lists them readable; not exercised.

## 3. Recommended changes
- Use `spTree` order with groups flattened; reserve geometry for the fallback layer.
- Fallback title: largest font, ≥2 chars, skip off-slide boxes.
- Treat body/obj placeholder paragraphs as bullets unless `buNone` (avoids reading the master; untested on a real PowerPoint deck).
- Images: default skip + warn for EMF/WMF/TIFF/BMP/WebP/HEIC, with an HTML comment and the alt text in the deck, a stderr summary, and exit 0.
- Optional opt-in flag: `exec.LookPath` shell-out (`sips` for TIFF/BMP, `soffice` for EMF/WMF with trim), a timeout, and `DecodeConfig` verification of the output.
- Add fixtures: a real Keynote/PowerPoint/Google/Canva export, plus synthetic reordered, Strict and mc-wrapped decks.

## 4. Not validated
- Real Keynote, Google and Canva exports: no sample, so their media types and placeholder use are unknown.
- WebP/HEIC in real decks, vertical text (`vert=`), `buAutoNum`, tables, charts, SmartArt: none in the sample.
- encoding/xml entity-bomb behaviour: not tested.
- Which pandoc release first shipped the pptx reader (it is marked alpha): not checked.

## Sources
pandoc: pandoc.org/MANUAL.html, github.com/jgm/pandoc/tree/main/src/Text/Pandoc/Readers/Pptx · markitdown: github.com/microsoft/markitdown (`_pptx_converter.py`, PRs 1104, 1161) · pptx2md: github.com/ssine/pptx2md (`parser.py`) · LibreOffice: help.libreoffice.org/latest/en-US/text/shared/guide/convertfilters.html · Marp: github.com/marp-team/marp-cli/releases/tag/v4.1.0 · SVG: learn.microsoft.com/en-us/openspecs/office_standards/ms-odrawxml · Media types and Strict: fileformats.org/document/presentation/pptx/media/ and /strict/ · Go zip: pkg.go.dev/archive/zip, golang/go#25849
