# Changelog

All notable changes to tuipresent are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [1.0.0-rc3] - 2026-12-09

### Added

- `-import deck.pptx` converts a PowerPoint file into a tuipresent deck. It writes `<input stem>.md` in the current directory and the pictures to `<output stem>_assets/` (`image01.png`, `image02.jpg`, ...). Titles, subtitles, bullet and numbered lists, tables, pictures and speaker notes are converted; fonts, colors, shapes, animations, slide transitions, charts, SmartArt, OLE objects and hidden slides are not. The first slide is an ordinary slide, and the only front matter written is `theme:` with `-theme`. Each skipped or guessed item is a `slide N: message` line on stderr, with `slide N: overflows` lines from a `-check` style measurement, all sorted by slide; stdout is one summary line. Exit `0` is success (warnings allowed), `1` the file cannot be converted or the produced deck failed its own check, `2` usage. Legacy `.ppt`, Strict OOXML and password-protected files are refused. `-out`, `-force`, `-dry-run`, `-theme`, `-w` and `-h` also apply to `-import`. Slides with no text placeholders (including the script-made kind, where a heading and its bullets share a text box and bullets are typed as `•  `) go through a layout-guessing layer that is experimental and was fitted to one deck made with PptxGenJS; the placeholder path was tested in LibreOffice only. See [Converting from PowerPoint](docs/guide/sharing.md#converting-from-powerpoint).
- Rex support. [Rex](https://www.superlogical.com/rex) (built on libghostty) is detected by `TERM_PROGRAM=rex` and treated as a capable terminal: inline images use kitty graphics instead of half-blocks, and curly underlines (`title_style: curly`, `.curly`) are drawn. Big titles stay block letters, since Rex ignores kitty text sizing.
- Rex status (OSC 7501). In Rex, the tab progress is reported as a status record (`Slide 6 of 19: Title`, with the deck's progress) instead of OSC 9;4, which Rex ignores. It follows `-progress` and `progress:` and is cleared on exit.
- Rex resume (OSC 7577), with `-resume=false` to turn it off. The presenter reports `tuipresent -slide N DECK` and the flags it was started with whenever the slide changes, so a restarted Rex reopens the deck on the same slide, given a `resume.trust` rule (see the reference, Terminal integration). A user quit clears the record; `SIGHUP` and `SIGTERM` do not. The terminal's token is removed from the environment at startup, so `+exec` blocks and the export tools do not inherit it.
- `-install-skill -agent LIST` installs the skill for Claude Code, pi, Codex, OpenCode and Crush: a comma-separated list of `claude`, `pi`, `codex`, `opencode`, `crush`, or `all` (default `claude`, as before). Claude Code gets `.claude/skills/tuipresent-deck`; the other four read the shared Agent Skills location, `.agents/skills/tuipresent-deck`, and share one copy. It works for `-skill-dir project` and `user`, writes nothing unless every directory can be written, and prints a per-agent next step. Discovery was checked against the real agents.
- `-skill-dir DIR` now warns when DIR is not named `tuipresent-deck`. Naming a skills directory such as `~/.claude/skills` put `SKILL.md` directly inside it, where Crush rejects it (`name must match directory`) and Claude Code does not look.
- Flags may now come after the deck path: `tuipresent deck.md -theme nord`. A bare `--` ends the flags.

## [1.0.0-rc2] - 2026-11-25

### Added

- `-install-skill` installs the agent skill (`tuipresent-deck`) from the binary itself: `SKILL.md` plus `references/` (guide, language spec, verified examples, front matter schema), into `./.claude/skills/tuipresent-deck` (`-skill-dir project`), `~/.claude/skills/tuipresent-deck` (`-skill-dir user`) or any directory. It never overwrites without `-force` and refuses symlinks. `-print-skill` prints `SKILL.md` for other agent runtimes. No checkout of the repository is needed.

### Changed

- The agent skill is rewritten for new users: bootstrap (finding or installing `tuipresent`), the verify loop, what to ask versus assume, previewing with live reload, the notes view, themes, export, and a troubleshooting table.

## [1.0.0-rc1]

First release candidate: a markdown slide presenter for the terminal, compatible with most presenterm decks.

### Added

Presenting and navigation
- Decks are plain markdown split on `<!-- end_slide -->`, with `<!-- pause -->` reveal steps, `<!-- jump_to_middle -->` centering, columns, and a generated cover from front matter.
- Five slide transitions (`slide`, `wipe`, `cover`, `dissolve`, `none`) that also play in reverse when going back, and a per-cell fade for content revealed by a pause.
- Slide overview grid (`o`), jump to a slide by typing its number and `enter`, `g`/`G` first and last, and mouse navigation (click the left or right third, wheel to step, click a card in the overview).
- Live reload: saving the deck or its theme file updates the open presentation in place, keeping the slide and step.
- Step-through code line highlighting with `{1-3|5}` fence groups.
- Live demos: `+exec` code blocks (bash, sh, Python) run on `e` and show their output under the code.
- `-slide`, `-transition`, `-fade`, `-watch` and `-mouse` flags.
- `-check` (reports slides that overflow a `-w` x `-h` screen, no TTY needed) and `-dump` (prints every frame as text), so decks can be verified by agents and in CI.
- `-version` flag; release builds inject the version with `-ldflags "-X main.version=..."`.

Text and titles
- Setext slide titles drawn with a gradient, inline markdown in titles, framed and curly-underlined title styles, subtitles.
- Big titles (`title_size` 2 and 3): block letters everywhere, kitty text sizing where available.
- Text marks: `==highlight==`, `~~strikethrough~~`, faint and underline variants including `[text]{.curly}`.
- Themed GitHub-style callouts (`> [!NOTE]`, `> [!WARNING]` and the rest).

Terminal integration
- Clickable links with OSC 8 (`-links auto|on|off`), with the URL shown dimmed where they are unsupported.
- Deck progress in the terminal tab with OSC 9;4 (`-progress`, front matter `progress`).
- Terminal and capability detection for kitty, Ghostty, WezTerm, iTerm2 and foot, never enabling image protocols or text sizing inside tmux or screen.

Images
- PNG, JPEG and GIF (first frame) with width control (`![image:width:50%](...)`).
- Full-resolution drawing through the kitty graphics protocol (Unicode placeholders), the iTerm2 inline-image protocol and sixel, with a truecolor half-block fallback everywhere else (`-images auto|kitty|sixel|iterm2|blocks|off`).

Speaker notes
- presenterm-compatible speaker notes.
- `-notes` view in a second terminal that follows the presenter (slide, step, timer, notes, next title, deck and theme warnings) and can drive it with the same navigation keys.

Export and sharing
- `-export tape|vhs|freeze`: write a VHS tape, record a GIF/MP4/WebM with VHS, or render one PNG/SVG per slide with Freeze; `-out`, `-format`, `-dry-run`, `-dwell`. Freeze has no PDF output; combine the PNGs.

Themes
- Twenty built-in palette-based themes (tokyonight, catppuccin, gruvbox, dracula, nord, rose-pine, solarized, kanagawa and more), inline color overrides, custom theme files (`.yaml`), `-theme`, `-themes`, and `-background paint` to draw the theme background into every cell.

Documentation and tooling
- User guide (`docs/guide/`), agent documentation (language spec, verified examples, front-matter JSON Schema, `llms.txt`, agent guide and a Claude Code skill) and ready-to-run example decks.
- `internal/docscheck` fails `go test` when docs or examples drift from the code; git pre-commit and Claude Code hooks run it.
- `Makefile` with `build`, `test`, `check-examples` and `release` (cross-compiled static binaries and `SHA256SUMS`).

### Fixed

Robustness
- Backward transitions undo the transition that entered the slide.
- `+exec` runs in the deck's directory, with a timeout and a bounded wait on output pipes; unsupported `+exec` languages report an error instead of running through bash.
- An unterminated speaker note stops at the next directive line.
- Fence edge cases, notes parsing, and theme error handling (theme errors are checked before the notes view; inline `extends` warns).
- Deck and theme warnings show in the `-notes` view.

### Known limitations

See the Known limitations section of the [README](README.md).
