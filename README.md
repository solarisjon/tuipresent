# tuipresent

tuipresent turns a markdown file into a full-screen slide deck in your terminal. Slides animate in, pauses fade content in, code is syntax-highlighted and can run live on stage, and images draw in full resolution in kitty, Ghostty, WezTerm, iTerm2 and foot. It is built on Charm's Bubble Tea, Lip Gloss and Glamour, and its directive syntax is compatible with [presenterm](https://github.com/mfontanini/presenterm), so most presenterm decks work as-is. Because `-check` and `-dump` verify a deck's layout without a TTY, it's also a deck format that AI agents can write and check on their own.

## Highlights

- **Plain markdown decks**: slides split on `<!-- end_slide -->`, setext titles drawn with a gradient, columns, centered statement slides.
- **Terminal integration**: markdown links are clickable (OSC 8) where the terminal supports them, the deck's progress shows in the terminal tab (OSC 9;4), and in [Rex](docs/guide/reference.md#terminal-integration) a restarted terminal reopens the deck on the slide it was on.
- **Rich text**: inline markdown in titles, framed or curly-underlined titles with a subtitle, big titles (`title_size`, kitty text sizing or block letters), `==highlight==`, `~~strikethrough~~`, faint and underline variants, and themed GitHub-style callouts (`> [!WARNING]`).
- **Motion**: five slide transitions (`slide`, `wipe`, `cover`, `dissolve`, `none`) and a per-cell fade for content revealed by `<!-- pause -->`.
- **Themes**: twenty built-in themes (tokyonight, catppuccin, gruvbox, dracula, nord, rose-pine, solarized, kanagawa and more), inline color overrides, custom theme files, and optional background painting so a deck looks the same in any terminal.
- **Images**: PNG, JPEG and GIF via the kitty graphics protocol (kitty, Ghostty), the iTerm2 inline-image protocol (iTerm2, WezTerm) or sixel (foot), with a truecolor half-block fallback everywhere else.
- **Live demos**: `+exec` code blocks run on a key press (bash, sh, Python) and show their output under the code.
- **Speaker notes** in a second terminal that follows the presenter, and can drive it with the same keys.
- **Navigation**: `o` opens a grid overview of every slide, type a number and `enter` to jump, and the mouse works too (click the left or right third, scroll the wheel).
- **Live reload**: save the file and the open deck updates in place.
- **Sharing**: record a deck to GIF/MP4 with Charm's VHS, or export one PNG/SVG per slide with Charm's Freeze (Freeze has no PDF output; combine the PNGs yourself).
- **Import from PowerPoint**: `tuipresent -import deck.pptx` writes a markdown deck and a folder of its pictures: titles, lists, tables, pictures and speaker notes, not fonts, colors or charts. Experimental for slides without placeholders.
- **Verifiable**: `-check` reports every slide that overflows a given screen size; `-dump` prints every frame as text.

## Install

Requires Go 1.27.4 or newer to build; the release binaries need nothing.

**With Go**:

```sh
go install github.com/solarisjon/tuipresent/cmd/tuipresent@latest
```

**From a clone**:

```sh
git clone https://github.com/solarisjon/tuipresent.git && cd tuipresent
go install ./cmd/tuipresent          # installs to $(go env GOPATH)/bin
# or
make build                           # writes bin/tuipresent
```

**Release binaries**: `make release` cross-compiles static (CGO off) binaries for darwin/arm64, darwin/amd64, linux/amd64 and linux/arm64 into `dist/` and writes `dist/SHA256SUMS`. Check one with `shasum -a 256 -c SHA256SUMS`, make it executable and put it on your `PATH`. `tuipresent -version` prints the version, commit, build date and Go version.

Windows is not a supported target (it is not built or tested).

## Terminal support

Any truecolor terminal runs everything; the table shows what needs more. Rows are features, columns are what the terminal must support, and every feature falls back by itself.

