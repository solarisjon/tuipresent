# Sharing and export

Turn a deck into something you can send: an animated recording (GIF, MP4 or WebM) or one image per slide (PNG or SVG), and from the images a PDF. tuipresent adds no dependencies for this. It writes the input and shells out to two Charm tools, and `-dry-run` shows what would happen without either installed. The last section, [Converting from PowerPoint](#converting-from-powerpoint), goes the other way: it turns a `.pptx` into a deck.

| You want | Mode | Tool |
|----------|------|------|
| A recording that steps through every slide and pause | `-export tape` (write the script) or `-export vhs` (write it and record) | [VHS](https://github.com/charmbracelet/vhs) |
| One PNG or SVG per slide | `-export freeze` | [Freeze](https://github.com/charmbracelet/freeze) |
| A PDF | `-export freeze`, then combine the PNGs (below) | ImageMagick, img2pdf or similar |

## Record a GIF or video with VHS

Install VHS (it also needs `ttyd` and `ffmpeg`; the Homebrew formula pulls them in):

```sh
brew install vhs
# or: go install github.com/charmbracelet/vhs@latest
```

Generate a tape and look at it first:

```sh
tuipresent -export tape deck.md                 # print the tape to stdout
tuipresent -export tape -out deck.tape deck.md  # or write it (the name must end in .tape)
vhs deck.tape                                   # records deck.gif
```

Or do it all in one step. This writes `deck-recording/deck.tape` and runs `vhs` inside that directory, so `deck.gif` lands next to it:

```sh
tuipresent -export vhs deck.md
tuipresent -export vhs -out recordings -format mp4 -w 100 -h 30 deck.md
```

The tape:

- sets the font, padding, a pixel size computed from `-w` x `-h` (default 100x30) and a VHS theme made from the deck's theme colors;
- starts `tuipresent -watch=false -progress=false -mouse=false -images=blocks deck.md` out of sight (`Hide` and `Show`), so the recording opens on the first slide;
- rests on each slide, presses `Right` for every pause step and slide, and finally `q`. The rest per step is 2 s plus 100 ms per word on the fully revealed slide (at most 10 s, shared between the slide's steps, never under 1 s so a transition can finish). `-dwell 3s` replaces that with a fixed time for every step;
- passes your `-theme`, `-background` and `-transition` on to the presenter. Open the tape in an editor to tweak anything else: timings, `Set FontSize`, `Set Theme`, extra `Sleep`s.

The recording is the real presenter, so transitions and pause fades are in it. `-images=blocks` keeps pictures as half-blocks, which VHS's terminal can draw (it cannot show kitty graphics).

`+exec` blocks do not run by default. With `-exec`, the tape types `e` on the last step of each slide that has one and waits 2 s for the output. That executes the deck's code when you record, so only do it for a deck you trust.

Pick the format with `-format gif` (default), `mp4` or `webm`. The tape's first lines (`Output`, `Set`) are plain VHS settings, so see the VHS README for everything else, such as `Set Framerate`.

## Export slide images with Freeze

```sh
brew install charmbracelet/tap/freeze
# or: go install github.com/charmbracelet/freeze@latest

tuipresent -export freeze -out slides deck.md
tuipresent -export freeze -out slides -format svg -w 100 -h 30 deck.md
```

For each slide this writes `slide-NN-title.ansi` (the frame with its colors, exactly what `-dump` prints, in the fully revealed state) and runs `freeze --language ansi ... --output slide-NN-title.png slide-NN-title.ansi` inside the out directory. Everything is rendered with the theme painted into every cell (as `-background paint`), so the images look the same whatever your terminal is. Use `-theme` to export in another theme and `-w`/`-h` for the size; `-check` the deck at that size first. `-out` defaults to `<deck>-slides`. Keep the `.ansi` files to re-run Freeze with your own options (`freeze --help`), or delete them.

`+exec` output is empty unless you pass `-exec`, which runs the deck's code first (only for a deck you trust). Pause steps are not exported separately; each slide is shown with all its content revealed.

### Combine the images into a PDF

Freeze writes PNG, SVG and WebP, not PDF, so combine the slide images with another tool. The zero-padded names sort in slide order:

```sh
magick slides/slide-*.png deck.pdf        # ImageMagick
img2pdf slides/slide-*.png -o deck.pdf    # img2pdf (pip install img2pdf)
```

For vector PDFs, export with `-format svg` and convert each page with `rsvg-convert -f pdf`, then join them with `pdfunite` or `qpdf`.

## Dry runs and safety

- `-dry-run` prints the tape, or the `freeze` commands and file names, and writes and runs nothing. It works without VHS or Freeze installed (a missing Freeze is mentioned on stderr).
- Without `-dry-run`, a missing `vhs` or `freeze` stops before anything is written, with an install hint and exit status 1.
- Generated file names are `slide-NN-` plus the slide title reduced to `a-z0-9-` (at most 40 characters), so a title can never contain a path. Files are only written inside the `-out` directory. tuipresent refuses to write through a symlink or over a directory, and refuses an `-out` that is an existing file. For `-export tape`, `-out` must be a file ending in `.tape`.
- Existing regular files in the out directory with the same names are replaced; nothing else is touched.
- `-export` cannot be combined with `-check`, `-dump` or `-notes`.

## Verify live

The tape's pixel size assumes a cell of 9.6 x 19.2 px at font size 16, and the Freeze options (`--font.size`, `--line-height`, `--padding`, `--background`) assume current Freeze. If a recording is cropped or has extra margin, edit `Set Width`, `Set Height` or `Set FontSize` in the tape. See the [reference](reference.md#sharing-and-export) for every flag.

## Converting from PowerPoint

`-import` goes the other way: it reads a `.pptx` and writes a tuipresent deck that you can edit, check and present like any other. It keeps the words, not the look. It needs no other tool, and PowerPoint need not be installed.

```sh
tuipresent -import quarterly.pptx                # writes quarterly.md and quarterly_assets/
tuipresent -import quarterly.pptx -out talk.md   # another path: talk.md and talk_assets/
tuipresent -import quarterly.pptx -theme nord    # also writes theme: nord into the front matter
tuipresent -import quarterly.pptx -dry-run       # print what would be written, touch nothing
```

### What you get

- `quarterly.md`: the deck. Without `-out` it is named after the input and written to the current directory.
- `quarterly_assets/`: the pictures, next to the deck, named `image01.png`, `image02.jpg` and so on. The deck refers to them by relative path, so keep the folder beside it.
- A summary line on stdout, and one line per warning on stderr.

The first slide is an ordinary slide, not a generated cover: the import writes no `title:`, `author:` or `date:`. The only front matter it ever writes is `theme:`, and only when you pass `-theme`. Without `-force`, an existing deck or assets directory is an error. With `-force` only the files the import writes are replaced, and nothing is deleted. The deck is written last, through a temporary file, so a failed import never leaves half a deck.

### What is converted, and what is not

Converted:

- Titles, and subtitles (a one-paragraph subtitle of up to 72 cells; anything longer is a paragraph).
- Bullet and numbered lists, with their nesting, and plain text boxes.
- Tables, as pipe tables with the first row as the header.
- Pictures, with a width taken from the size they had on the slide.
- Speaker notes, one note per slide.
- Bold, italic, strikethrough and external links.
- Title and section-header slides, which become centered slides, and two-column layouts, which become columns.

Not converted:

- Fonts, colors, shapes, gradients, animations and slide transitions. The PowerPoint theme is not turned into a tuipresent theme; use `-theme`.
- Charts, SmartArt and OLE objects (skipped with a warning). Video is not recognised; its poster frame comes through as a picture.
- Hidden slides, skipped with a warning along with their notes. There is no option to include them.
- Footers, dates and slide numbers.
- Picture alt text. The width option takes its place.
- Legacy `.ppt` files, Strict OOXML files and password-protected files. They are refused; save a regular `.pptx` and try again.

A title over 72 cells would overflow, so it becomes a bold paragraph on an untitled slide, with a warning. An empty title leaves the slide untitled, also with a warning. Text is never promoted to a title.

Pictures in PNG, JPEG and GIF are copied as they are, and an SVG picture is replaced by the PNG that PowerPoint stores with it. EMF, WMF, TIFF, BMP, WebP and HEIC are copied and referenced, with a warning, but tuipresent cannot draw them and shows a labelled box. Convert such a file to PNG yourself and change the path in the deck.

Special characters in slide text are escaped so they show as typed. You will see entities such as `&#42;` (a literal `*`) and `&lt;` in the deck. Leave them; they are ordinary markdown.

The full list is in the [reference](reference.md#importing-from-powerpoint).

### Warnings and exit codes

Each warning is one line, `slide N: message`, sorted by slide. It says what was skipped, demoted or guessed. N is the slide's position in the `.pptx`, counting hidden slides, in every warning, so it can be higher than the slide's position in the deck (running `-check` on the result numbers by deck position).

After converting, the import also measures the new deck the way `-check` does, at `-w` by `-h` (default 100x30), and adds a `slide N: overflows ...` line for each slide that does not fit. These never change the exit status.

| Exit | Meaning |
|------|---------|
| 0 | The deck was written. Warnings are allowed. |
| 1 | The file cannot be converted (not a zip, a legacy `.ppt`, password-protected, Strict OOXML, no slides, over a safety limit); the theme is unknown; the output exists and `-force` was not given (an existing assets directory only counts when the deck has pictures); the output directory does not exist; `-out` is the input file; a write fails; or the deck failed the import's own check. |
| 2 | Usage error, including `-import` combined with `-check`, `-dump`, `-export`, `-notes`, `-install-skill` or `-print-skill`. |

The import's own check parses the deck it wrote and compares the slide count and the number of slides with notes against what it meant to write. If they differ, the converter has a bug (an unescaped code fence is the usual cause). The deck is still written, an `internal error` line says what differs and asks for a bug report, and the exit status is 1.

### Check and fix the result

A converted deck is a draft. Check it the way you check one you wrote:

```sh
tuipresent -check -w 80 -h 24 quarterly.md
tuipresent -dump -w 80 -h 24 quarterly.md | less -R
tuipresent quarterly.md                          # present it; it reloads when you save
```

Then work through the warnings:

- **`overflows`**: split the slide or cut text. PowerPoint slides are usually denser than a terminal slide; see [Designing for the terminal](authoring.md#designing-for-the-terminal).
- **A skipped chart or SmartArt**: export it from PowerPoint as a PNG and add an image line, or redraw it as a text chart.
- **An image that shows a labelled box**: convert the file to PNG and change the path.
- **A slide you cannot account for**: read it in `-dump`. Slides made of loose text boxes are the ones most likely to need a hand.
- **No cover**: add `title:` to the front matter if you want one. That adds a slide at the front.

Do not run the import again with `-force` over a deck you have edited; it replaces the deck. Import to another path with `-out` instead.

### How far to trust it

The converter is new. Slides built from PowerPoint's own title and content placeholders go through a simple mapping. It was tested on small files built for the purpose and opened in LibreOffice, not PowerPoint, so there may be differences. Vertical and right-to-left text, merged table cells and placeholder decks from Google Slides or Keynote have not been tested.

Slides with no text placeholders, such as decks generated by a script or exported from a design tool, go through a layout-guessing layer. It is **experimental**. It reads font sizes and positions to find a title, an eyebrow line, a subtitle, columns, bullet markers and quote slides, and its thresholds were fitted to one deck made with PptxGenJS. It has not been tried on exports from Keynote, Canva or Google Slides. When it cannot decide, it writes the text as plain paragraphs in reading order and warns, rather than guess.

### Worked example

`quarterly.pptx` is a made-up deck of five slides: a title slide, a bullet slide with a speaker note, a hidden slide, a slide with a chart, and a slide with a picture. It uses PowerPoint's own placeholders.

```sh
tuipresent -import quarterly.pptx
```

```text
wrote quarterly.md: 4 slides, 2 warnings, 1 image (quarterly_assets/)
```

stderr carries two more lines, `slide 3: ...` and `slide 4: ...`. The first says the hidden slide was skipped; the second says the chart was skipped. Slide 4 in the `.pptx` is slide 3 in the deck, because the hidden slide before it is gone. `quarterly.md` is:

```markdown
<!-- jump_to_middle -->

Quarterly Review
===

<!-- subtitle: Engineering · Q3 -->

<!-- end_slide -->

Highlights
===

* **Latency** down 18%
  * p99 under 200 ms
* Two incidents, both closed

<!-- speaker_note:
Lead with the latency number.
-->

<!-- end_slide -->

Latency by region
===

* West is slowest

<!-- end_slide -->

Architecture
===

![image:width:60%](quarterly_assets/image01.png)
```

`quarterly_assets/` holds `image01.png`. The title slide is centered, its subtitle became a `subtitle` directive, and the nested bullet kept its level. The chart is gone and only its slide's bullet is left. Now check it:

```sh
tuipresent -check -w 80 -h 24 quarterly.md
# quarterly.md: 4 slides fit 80x24
```

The chart slide needs a hand. Replace the bullet with a text chart, using the numbers from the original:

````markdown
Latency by region
===

```text
West  190 ms  ██████████████████▉
East  120 ms  ███████████▉
```
````

Save, and `tuipresent quarterly.md` reloads in place if it is already open.
