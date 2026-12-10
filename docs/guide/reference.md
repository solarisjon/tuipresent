# Reference

Every command-line flag, key, front-matter key, theme, directive and layout number in tuipresent, in tables. This page is the complete reference and is derived from the source code; `go test ./internal/docscheck` fails if it misses a flag, directive, transition or theme, or if its layout numbers drift. For explanations and examples see [Authoring](authoring.md) and [Presenting](presenting.md).

## Contents

- [Command line](#command-line)
- [Warnings and errors](#warnings-and-errors)
- [Key bindings](#key-bindings)
- [File format](#file-format)
- [Front matter](#front-matter)
- [Themes](#themes)
- [Directives](#directives)
- [Slide titles](#slide-titles)
- [Text styles](#text-styles)
- [Callouts](#callouts)
- [Speaker notes](#speaker-notes)
- [Images](#images)
- [Code line highlights](#code-line-highlights)
- [Executable code blocks](#executable-code-blocks)
- [Transitions](#transitions)
- [Pause fade](#pause-fade)
- [Sharing and export](#sharing-and-export)
- [Importing from PowerPoint](#importing-from-powerpoint)
- [Layout](#layout)
- [Timings](#timings)

## Command line

```sh
tuipresent [flags] deck.md
tuipresent -themes
tuipresent -install-skill [-agent claude,pi,codex,opencode,crush|all] [-skill-dir project|user|DIR] [-force]
tuipresent -print-skill
tuipresent -import deck.pptx [-out DECK.md] [-theme NAME] [-force] [-dry-run] [-w N] [-h N]
```

Exactly one deck file is required (except with `-themes`, `-version`, `-install-skill` and `-print-skill`); with `-import` it is the `.pptx` to convert. Flags may come before or after the deck (`tuipresent deck.md -theme nord`); a bare `--` ends them. Boolean flags take `-flag` or `-flag=false`.

| Flag | Default | Description |
|------|---------|-------------|
| `-slide N` | `1` | Slide to start on, 1-based. The generated cover counts as slide 1. Out-of-range values are clamped. |
| `-transition KIND` | | Default transition: `slide`, `wipe`, `cover`, `dissolve`, `none`. Overrides front matter `transition`; per-slide directives still win. An unknown kind acts as `slide` and warns. Still applies after a reload. |
| `-theme NAME` | | Render in this theme instead of the front matter's: a built-in name (or alias) or a `.yaml`/`.yml` theme file. Replaces the deck's theme name, path and inline overrides but keeps its `background` setting. Still applies after a reload. With `-import`: written as `theme:` in the converted deck's front matter. |
| `-background MODE` | | `paint` draws every cell on the theme's background; `terminal` uses the terminal's own. Overrides front matter. Any other value is a usage error. |
| `-version` | `false` | Print `tuipresent v1.0.0-rc1 (commit abc1234, built 2026-..., go1.27.4)` and exit; no deck needed. Release builds inject the version with `-ldflags "-X main.version=..."`; without it the version is `dev` (or the module version under `go install pkg@version`) and the commit and date come from the build's embedded VCS info when there is any. |
| `-themes` | | Print the built-in theme names, each marked `light` or `dark` with a one-line color swatch, and exit. |
| `-fade` | `true` | Fade in content revealed by a pause. `-fade=false` makes every reveal instant, overriding the deck. |
| `-progress` | `true` | Show deck progress in the terminal tab (OSC 9;4; in Rex, an OSC 7501 status record), updated on every slide change and cleared on exit. `-progress=false` turns it off, overriding the deck. Never used with `-dump`, `-check` or when stdout is not a terminal. |
| `-resume` | `true` | Tell the terminal how to reopen the deck on the current slide after a restart (OSC 7577, used by Rex; see [Rex](#terminal-integration)). Only sent when the terminal offers a resume token and stdout is a terminal outside tmux and screen. `-resume=false` turns it off. |
| `-links MODE` | `auto` | Clickable links (OSC 8): `auto` when stdout is a terminal that is not `dumb`, the Linux console or macOS Terminal.app; `on` forces them; `off` prints link text followed by its dimmed URL. `-dump` and `-check` always use the `off` form. |
| `-watch` | `true` | Reload the deck (and its custom theme file) when the file changes. `-watch=false` disables it (`r` still reloads). |
| `-mouse` | `true` | Mouse navigation: click the left/right third for back/forward, wheel to step, click a card in the overview. `-mouse=false` leaves the mouse to the terminal (text selection). |
| `-notes` | `false` | Show the speaker-notes view instead of the slides. It follows a presenter of the same deck in another terminal. |
| `-images MODE` | `auto` | `auto`: kitty graphics in kitty/ghostty, the iTerm2 protocol in iTerm2/WezTerm, sixel in foot (never inside tmux/screen), half-blocks elsewhere. `kitty`, `iterm2`, `sixel`: force that protocol. `blocks`: force truecolor half-blocks. `off`: draw a `[image: alt]` box. `-dump` and `-check` always use half-blocks unless `off`. |
| `-check` | `false` | Report slides that overflow a `-w` x `-h` screen, then exit. No TTY needed. |
| `-dump` | `false` | Print every slide at every pause step to stdout, then exit. No TTY needed. |
| `-w W` | `100` | Screen width for `-check` and `-dump`; with `-import`, for the overflow check run on the converted deck |
| `-h H` | `30` | Screen height for `-check` and `-dump`; with `-import`, for the overflow check run on the converted deck |
| `-exec` | `false` | With `-check`, `-dump` or `-export freeze`: run every `+exec` block first, so its output is measured and shown. With `-export tape` or `vhs`: the recording presses `e` on slides with exec blocks. Executes the deck's code. |
| `-export MODE` | | Share the deck: `tape` (print or write a VHS tape), `vhs` (write the tape and run `vhs`) or `freeze` (one image per slide via `freeze`). See [Sharing and export](#sharing-and-export). Cannot be combined with `-check`, `-dump` or `-notes`. |
| `-out PATH` | | With `-export`: the `.tape` file (`tape`, default stdout) or the output directory (`vhs`: `<deck>-recording`; `freeze`: `<deck>-slides`). With `-import`: the output deck, default `<input stem>.md` in the current directory. |
| `-format FMT` | | With `-export`: `gif` (default), `mp4` or `webm` for `tape` and `vhs`; `png` (default) or `svg` for `freeze`. |
| `-dry-run` | `false` | With `-export`: print the tape or the `freeze` commands and write and run nothing. Needs neither tool installed. With `-import`: print what would be written and touch nothing. |
| `-install-skill` | `false` | Write the agent skill (`SKILL.md` plus `references/GUIDE.md`, `LANGUAGE.md`, `EXAMPLES.md`, `frontmatter.schema.json`) into the skill directory and exit; no deck needed. The files are built into the binary. Never overwrites without `-force`, never writes through a symlink. See [Working with an agent](../../README.md#working-with-an-agent). |
| `-agent LIST` | `claude` | With `-install-skill`: the agents to install for, comma-separated, or `all`: `claude`, `pi`, `codex`, `opencode`, `crush`. Claude Code gets `.claude/skills/tuipresent-deck`; the others read the shared `.agents/skills/tuipresent-deck` and share one copy. Nothing is written unless every directory can be. An unknown agent, or `-agent` with a `-skill-dir` directory, is a usage error (exit 2). See [Working with an agent](../../README.md#working-with-an-agent). |
| `-skill-dir WHERE` | `project` | With `-install-skill`: `project` (the current directory) or `user` (your home directory), each holding `.claude/skills/tuipresent-deck` and/or `.agents/skills/tuipresent-deck` as `-agent` says; or a directory, which becomes the skill directory itself and should be named `tuipresent-deck` (anything else prints a warning: Crush skips a skill whose name does not match its directory). |
| `-force` | `false` | With `-install-skill`: replace existing skill files (regular files only). With `-import`: overwrite an existing output deck and assets; only the files the import writes are replaced, and nothing is ever deleted. |
| `-print-skill` | `false` | Print the skill's `SKILL.md` to stdout and exit, for agent runtimes that take a single instruction file. Doc paths point at `references/`; install with `-install-skill` to get those files too. |
| `-dwell D` | auto | With `-export tape` or `vhs`: rest D (such as `3s`) on every slide and step instead of 2 s plus 100 ms per word (at most 10 s per slide, at least 1 s per step). |
| `-import` | | Convert the `.pptx` file given as the input into a tuipresent deck, then exit. Writes `DECK.md` and the images it uses to `<output stem>_assets/`; presents nothing. Cannot be combined with `-check`, `-dump`, `-export`, `-notes`, `-install-skill` or `-print-skill` (usage error, exit 2). Uses `-out`, `-theme`, `-force`, `-dry-run`, `-w` and `-h` as their rows say. See [Importing from PowerPoint](#importing-from-powerpoint). |

`-check` output and exit status:

```text
deck.md: 12 slides fit 100x30                         exit 0
deck.md: slide 4 overflows 100x30 by 3 rows, 0 cols   exit 1 (one line per slide)
```

`-dump` prints a header before each frame, then exactly `-h` lines of exactly `-w` cells (with ANSI colors):

```text
=== slide 2 step 1/3 ===
```

Exit statuses: `0` success; `1` when the deck can't be read or parsed, its custom theme is invalid, or `-check` found an overflow; `2` for a usage error (no deck, more than one, unknown `-images` mode, bad `-background`, bad `-export` mode or `-format`).

`-import` has its own statuses, listed under [Importing from PowerPoint](#importing-from-powerpoint).

## Warnings and errors

Problems tuipresent can recover from are **warnings**: the deck still loads and renders, with a fallback. With `-check` and `-dump` each one is printed to stderr as `deck.md: warning: ...` (the exit status doesn't change); while presenting they show on the status line (the bottom row) for 6 seconds, at start and after every reload. The `-notes` view lists them too, without a timeout, since it has no status line.

| Warning | Fallback |
|---------|----------|
| Unknown theme name (with a "did you mean" suggestion) | `dark` |
| Unknown key, `extends`, or a nested (non-scalar) value in the front-matter theme mapping; unknown or nested key in a theme file | Ignored |
| Unknown `code_style` | The base theme's style |
| Theme `background` other than `terminal` or `paint` | `terminal` |
| Theme with both `name` and `path` | The path |
| Unknown transition kind: front matter, `-transition`, or a `transition:` directive (with its line number) | `slide` |
| Code fence line highlights: a bad item, a line past the end of the block, an empty group, or an unclosed `{` (with the fence's line number) | The item or group is skipped (a range past the end is clipped); a fence with no usable group is plain code |
| Unknown `title_style`: front matter, or a directive (with its line number) | `rule` |
| Unknown `title_size`: front matter, or a directive (with its line number) | `1` |
| `title_size` 2 or 3 on a title with a character the block font lacks, or wider than the slide (printed by `-check` and `-dump` for their width; not shown while presenting) | The normal title |
| Multi-line `speaker_note` with no closing `-->` (with its line number) | The note ends before the next `<!-- end_slide -->`, or at the end of the file |

**Errors** stop the deck from loading: invalid front-matter YAML, a deck with no slides, and an invalid custom theme (unreadable theme file, a color that isn't `#rgb`/`#rrggbb`, an empty color, or `extends` naming an unknown theme). At startup they exit 1; during a reload the old deck stays up and the error shows on the status line until the next good save.

Everything else, such as a misspelled directive or a missing image, is silent. Read `-dump` to catch it.

## Key bindings

Presenter (the default view):

| Key | Action |
|-----|--------|
| `→` `l` `space` `n` `j` `↓` `enter` `pgdown` | Next step; on the last step, next slide |
| `←` `h` `p` `k` `↑` `backspace` `pgup` | Previous step; on the first step, previous slide at its last step |
| `g` `home` | First slide, first step |
| `G` `end` | Last slide, first step |
| `o` | Open or close the slide overview grid |
| `0`-`9` then `enter` | Jump to that slide number (`backspace` erases a digit, `esc` cancels, a leading 0 is ignored, numbers past the end clamp to the last slide) |
| `e` | Run the `+exec` blocks revealed so far on this slide |
| `r` | Reload the deck from disk (clears exec output) |
| `q` `esc` `ctrl+c` | Quit |

Overview grid (after `o`):

| Key | Action |
|-----|--------|
| `←` `h` `→` `l` | Move the selection one card |
| `↑` `k` `↓` `j` | Move the selection one row |
| `pgup` `pgdown` | Move the selection a page of rows |
| `g` `home` `G` `end` | First / last slide |
| `enter` `space` | Jump to the selected slide, first step, and close |
| `o` `esc` | Close, staying on the current slide |
| `q` `ctrl+c` | Quit |

Mouse (`-mouse`, on by default; left button and wheel only): click the left third of the screen for back, the right third for forward, the middle third does nothing; the wheel goes back (up) or forward (down). In the overview a click on a card jumps to it and the wheel moves the selection a row.

Notes view (`-notes`):

| Key | Action |
|-----|--------|
| `right` `l` `space` `n` `pgdown` `enter` `j` `down` | Presenter: next step or slide |
| `left` `h` `p` `pgup` `backspace` `k` `up` | Presenter: back |
| `g` `home` / `G` `end` | Presenter: first / last slide |
| digits, then `enter` | Presenter: jump to that slide (`esc` cancels, `backspace` erases) |
| `q` `esc` `ctrl+c` | Quit |

The navigation keys are sent to the running presenter and do nothing while the notes view is waiting for one.

## File format

- One markdown file. Windows line endings are accepted.
- Optional YAML front matter: the file must start with a `---` line, and the block ends at the next `---` line. An empty block (`---` then `---`) is allowed.
- Slides are separated by `<!-- end_slide -->` on its own line. `---` is not a separator.
- A section with no title, no visible content and no speaker notes is dropped. An empty column layout is not visible content. A section with only speaker notes is kept as a blank slide.
- A deck with no slides at all fails to load.

## Front matter

| Key | Type | Effect |
|-----|------|--------|
| `title` | string | Generates a cover slide (title in spaced capitals, centered) and shows in the footer |
| `sub_title` | string | Cover subtitle, italic |
| `author` | string | Cover byline and footer, as `title  ·  author` |
| `date` | string | Cover byline, after the author: `author  ·  date` |
| `theme` | string or mapping | Color theme, see [Themes](#themes) |
| `transition` | string | Default transition kind. Unset means `slide`. |
| `fade` | string or bool | `false`, `off`, `no` or `none` (any case) disables the pause fade deck-wide. Anything else, or unset, leaves it on. |
| `progress` | string or bool | `false`, `off`, `no` or `none` (any case) stops the deck reporting progress to the terminal tab. Anything else, or unset, leaves it on. |
| `title_style` | string | Default [title style](#slide-titles) for every slide: `rule` (default), `curly` or `frame` |
| `title_size` | string or integer | Default [title size](#slide-titles) for every slide: `1` (default), `2` or `3` |

Other keys are ignored. A JSON Schema for editors is in [`docs/agent/frontmatter.schema.json`](../agent/frontmatter.schema.json).

## Themes

Twenty built-in themes, each using its scheme's official palette and a matching syntax-highlighting (chroma) style. Run `tuipresent -themes` to see them with swatches, and `tuipresent -theme NAME deck.md` to preview a deck in another theme. Layout is identical in every theme.

| Theme | Kind | Code style (chroma) |
|-------|------|---------------------|
| `dark` (default) | dark | onedark |
| `light` | light | github |
| `tokyonight-storm` | dark | tokyonight-storm |
| `tokyonight-night` | dark | tokyonight-night |
| `tokyonight-moon` | dark | tokyonight-moon |
| `tokyonight-day` | light | tokyonight-day |
| `catppuccin-mocha` | dark | catppuccin-mocha |
| `catppuccin-macchiato` | dark | catppuccin-macchiato |
| `catppuccin-frappe` | dark | catppuccin-frappe |
| `catppuccin-latte` | light | catppuccin-latte |
| `gruvbox-dark` | dark | gruvbox |
| `gruvbox-light` | light | gruvbox-light |
| `dracula` | dark | dracula |
| `nord` | dark | nord |
| `rose-pine` | dark | rose-pine |
| `rose-pine-dawn` | light | rose-pine-dawn |
| `solarized-dark` | dark | solarized-dark |
| `solarized-light` | light | solarized-light |
| `everforest-dark` | dark | evergarden (chroma has no everforest; this is its closest relative) |
| `kanagawa` | dark | kanagawa (built into tuipresent; chroma has none) |

**Names.** Matching ignores case and surrounding spaces but is otherwise exact; there is no substring matching. These aliases are also accepted:

| Alias | Theme |
|-------|-------|
| `tokyo-night`, `tokyonight`, `tokyo-night-storm` | `tokyonight-storm` |
| `tokyo-night-night` | `tokyonight-night` |
| `tokyo-night-moon` | `tokyonight-moon` |
| `tokyo-night-day`, `tokyo-night-light` | `tokyonight-day` |
| `catppuccin` | `catppuccin-mocha` |
| `gruvbox` | `gruvbox-dark` |
| `rosepine`, `rose-pine-main` | `rose-pine` |
| `rosepine-dawn` | `rose-pine-dawn` |
| `solarized` | `solarized-dark` |
| `everforest` | `everforest-dark` |
| `kanagawa-wave` | `kanagawa` |
| `terminal-dark`, `default` | `dark` |
| `terminal-light` | `light` |

Any other name renders in `dark` with a warning. presenterm's built-in names render with tuipresent's palettes; presenterm theme files and settings such as an `override:` block aren't supported and are ignored with a warning.

**Front-matter forms.**

```yaml
theme: nord                      # a built-in name

theme:
  name: nord
  background: paint              # terminal (default) or paint
  accent: "#88c0d0"              # override palette keys inline
  code_style: monokai

theme:
  path: themes/brand.yaml        # a custom theme file, relative to the deck
  background: paint
```

| Theme mapping key | Value |
|-------------------|-------|
| `name` | A built-in theme name or alias |
| `path` | A custom theme file, relative to the deck file (or absolute). Wins over `name`, with a warning if both are set. |
| `background` | `terminal` (default) or `paint`. In the front matter this is the painting mode, not a color; set the background color in a theme file. |
| palette keys | Any key in the palette table below except `background`, as a quoted `"#rrggbb"` or `"#rgb"` color, applied on top of `name` or `path` |
| `code_style` | A chroma style name |

`extends` is only valid in a theme file; in the front matter it is ignored with a warning (use `name:`).

**Palette keys.** A derived key left unset follows its default, so overriding `accent` also recolors headings, links and bullets that use it.

| Key | Colors | Default |
|-----|--------|---------|
| `background` | Slide background: painted with `background: paint`, and what pause reveals fade up from | |
| `foreground` | Body text | |
| `dim` | Footer, cover byline, missing-image boxes | |
| `accent` | Gradient start (titles, rules), progress bar, status line | |
| `accent2` | Gradient end | |
| `heading` | `#` headings | `accent` |
| `subheading` | `##` to `######` headings | `accent2` |
| `link` | Links | `accent` |
| `bullet` | List bullets and numbers | `accent` |
| `code` | Inline code text | `accent2` |
| `code_background` | Inline code and the panel behind code blocks | `background` mixed 8% toward `foreground` |
| `quote` | Blockquote text and bar | `dim` |
| `border` | Table borders, horizontal rules | `dim` |
| `highlight` | Background of `==highlighted==` text (the text takes the `background` color) | `accent` |
| `note` | `> [!NOTE]` callout border and label | `#7aa2f7` on dark themes, `#2e7de9` on light |
| `tip` | `> [!TIP]` callouts | `#9ece6a` dark, `#3f7d20` light |
| `important` | `> [!IMPORTANT]` callouts | `#bb9af7` dark, `#8839ef` light |
| `warning` | `> [!WARNING]` callouts | `#e0af68` dark, `#a66a00` light |
| `caution` | `> [!CAUTION]` callouts | `#f7768e` dark, `#c4283c` light |

`code_style` (not a color) selects the syntax-highlighting style: any [chroma style](https://xyproto.github.io/splash/docs/) name, such as `monokai`. Default: the base theme's.

**Custom theme files.** YAML with an optional `extends:` naming a built-in (default `dark`), then any palette keys and `code_style`. The theme's name is the file name. The file reloads while you present, like the deck. [`examples/themes/brand.yaml`](../../examples/themes/brand.yaml) is a complete example, used by `examples/brand.md`.

```yaml
# themes/brand.yaml
extends: nord
accent: "#ff6b35"
accent2: "#f7c548"
code_background: "#262b36"
code_style: monokai
```

Quote colors: in YAML a bare `#` starts a comment, which leaves the key empty (an error).

**Background painting.** By default slides are drawn on the terminal's own background, so a theme looks right only when the terminal's background roughly matches it. With `background: paint` (or `-background paint`), every cell of the frame is drawn on the theme's `background` and `foreground`, re-applied after every color reset, so the deck looks the same in any terminal: transitions, the pause fade (which then fades up from the painted background), the status line and kitty images included. Geometry is unchanged. Use it for light themes, shared decks, and unknown presenting terminals.

**What a theme colors.** The gradient slide titles and rules, headings, body text, bullets, links, inline code, code blocks (on a `code_background` panel two cells wider than the longest line), quotes, callouts, highlights, table borders, the footer, the progress bar and the status line.

## Directives

A directive is an HTML comment alone on a line: `<!-- name -->` or `<!-- name: argument -->`. Names are lowercase letters and underscores. Unknown names are ignored silently. Directives inside fenced code blocks are not directives.

| Directive | Argument | Effect |
|-----------|----------|--------|
| `<!-- end_slide -->` | | Ends the current slide |
| `<!-- pause -->` | | Everything after it appears one step later. One counter per slide, shared by all columns. |
| `<!-- column_layout: [2, 1] -->` | relative widths | Starts a column layout. Non-positive or non-numeric entries are dropped; none left means one column. |
| `<!-- column: N -->` | 0-based index | Sends following content to column N. Clamped to the valid range. Ignored outside a layout or if N isn't a number. |
| `<!-- reset_layout -->` | | Ends the column layout; following content is full width |
| `<!-- jump_to_middle -->` | | Centers the slide vertically and horizontally |
| `<!-- transition: KIND -->` | transition kind | Transition used when entering this slide, and in reverse when going back from it. Unknown kinds act as `slide` and warn. |
| `<!-- fade: off -->` | `off`/`false`/`no`/`none`, or `on` | Disables (or re-enables) the pause fade for this slide, overriding front matter |
| `<!-- title_style: curly -->` | `rule`, `curly` or `frame` | Title style for this slide, overriding front matter. Unknown values warn and act as `rule`. |
| `<!-- title_size: 2 -->` | `1`, `2` or `3` | Title size for this slide, overriding front matter. Unknown values warn and act as `1`. |
| `<!-- subtitle: text -->` | inline markdown | A line under the slide title (ignored on untitled slides) |
| `<!-- speaker_note: text -->` | markdown | Adds a speaker note, shown only in the `-notes` view |

`transition`, `fade`, `title_style`, `title_size` and `subtitle` (and the matching front-matter keys) are tuipresent extensions; the other directives come from presenterm. Content placed between `column_layout` and the first `column:` goes full width above the columns. Unsupported presenterm directives (`incremental_lists`, `new_lines`, `alignment`, `font_size`, `include`, `skip_slide`, `no_footer`, ...) are ignored.

## Slide titles

A non-blank line followed by a line of `=` characters (setext H1), appearing before any other content on the slide, is the slide title. Directives and speaker notes may precede it. It renders as a gradient title with a rule, taking 4 rows, and never wraps. `# ATX` headings are body headings, not titles.

The title text takes inline markdown: `**bold**`, `*italic*`, `` `code` ``, `~~strike~~` and `==highlight==` (nested allowed, `\*` escapes). The gradient colors the plain text; code and highlight use the theme's code and highlight colors. An unclosed delimiter is literal text. Width is measured on the text without the markers.

**Subtitle.** `<!-- subtitle: text -->` adds an italic line (foreground color, inline markdown) under the title: 1 more row.

**Title styles.** `title_style: rule | curly | frame`, as a front-matter key for every slide or a directive for one:

| Style | Look | Rows |
|-------|------|------|
| `rule` (default) | Gradient title over a `━` rule | 4 |
| `curly` | Gradient title with a curly underline in the accent color instead of the rule. Where the terminal does not draw curly underlines (anything but kitty, Ghostty, WezTerm and iTerm2, and always in tmux, `-check` and `-dump`) it falls back to `rule`. | 4 |
| `frame` | Title (and subtitle) inside a rounded accent-gradient box, sized to the text | 5 |

**Title size.** `title_size: 1 | 2 | 3`, as a front-matter key or a directive. Sizes 2 and 3 replace the 1-row title with block letters, 3 and 5 rows tall (+2 and +4 rows on any style, so `rule` takes 6 and 8 rows, `frame` 7 and 9), which `-check` counts. In kitty (outside tmux; `TUIPRESENT_TEXT_SIZING=on` forces it, `off` disables it) the presenter draws the same title as scaled text (OSC 66, scale 3 or 5) over the block letters once the slide has settled; during a transition the block letters show. Letters are colored by the title gradient, one color per character; `code` and `==highlight==` runs use their theme colors. The block font has `A-Z`, `0-9`, space and `. , : ! ? - _ / + = ' " & ( )`; a title that needs anything else, or more columns than the content width (block width, plus 4 in a `frame`), is drawn normally and warned about. The subtitle stays normal size, and `curly` draws the rule.

A subtitle takes one more row in every style. A framed title is 4 cells wider than its text; `-check` reports it when that exceeds the content width.

## Text styles

Body text is markdown rendered by glamour, plus these styles. They work in paragraphs, lists, tables, quotes, columns and callouts, never inside code spans or fences.

| Syntax | Result |
|--------|--------|
| `**x**`, `*x*`, `` `x` `` | Bold, italic, inline code |
| `~~x~~` | Strikethrough |
| `==x==` | Highlight: the `background` color on a `highlight` color background |
| `[x]{.faint}` | Faint (dim) text |
| `++x++` or `[x]{.underline}` | Underline |
| `[x]{.curly}`, `[x]{.dotted}`, `[x]{.dashed}`, `[x]{.double}` | Underline variants in the accent color; plain underline where the terminal doesn't support them (see title styles) |

The styles are SGR attributes, so they take no extra columns or rows. Text whose delimiters don't match, such as `a == b`, or an unknown class (`[x]{.nope}`), stays as written.

## Callouts

A blockquote whose first line is `> [!NOTE]`, `> [!TIP]`, `> [!IMPORTANT]`, `> [!WARNING]` or `> [!CAUTION]` (any case, alone on the line) becomes a callout: a rounded box in the type's theme color with the type in its top border and the rest of the quote, as markdown, inside.

```markdown
> [!WARNING]
> Rotate the key **before** the deploy.
```

A callout costs its body rows plus 2, and is as wide as its widest line plus 4, at most the region's width. A one-line callout is 3 rows. Its text wraps 4 cells narrower than the region. Other blockquotes, and unknown types like `[!BOGUS]`, render as ordinary quotes. Colors are the `note`, `tip`, `important`, `warning` and `caution` theme keys.

## Speaker notes

```markdown
<!-- speaker_note: Mention the 40% number first. -->

<!-- speaker_note:
- Pause for questions here
- Then demo the check flag
-->
```

| Rule | Detail |
|------|--------|
| Display | Only in the notes view (`tuipresent -notes deck.md`), never on the slide; notes take no rows |
| Format | Markdown. The multi-line body is dedented. Several notes on a slide are shown in order. |
| Multi-line form | `<!-- speaker_note:` on its own line (no `-->` on it), then note lines, then a line containing `-->` |
| Missing `-->` | The note ends before the next `<!-- end_slide -->` (which still splits) or at the end of the file, with a warning. Any other directive before that, such as `<!-- pause -->`, closes the note and is swallowed. |
| Paragraphs | A note does not separate paragraphs: put blank lines around it |
| Notes-only slide | Kept as a blank slide, for talking over |
| Notes view | Current slide's notes, `slide N/M`, the reveal step, the next slide's title and the time since the presenter started. It follows the presenter through a state file in the system temp directory, keyed by the deck's absolute path. Its navigation keys send commands back to the presenter (see Notes view keys above). |

## Images

```markdown
![alt text](path/to/image.png)
![alt text](<path with spaces.png> "optional title")
![image:width:50%](path/to/image.png)
```

| Rule | Detail |
|------|--------|
| Placement | The image must be alone on its line (leading whitespace allowed) |
| Path | Relative to the deck file's directory, or absolute. URLs aren't fetched. |
| Formats | PNG, JPEG, GIF (first frame) |
| Width option | Alt text exactly `image:width:N%` caps the image at N% of the available width (N over 100 counts as 100). The alt text then becomes the file name. |
| Sizing | Scaled to fit the width and the rows left free on the fully revealed slide, shared among stacked images, at least 3 rows; aspect ratio kept (a cell is treated as 1x2 pixels); at most 297 cells per side |
| Columns | Supported. An image in a shorter column may use the rows its taller neighbor leaves free. |
| Spacing | One blank row before an image (if anything precedes it) and before markdown that follows it |
| Drawing | kitty graphics protocol (Unicode placeholders) in kitty and ghostty, iTerm2 inline images in iTerm2 and WezTerm, sixel in foot, all outside tmux/screen; truecolor half-blocks elsewhere and in `-dump`/`-check`. Same geometry in every mode. During a slide transition or a pause fade, iTerm2 and sixel images are blank (the image appears when the motion ends); kitty images fade with the slide. See `-images`. |
| Missing or undecodable file, or `-images off` | A dim 3-row box reading `[image: alt]`, never an error |

## Code line highlights

A `{...}` selection in a code fence's info string highlights lines: ```` ```rust {1-3|5,7|all} ````.

| Part | Meaning |
|------|---------|
| `\|` | Separates groups. Each group is one reveal step, advanced and reversed with the same keys as `pause`; the other lines are dimmed. |
| `N`, `N-M`, `all` | A 1-based line inside the fence, a range, or every line. Comma-separate several in a group. |
| Single group | `{2-4}` is a static highlight: no extra step |
| Steps | A block with G groups adds G - 1 steps, and content after it appears at its last group, like pauses |
| With `+exec` | Allowed in any order with the other info words; the block still runs on `e` |

See [Code line highlights](authoring.md#code-line-highlights).

## Executable code blocks

A fenced code block whose info string contains the word `+exec` is runnable: ```` ```bash +exec ````.

| Language (first word of the info string) | Command |
|------------------------------------------|---------|
| `python`, `python3`, `py` | `python3 -c CODE` |
| `sh` | `sh -c CODE` |
| `bash`, or none | `bash -c CODE` |
| anything else | not run; the output is `[unsupported +exec language "X" (supported: bash, sh, python, python3, py)]` |

| Behavior | Detail |
|----------|--------|
| Trigger | `e` in the presenter, or `-exec` with `-check`/`-dump`. Never automatic. |
| Scope of `e` | Blocks on the current slide at or before the current step, including inside columns, run concurrently. The status line shows `running…` until output arrives. |
| Working directory | The deck file's directory (like image paths), with tuipresent's environment |
| Timeout | 15 seconds per block, then the process is killed. A background process that keeps the output open can delay the result by at most another 0.5 s. |
| Output | Combined stdout and stderr, shown below the code in a `text` block. A failure appends `[exit status N]` (or `[signal: killed]` on timeout). |
| Lifetime | `e` again re-runs and replaces the output; a reload clears it |

## Transitions

| Kind | Forward | Backward |
|------|---------|----------|
| `slide` | New slide pushes in from the right | Enters from the left |
| `wipe` | New slide revealed left to right | Revealed right to left |
| `cover` | New slide drops in from the top | Rises from the bottom |
| `dissolve` | Rows switch to the new slide in random order | Same |
| `none` | Instant | Instant |

A slide's **effective transition** is its own `transition:` directive, else `-transition`, else front matter `transition`, else `slide`.

- Moving forward to a slide plays that slide's effective transition.
- Moving back from slide B to slide A plays **B's** effective transition in reverse: it undoes the transition that brought you to B.
- Jumping with `g`/`G` follows the same rules (forward or back by direction). Jumping to the current slide is instant.

Kinds are case-insensitive. An unknown kind acts as `slide` and warns. Transitions never run between pause steps; those fade.

## Pause fade

Stepping forward through a `<!-- pause -->` fades the newly revealed cells in from the background (the terminal's, queried at startup, falling back to the theme's; with `background: paint` always the theme's). What was already visible stays put. Stepping back is instant.

Turning it off, broadest first:

1. `-fade=false`: every reveal is instant; the deck can't re-enable it.
2. `<!-- fade: off -->` / `<!-- fade: on -->` on a slide: wins over the front matter for that slide.
3. Front matter `fade: false` (also `off`, `no`, `none`): the whole deck.

`-dump` and `-check` print static frames, so the fade never affects them.

## Terminal integration

**Links.** `[text](https://example.com)` shows only `text`, as an OSC 8 hyperlink: Ctrl/Cmd-click opens it in terminals that support them (ghostty, kitty, iTerm2, WezTerm, foot, GNOME Terminal and most others). Where hyperlinks are off (`-links off`, no terminal, a `dumb` terminal, the Linux console, macOS Terminal.app, `-dump`, `-check`) the text is followed by its URL in the dim color so it can still be read and copied. Only absolute URLs (`https:`, `mailto:` and so on) become hyperlinks; a relative link or `#anchor` shows its text alone. Autolinks (`<https://...>` or a bare URL) show the URL itself. Transitions and pause fades play over the same text; links stay intact and aligned.

**Progress.** On terminals that understand OSC 9;4 (ghostty, WezTerm, Windows Terminal, recent iTerm2), the tab or window shows a progress bar equal to the current slide over the slide count (slide 1 of 10 is 10%, the last slide 100%). In Rex it is an OSC 7501 status record instead (see [Rex](#terminal-integration)). It updates on every slide change, follows reloads, and is cleared when tuipresent exits, including on `ctrl+c`, an error, `SIGTERM` or `SIGHUP`. Turn it off with `-progress=false` (this session) or `progress: false` in front matter (the deck; also `off`, `no`, `none`). It is never sent with `-dump`, `-check`, or when stdout is not a terminal.

**Rex.** [Rex](https://www.superlogical.com/rex) is a terminal and multiplexer built on libghostty. tuipresent finds it by `TERM_PROGRAM=rex` (its `TERM` is plain `xterm-256color`), outside tmux and screen, and treats it as a capable terminal: images are drawn with kitty graphics, and `title_style: curly` and `.curly` text get real curly underlines. Big titles stay block letters, because Rex ignores kitty text sizing (OSC 66). Two Rex sequences add to that:

- *Status (OSC 7501).* Rex ignores the OSC 9;4 progress bar, so in Rex the presenter reports a `working` record instead, with the deck's progress and a message such as `Slide 6 of 19: Pauses reveal one step at a time`. Rex shows it in the tab header and the session picker. It follows `-progress` and `progress:` like the tab bar does, and is cleared on exit.
- *Resume (OSC 7577).* On every slide change the presenter tells Rex the command that reopens the deck there, `tuipresent -slide 6 /path/to/deck.md` followed by the flags you started with, exactly as typed. When you quit with `q`, `esc` or `ctrl+c` it clears the record. It does not on `SIGHUP` or `SIGTERM`, which mean the terminal is ending, which is when the record is needed. The token Rex provides is never written anywhere, and is removed from the environment before anything else starts, so `+exec` blocks and the export tools cannot register commands. `-resume=false` turns it off.

Rex resumes a program only if a `resume.trust` rule names it, so add one to `~/.config/rex/init.lua` (change `~/talks` to where your decks live; a deck inside that folder matches):

```lua
rex.set("resume.trust.tuipresent", {
  command = { "tuipresent", "-slide", rex.match.id, rex.match.under("~/talks") },
  flags = {
    ["-slide"]      = { "drop", values = 1 },
    ["-theme"]      = { "keep", values = 1 },
    ["-transition"] = { "keep", values = 1 },
    ["-background"] = { "keep", values = 1 },
    ["-links"]      = { "keep", values = 1 },
    ["-images"]     = { "keep", values = 1 },
  },
})
```

Run `rex config check` to see the rule, and `rex config reload` to apply it. After a Rex restart, each terminal that was presenting reopens the deck on the slide it was on, with the flags the rule keeps. To see why a deck is not resumed, run `rex block call -b "$REX_BLOCK" program_resume_records` in its terminal and read `untrusted_reason`:

- `no_rule`: the deck is outside the rule's directory, or the command does not match it. A `tuipresent` that is not on `PATH` is reported by its absolute path, and the rule's first word must then be that path.
- `flag_not_listed`: the presenter was started with a flag the rule does not list. List every flag you use. Rex cannot name a flag that contains `=`, so a presenter started with `-fade=false`, `-mouse=false`, `-watch=false` or `-progress=false` is not resumed; put `fade: false` or `progress: false` in the deck's front matter instead.

The `-notes` view is not resumed.

## Sharing and export

`-export` records a deck or exports its slides by shelling out to Charm's VHS and Freeze. See the [sharing guide](sharing.md) for the walk-through.

| Mode | Writes | Runs |
|------|--------|------|
| `tape` | A VHS tape to stdout, or to `-out FILE.tape` (the name must end in `.tape`) | Nothing |
| `vhs` | `-out DIR/<deck>.tape` (default dir `<deck>-recording`) | `vhs <deck>.tape` inside DIR, producing `<deck>.gif` (or `-format`) |
| `freeze` | `-out DIR/slide-NN-title.ansi` and `.png`/`.svg` (default dir `<deck>-slides`) | `freeze --language ansi ...` once per slide, inside DIR |

- The tape sets `FontSize 16`, `LineHeight 1.2`, `Padding 20`, `Width` = `w*9.6+40` and `Height` = `h*19.2+40` pixels for the `-w` x `-h` screen, and a theme from the deck's palette. It starts `tuipresent -watch=false -progress=false -mouse=false -images=blocks` (plus your `-theme`, `-background`, `-transition`) hidden, then for every slide step does `Sleep` then `Right`, ends with `Type "q"`.
- Dwell per step: `-dwell`, else `min(2000 + 100*words, 10000)` ms for the slide's fully revealed frame divided by its steps, at least 1000 ms.
- Freeze images show each slide fully revealed, in the theme painted into every cell (`-background paint`, unless you set `-background`), from the same frame `-dump` prints. Freeze has no PDF output: combine the PNGs (`magick slides/slide-*.png deck.pdf`).
- File names are `slide-NN-` + the title reduced to `a-z0-9-` (40 characters at most; none for an untitled slide). Writes only happen inside the out directory and never through a symlink or over a directory.
- A missing `vhs` or `freeze` prints an install hint and exits 1 before anything is written. `-dry-run` needs neither. Usage errors (unknown mode or format, a `-out` for `tape` not ending in `.tape`) exit 2.

## Importing from PowerPoint

`tuipresent -import deck.pptx` converts a PowerPoint file into an ordinary tuipresent deck and exits. The result is plain markdown in the language this reference describes; nothing in it needs the converter. For a walk-through see [Converting from PowerPoint](sharing.md#converting-from-powerpoint).

The converter keeps text, lists, tables, pictures and speaker notes. It does not keep how the slides look. The part that guesses the layout of slides without placeholders is experimental (see below).

| Item | Detail |
|------|--------|
| Command | `tuipresent -import deck.pptx [-out DECK.md] [-theme NAME] [-force] [-dry-run] [-w N] [-h N]` |
| Deck | `DECK.md` from `-out`, else `<input stem>.md` in the current directory |
| Images | `<output stem>_assets/` next to the deck, named `image01.png`, `image02.jpg` and so on. The deck refers to them by relative path. |
| Front matter | Only the theme, and only when `-theme` is given: `theme: NAME` for a built-in, or a `theme:` mapping with a `path:` relative to the deck for a theme file. An unknown theme name or an unreadable theme file is an error. No `title`, `author` or `date` is written, so there is no generated cover: the first slide is an ordinary slide. |
| Existing files | An existing output file is an error without `-force`, and so is an existing assets directory, but only when the deck has pictures to put in it. `-out` naming the input `.pptx` is always an error. With `-force` only the files the import writes are replaced. Nothing is ever deleted. |
| Write order | Images first, then the deck through a temporary file and a rename, so a failed import never leaves a half-written deck |
| `-dry-run` | Prints the summary line, as `would write ...`, and touches nothing. It fails wherever the real run would (an existing output, a missing output directory) |
| stdout | One summary line: `wrote deck.md: 8 slides, 3 warnings, 2 images (deck_assets/)` |
| stderr | One `slide N: message` line per warning |

Exit statuses: `0` success (warnings are allowed); `1` the file cannot be converted (not a zip, legacy `.ppt`, Strict OOXML, a safety limit, no slides left), an unknown theme name or an unreadable theme file, an existing output file (or an existing assets directory when the deck has pictures) without `-force`, an output directory that does not exist, `-out` naming the input `.pptx` itself, or a write failure, or the produced deck fails verification (below); `2` a usage error, including `-import` combined with `-check`, `-dump`, `-export`, `-notes`, `-install-skill` or `-print-skill`.

**What is converted.** Slides are written in order and joined with `<!-- end_slide -->`.

| PowerPoint | Deck |
|------------|------|
| Title | Setext title (`text`, then `===`) |
| Subtitle | `<!-- subtitle: ... -->` if it is one paragraph of at most 72 cells, else a paragraph. Never a bullet. |
| Body and content placeholders | A bullet list written with `* `, nested by level, unless the paragraph has no bullet. Numbered lists keep their numbers (starting at the list's start value); alphabetic and roman numbering becomes `1.`, `2.`. |
| Title slide and section header layouts | `<!-- jump_to_middle -->` |
| Two body placeholders in a two-content or comparison layout (`twoObj`, `twoTxTwoObj`, `comparison`) | `column_layout: [1, 1]` with a `column: N` per body. In other layouts the bodies follow each other. |
| Text box | One paragraph per PowerPoint paragraph; a paragraph with an explicit bullet is a list item |
| Table | Pipe table; the first row is the header; the paragraphs of a cell are joined by a space; merged cells are empty |
| Picture | An image line (see Images below) |
| Speaker notes | One multi-line `speaker_note` per slide, paragraphs separated by blank lines |
| Bold, italic, strikethrough | `**`, `*`, `~~` |
| Hyperlink | `[text](url)` for an external link; plain text for a link inside the presentation |
| Line break inside a paragraph | A space (decks have no hard line breaks) |

Text is escaped so that characters with a meaning in markdown or in tuipresent show as typed. Expect numeric entities such as `&#42;` for a `*`, and `&amp;`, `&lt;` and `&gt;`, in the converted deck. They are ordinary markdown; leave them. In a title or subtitle a backslash is used instead.

**What is not converted.** Fonts, colors, shapes, gradients, animations and slide transitions are dropped. The PowerPoint theme is not turned into a tuipresent theme: pass `-theme` to pick one. A converted deck is plain and editable, not a copy of the original look.

| Case | Result |
|------|--------|
| Chart, SmartArt or OLE object | Skipped, one warning. Video is not recognised: its poster frame is converted as a picture. |
| Hidden slide | Skipped, with a warning. Its speaker notes go with it. There is no option to include hidden slides. |
| Footer, date and slide-number placeholders | Skipped |
| Empty title | An untitled slide, one warning. The slide's text is never promoted to a title. |
| Title longer than 72 cells | Titles never wrap and would overflow, so it becomes a bold paragraph and the slide is untitled. One warning. |
| Slide with only speaker notes | Kept as a blank slide that carries the notes |
| Picture alt text | Not kept; see Images |
| No slides left to convert | Fails with `no slides to convert` |
| Legacy `.ppt`, Strict OOXML, password-protected file | Refused with an error. For Strict OOXML the message is `Strict OOXML is not supported; save as a regular .pptx`. |

**Images.** PNG, JPEG and GIF are written as they are. A picture stored as SVG is written as the PNG fallback PowerPoint keeps with it; some icons have no fallback, and then the SVG itself is written. EMF, WMF, TIFF, BMP, WebP, HEIC and those SVGs cannot be drawn by tuipresent, which shows a labelled box (see [Images](#images)): the file is written, a large one is referenced, and a small one (an icon, at most 12% of the slide's width and height) is saved in the assets folder but not placed in the deck. There is one warning per slide and format, naming the files. Convert a file you want to keep to PNG and add it by hand. An image line is `![image:width:N%](deck_assets/image01.png)`, where N is the picture's width as a percentage of the slide's, rounded, from 10 to 100. A picture whose position comes from its layout gets no width option and an empty alt text. The same picture used twice, even on two slides, is written once. Files are numbered in the order they are first used.

**Slides without placeholders (experimental).** A slide with no text placeholder (other than footer, date and slide number) is converted by a layout-guessing layer; a deck can mix both kinds. It reads font sizes and positions to find a title, an eyebrow line above it, a subtitle, columns and cards, bullet markers and quote slides, and centers a slide whose text starts low. Its thresholds were fitted to one deck, made with PptxGenJS, and have not been tried on exports from Keynote, Canva or Google Slides: treat the result as a first draft. When it cannot decide, it does not guess: it writes the text as plain paragraphs in reading order and warns. It refuses on a title-size tie, connector and diagram slides, overlapping text boxes, and any slide where a font size cannot be found. A text box that holds a heading and bullets at different sizes is read paragraph by paragraph, so it does not stop a slide. Bullets typed as a glyph and a space (`•  text`, `- text`) become list items. Cards side by side become columns even when they differ in shape, and cards that do not line up as columns are written one after another. Text repeated verbatim at the top or bottom tenth of three or more slides (a footer tagline) is left out, with one warning naming it. Slides that use placeholders go through a separate, simpler mapping. It was tested on small files built for the purpose and opened in LibreOffice, not PowerPoint, so differences are possible. Vertical and right-to-left text, merged table cells, and placeholder decks from Google Slides or Keynote have not been tested. A chart frame on such a slide is skipped with its own warning, and bars drawn as plain shapes are never read as data. Text that lies entirely off the slide is dropped without a warning.

**Warnings.** Each is a line `slide N: message` on stderr, sorted by slide. N is the slide's position in the `.pptx`, counting hidden slides, in every warning (conversion and overflow alike), so it can be higher than the slide's position in the deck. Running `-check` on the result numbers slides by their position in the deck. Each case above that mentions a warning produces exactly one. After conversion the import also measures the converted deck as `-check` does, at `-w` by `-h` (default 100x30), and reports slides that overflow as `slide N: overflows ...` lines. Overflow lines never change the exit status; they tell you which slides to trim.

**Verification.** Before writing, the import parses the markdown it produced and checks two things: the slide count equals the number of slides it emitted, and the number of slides with speaker notes is unchanged. A mismatch means a bug in the converter, usually an unescaped code fence or directive. The deck is still written, an `internal error` line says what differs and asks for a bug report, and the exit status is 1.

**Limits.** The reader refuses a file that exceeds a safety limit, including 20,000 zip entries, 32 MiB for one XML part, 64 MiB for one image and 512 MiB read in total. Zip entry names are never used as file paths, and a relationship that points outside the package is rejected.

**Not built.** Presenting a `.pptx` directly (`tuipresent deck.pptx`), an option to include hidden slides, converting unsupported image formats during the import, and deriving a tuipresent theme from the PowerPoint theme colors.

## Layout

Formulas for a `w` x `h` terminal:

| Quantity | Formula |
|----------|---------|
| Content width `cw` | `min(w - 8, 110)`; on screens narrower than 28 cells, `min(w - 2, 20)` (never less than 1) |
| Left margin | `(w - cw) / 2` |
| Footer | 2 rows (progress bar, then ` title  ·  author` and `N / total`) when `h >= 6`, otherwise none |
| Top margin | 1 row, none on `jump_to_middle` slides |
| Title | 4 rows (blank, title, rule, blank); 5 with a `subtitle`; `frame` style 5, or 6 with a subtitle |
| Callout | body rows + 2 (top and bottom border), 4 cells narrower than its region at most |
| Body rows | titled `h - 7`, untitled `h - 3`, titled `jump_to_middle` `h - 6` (for `h >= 6`) |
| Prose wrap width | `cw - 2` |
| Longest code line keeping its margin | `cw - 4` (wider lines wrap at `cw - 2`) |
| Column gap | 4 cells |
| Column width | `floor((cw - 4 * (n - 1)) * weight / total weight)`; per column, prose wraps at width - 2 and code keeps its margin up to width - 4 |

Numbers at the two standard sizes:

| | 100x30 | 80x24 |
|---|---|---|
| Content width | 92 | 72 |
| Left margin | 4 | 4 |
| Body rows, titled slide | 23 | 17 |
| Body rows, untitled slide | 27 | 21 |
| Body rows, titled `jump_to_middle` slide | 24 | 18 |
| Prose wrap width | 90 | 70 |
| Longest code line | 88 | 68 |
| `[1, 1]` column widths | 44 + 44 | 34 + 34 |
| `[2, 1]` column widths | 58 + 29 | 45 + 22 |
| `[3, 2]` column widths | 52 + 35 | 40 + 27 |
| `[1, 1, 1]` column widths | 28 x 3 | 21 x 3 |

Content that doesn't fit is clipped at the bottom and right edges. `-check` measures the fully revealed slide, so it catches this; `+exec` output is only measured with `-exec`.

Columns always take the height of their fully revealed content, and centered slides are positioned by their fully revealed size, so nothing moves as pauses reveal content.

## Timings

| What | Value |
|------|-------|
| Slide transition | 380 ms, ease-out cubic |
| Pause fade-in | 280 ms |
| Animation frame rate | 60 fps |
| Deck file polling (`-watch`) | every 400 ms |
| Notes view polling | every 200 ms |
| Warning on the status line | 6 s |
| `+exec` timeout | 15 s |