| Feature | Needs | Falls back to |
|---------|-------|---------------|
| Colors, transitions, pause fades | truecolor | (required; set `COLORTERM=truecolor` if undetected) |
| Images at full resolution | kitty graphics: kitty, Ghostty, Rex | truecolor half-blocks |
| | iTerm2 inline images: iTerm2, WezTerm | truecolor half-blocks |
| | sixel: foot (128 colors) | truecolor half-blocks |
| Big titles (`title_size`) | kitty text sizing (OSC 66): kitty | block letters |
| Curly title underline, `.curly` text | kitty, Ghostty, Rex, WezTerm, iTerm2 | the rule / a plain underline |
| Clickable links | OSC 8: most modern terminals (not the Linux console or Terminal.app) | link text followed by its dimmed URL |
| Deck progress in the tab | OSC 9;4: Ghostty, WezTerm, Windows Terminal, recent iTerm2; OSC 7501 status: Rex | nothing is drawn |
| Reopen the deck on the same slide after a terminal restart | OSC 7577 resume: Rex, with a `resume.trust` rule ([setup](docs/guide/reference.md#terminal-integration)) | the deck is not resumed |
| Notes view and presenter control | two terminals on the same machine | (no fallback; one terminal shows the slides only) |

Image protocols and text sizing are never used inside tmux or screen (images become half-blocks). `-images`, `-links`, `-progress` and `-resume` force or disable each one, and `-dump` and `-check` never depend on the terminal. See [Presenting](docs/guide/presenting.md) for troubleshooting.

## Known limitations

- Some presenterm directives are not supported and are silently ignored: `incremental_lists`, `new_lines`, `newline`, `alignment`, `font_size`, `include`, `skip_slide`, `no_footer`. presenterm theme files and settings such as an `override:` block are not read. See [the language spec](docs/agent/LANGUAGE.md) section 5.
- `+exec` runs only bash, sh and Python (`python`, `python3`, `py`); any other language shows an `unsupported +exec language` error instead of running.
- Freeze produces PNG and SVG, not PDF; combine the PNGs with ImageMagick or img2pdf. VHS and Freeze are separate installs.
- Image formats are PNG, JPEG and GIF (a GIF shows its first frame).
- `-import` converts text, lists, tables, pictures and speaker notes. Fonts, colors, shapes, animations, charts, SmartArt, OLE objects and hidden slides are not converted, and legacy `.ppt`, Strict OOXML and password-protected files are refused. For slides that have no text placeholders it guesses the layout from font sizes and positions; that fallback is experimental and its thresholds were tuned on one deck. The placeholder path was tested in LibreOffice, not PowerPoint.
- Sixel and iTerm2 images are painted after the frame and are blank during transitions, fades and the overview.
- Only tested outside tmux/screen for images and text sizing; behavior of OSC 8, OSC 9;4 and the other escape sequences inside tmux, over SSH and in Windows terminals is unverified.

See the [CHANGELOG](CHANGELOG.md) for what is in each release.

## Quick start

Save this as `hello.md`:

```markdown
---
title: Hello
author: Me
theme: catppuccin-mocha
---

First slide
===

* point one

<!-- pause -->

* point two

<!-- end_slide -->

<!-- jump_to_middle -->

That's it.
===
```

Present it, and check that it fits a small screen:

```sh
tuipresent hello.md                    # space / → next, ← back, o overview, 12<enter> jump, q quit
tuipresent -check -w 80 -h 24 hello.md # hello.md: 3 slides fit 80x24
```

Then try the feature tour and the theme gallery:

```sh
tuipresent examples/tour.md
tuipresent -theme catppuccin-latte examples/themes.md
```

## Documentation

The [user guide](docs/guide/README.md) covers everything:

- [Getting started](docs/guide/getting-started.md): build, write a first deck, check it, present it.
- [Authoring](docs/guide/authoring.md): every slide construct with examples, gotchas and design advice.
- [Presenting](docs/guide/presenting.md): keys, a speaker-notes window, live reload, live demos, fitting the projector, troubleshooting.
- [Sharing and export](docs/guide/sharing.md): record a GIF/MP4 and export slide images, and combine them into a PDF; [convert a PowerPoint file](docs/guide/sharing.md#converting-from-powerpoint) into a deck.
- [Reference](docs/guide/reference.md): complete tables of flags, keys, warnings, front matter, themes, directives, images, `+exec`, transitions and layout numbers.

For AI agents and tools:

- [docs/agent/](docs/agent/README.md): the normative [language spec](docs/agent/LANGUAGE.md), [verified examples](docs/agent/EXAMPLES.md) with real output, and a [front-matter JSON Schema](docs/agent/frontmatter.schema.json).
- [llms.txt](llms.txt): an index of the docs for LLMs.
- [AGENT_GUIDE.md](docs/AGENT_GUIDE.md): the workflow for writing and verifying a deck, with layout budgets and design guidance.
- [SKILL.md](docs/agent-skill/SKILL.md): a condensed, standalone Claude Code skill.

What changed in each release is in the [CHANGELOG](CHANGELOG.md).

[`examples/`](examples/README.md) has ready-to-run decks: a feature tour, an incident postmortem, a keynote-style pitch, a technical talk with live demos, a theme gallery and a deck in a custom theme.

## Sharing

Both tools are shelled out to, not linked; install them separately (`brew install vhs`, `brew install charmbracelet/tap/freeze`). `-dry-run` shows what would happen without them.

```sh
tuipresent -export tape deck.md > deck.tape      # a VHS tape that steps through every slide and pause
tuipresent -export vhs deck.md                   # write the tape and record deck-recording/deck.gif
tuipresent -export freeze -out slides deck.md    # slides/slide-NN-title.png, one per slide (-format svg too)
magick slides/slide-*.png deck.pdf               # Freeze has no PDF output; combine the PNGs
```

See [Sharing and export](docs/guide/sharing.md).

## Converting from PowerPoint

`-import` reads a `.pptx` and writes a deck you can edit and present: `deck.md`, plus the pictures in `deck_assets/`. It keeps text, lists, tables, pictures and speaker notes, and drops how the slides look.

```sh
tuipresent -import deck.pptx                 # wrote deck.md: 8 slides, 3 warnings, 2 images (deck_assets/)
tuipresent -check -w 80 -h 24 deck.md        # then check it like any deck, and fix what overflows
```

Each thing it skips or has to guess is a `slide N: message` line on stderr. See [Converting from PowerPoint](docs/guide/sharing.md#converting-from-powerpoint) and the limits above.

## For AI agents

If you're asking a coding agent such as Claude Code to write a deck, point it at [`docs/AGENT_GUIDE.md`](docs/AGENT_GUIDE.md). The guide covers:

- the authoring workflow, from brief to verified deck,
- the layout budget (23 body rows at 100x30, 17 at 80x24) and rules of thumb,
- design guidance for content, themes, transitions and pauses,
- the required `-check` / `-dump` verification step and a pre-handoff checklist.

Exact syntax lives in [`docs/agent/LANGUAGE.md`](docs/agent/LANGUAGE.md).

[`docs/agent-skill/SKILL.md`](docs/agent-skill/SKILL.md) is a condensed version packaged as an [Agent Skill](https://agentskills.io) (`tuipresent-deck`) for Claude Code, pi, Codex, OpenCode and Crush. It triggers when you ask for a presentation, slides or a deck, and covers installing the binary, the verify loop, themes, notes, export and converting a `.pptx`. The skill and its reference files are built into the binary, so you do not need a checkout:

```sh
tuipresent -install-skill                              # Claude Code, in this project
tuipresent -install-skill -agent pi,codex              # pi and Codex, in this project
tuipresent -install-skill -agent all                   # all five, in this project
tuipresent -install-skill -agent all -skill-dir user   # all five, for every project (your home directory)
tuipresent -install-skill -skill-dir DIR/tuipresent-deck   # any other runtime: DIR becomes the skill directory
tuipresent -print-skill > SKILL.md                     # just the skill text, for runtimes that take one file
```

`-agent` takes `claude`, `pi`, `codex`, `opencode`, `crush`, a comma-separated list of them, or `all` (the default is `claude`). Each agent gets the directory it reads:

| Agent | `-skill-dir project` (default) | `-skill-dir user` | Notes |
|-------|-------------------------------|-------------------|-------|
| Claude Code | `.claude/skills/tuipresent-deck` | `~/.claude/skills/tuipresent-deck` | Claude Code reads only this location. |
| pi | `.agents/skills/tuipresent-deck` | `~/.agents/skills/tuipresent-deck` | pi asks you to trust a project before it loads project skills (`/trust` remembers the answer); a user install is not asked about. |
| Codex | `.agents/skills/tuipresent-deck` | `~/.agents/skills/tuipresent-deck` | Restart `codex` if it is already running. |
| OpenCode | `.agents/skills/tuipresent-deck` | `~/.agents/skills/tuipresent-deck` | OpenCode also reads `.claude/skills`. |
| Crush | `.agents/skills/tuipresent-deck` | `~/.agents/skills/tuipresent-deck` | Crush also reads `.claude/skills`. |

`.agents/skills` is the shared Agent Skills location, so pi, Codex, OpenCode and Crush share one copy, and `-agent all` writes two directories, not five. `project` means the current directory; pi, Codex and OpenCode also find a skill in a parent folder (pi and Codex up to the repository root).

It writes `SKILL.md` and `references/` (`GUIDE.md`, `LANGUAGE.md`, `EXAMPLES.md`, `frontmatter.schema.json`), writes nothing at all unless every directory can be written, refuses to overwrite existing files without `-force`, and never writes through a symlink. With `-skill-dir DIR` the directory is the skill's own directory, so end it with `tuipresent-deck` (an agent looks for `<skills directory>/tuipresent-deck/SKILL.md`; a `SKILL.md` directly in a skills directory is skipped by Crush and ignored by Claude Code). Copying by hand also works: copy `docs/agent-skill/SKILL.md` to `.claude/skills/tuipresent-deck/` in a clone, though then its `docs/...` paths refer to the clone.

### Working with an agent

1. Install the binary: `go install github.com/solarisjon/tuipresent/cmd/tuipresent@latest`.
2. In your project, install the skill: `tuipresent -install-skill` (add `-agent pi,codex,opencode,crush` or `-agent all` for other agents).
3. Start your agent (`claude`, `pi`, `codex`, `opencode` or `crush`) and ask: "make me a 10-slide deck about X".
4. Keep `tuipresent deck.md` open in another terminal. It reloads on every save, so you watch the deck take shape; the agent verifies it with `-check` and `-dump` before handing off.

## Keeping docs and examples current

`internal/docscheck` fails `go test` when the docs or examples drift from the code:

- any deck in `examples/` overflows 100x30 or 80x24;
- the reference, the language spec, the agent guide or the agent skill omits a directive, transition kind, CLI flag or built-in theme name (and the theme gallery deck omits a theme);
- `docs/agent/frontmatter.schema.json` and the front-matter keys, theme keys or transition kinds in the code disagree;
- a relative link in README.md, llms.txt, `docs/` or `examples/README.md` points at a missing file;
- a layout-numbers table in the docs disagrees with the renderer;
- an output block in `docs/agent/EXAMPLES.md` differs from what the renderer produces (regenerate with `go test ./internal/docscheck -run Examples -update`).

Two hooks run it automatically:

- **Git pre-commit** (`.githooks/pre-commit`): gofmt, `go vet`, `go test`. Enable once per clone: `ln -s ../../.githooks/pre-commit .git/hooks/pre-commit`.
- **Claude Code Stop/SubagentStop** (`.claude/settings.json` -> `.claude/hooks/check-drift.sh`): the same checks when an agent finishes a turn; failures are fed back so the agent fixes the drift. Skipped when no `.go`/`.md` file changed since the last pass.
