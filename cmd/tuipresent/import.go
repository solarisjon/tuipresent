package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/solarisjon/tuipresent/internal/convert"
	"github.com/solarisjon/tuipresent/internal/deck"
	"github.com/solarisjon/tuipresent/internal/pptx"
	"github.com/solarisjon/tuipresent/internal/render"
)

// importUsage is the command line of -import, for the usage text.
const importUsage = "tuipresent -import deck.pptx [-out DECK.md] [-theme NAME] [-force] [-dry-run] [-w N] [-h N]"

// importOpts are the -import settings.
type importOpts struct {
	paths  []string // the positional arguments: exactly one, the .pptx
	out    string   // -out: the deck to write
	theme  string   // -theme
	force  bool     // -force: replace an existing deck
	dryRun bool     // -dry-run: say what would be written, write nothing
	w, h   int

	// The modes -import cannot be combined with. main.go copies its flags
	// here so that runImport owns the conflict check.
	check, dump, notes, installSkill, printSkill bool
	export                                       string // -export MODE

	// verify checks that the deck reads back as converted; nil means
	// convert.Verify. A correct converter cannot be made to fail it, so a test
	// injects one to see what the CLI does then.
	verify func(markdown string, slides, notes int) error
}

// conflicts names the flags set that -import cannot be combined with.
func (o importOpts) conflicts() []string {
	var out []string
	for _, m := range []struct {
		flag string
		set  bool
	}{
		{"-check", o.check}, {"-dump", o.dump}, {"-export", o.export != ""},
		{"-notes", o.notes}, {"-install-skill", o.installSkill}, {"-print-skill", o.printSkill},
	} {
		if m.set {
			out = append(out, m.flag)
		}
	}
	return out
}

// runImport converts a .pptx into a deck and returns the exit status.
func runImport(o importOpts, stdout, stderr io.Writer) int {
	if c := o.conflicts(); len(c) > 0 {
		fmt.Fprintf(stderr, "-import cannot be combined with %s\n", strings.Join(c, ", "))
		return 2
	}
	if len(o.paths) != 1 {
		fmt.Fprintln(stderr, "usage: "+importUsage)
		return 2
	}
	input := o.paths[0]
	var theme deck.Theme
	if o.theme != "" {
		var err error
		if theme, err = importTheme(o.theme); err != nil {
			fmt.Fprintln(stderr, "-theme:", err)
			return 1
		}
	}
	p, err := pptx.Open(input)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	out := o.out
	if out == "" {
		out = stemOf(input) + ".md"
	}
	if st, err := os.Stat(filepath.Dir(out)); err != nil || !st.IsDir() {
		fmt.Fprintf(stderr, "%s: the output directory does not exist\n", filepath.Dir(out))
		return 1
	}
	if sameFile(input, out) {
		fmt.Fprintf(stderr, "%s is the input; choose another -out so the .pptx is not overwritten\n", out)
		return 1
	}
	assetsDir := stemOf(out) + "_assets"
	res, err := convert.Deck(p, convert.Options{AssetsDir: assetsDir})
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	markdown := themeFrontMatter(theme, out) + res.Markdown
	if !o.force {
		if err := refuseExisting(out, assetsDir, len(res.Assets) > 0); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}
	// A deck that does not parse into the slides and notes that were
	// converted is the converter's bug, not the user's. It is still written,
	// so the work is not lost, and the exit status says it is suspect.
	status := 0
	verify := o.verify
	if verify == nil {
		verify = convert.Verify
	}
	if err := verify(markdown, res.Slides, res.Notes); err != nil {
		fmt.Fprintf(stderr, "internal error: %v\nthe deck does not read back as converted; please report this as a bug, with the .pptx if you can share it: https://github.com/solarisjon/tuipresent/issues\n", err)
		status = 1
	}
	verb := "would write"
	if !o.dryRun {
		verb = "wrote"
		if err := writeImport(out, assetsDir, markdown, res.Assets); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}
	// The conversion's own warnings come first; they are the converter's
	// words, one line each, as they were given.
	warnings := append(slices.Clone(res.Warnings), overflowWarnings(markdown, filepath.Dir(out), o.w, o.h, res.Sources)...)
	sortBySlide(warnings)
	for _, w := range warnings {
		fmt.Fprintln(stderr, w)
	}
	fmt.Fprintf(stdout, "%s %s: %s\n", verb, out, importSummary(res.Slides, len(warnings), len(res.Assets), filepath.Join(filepath.Dir(out), assetsDir)))
	return status
}

// sortBySlide orders "slide N: ..." lines by N, keeping the order of lines for
// one slide as they were produced. A line without a slide number sorts first.
func sortBySlide(lines []string) {
	slideOf := func(line string) int {
		var n int
		fmt.Sscanf(line, "slide %d:", &n)
		return n
	}
	slices.SortStableFunc(lines, func(a, b string) int { return slideOf(a) - slideOf(b) })
}

// overflowWarnings is the advisory pass of -check: one line for every slide of
// markdown that overflows a w x h screen. dir is where the deck is written, so
// its images are found. sources[i] is the position in the .pptx of slide i+1 of
// the deck: like the conversion's own warnings, these number a slide as the user
// sees it in PowerPoint, which is not its position in the deck once a hidden
// slide has been skipped.
func overflowWarnings(markdown, dir string, w, h int, sources []int) []string {
	d, err := deck.Parse(markdown)
	if err != nil {
		return nil // Verify has reported it
	}
	d.Dir = dir
	r := render.New(d)
	var out []string
	for i := range d.Slides {
		if rows, cols := r.Overflow(i, w, h); rows > 0 || cols > 0 {
			n := i + 1
			if i < len(sources) {
				n = sources[i]
			}
			out = append(out, fmt.Sprintf("slide %d: overflows %dx%d by %d rows, %d cols", n, w, h, rows, cols))
		}
	}
	return out
}

// importTheme resolves -theme the way the presenter does (deckFlags): a
// .yaml or .yml argument is a theme file, anything else a built-in name. An
// unreadable or invalid file is an error, as for the presenter. A name that is
// not a built-in is only a warning there (it renders in dark); an import
// refuses it, since the deck would carry a theme nobody can load. It returns
// the theme as the deck's front matter would hold it; a theme file is made
// absolute.
func importTheme(theme string) (deck.Theme, error) {
	d := &deck.Deck{}
	deckFlags{theme: theme}.apply(d)
	r := render.New(d)
	if err := r.ThemeErr(); err != nil {
		return deck.Theme{}, err
	}
	if w := r.ThemeWarnings(); len(w) > 0 {
		return deck.Theme{}, errors.New(strings.Replace(w[0], ", using dark", "", 1))
	}
	return d.Meta.Theme, nil
}

// themeFrontMatter is the front matter that selects theme, or "" for none. A
// built-in is `theme: NAME`. A theme file is written as a path relative to the
// directory of the deck at out, which is how the deck reads it; if no relative
// path exists, the absolute one is kept.
func themeFrontMatter(theme deck.Theme, out string) string {
	if theme.Path != "" {
		path := theme.Path
		if dir, err := filepath.Abs(filepath.Dir(out)); err == nil {
			if rel, err := filepath.Rel(dir, theme.Path); err == nil {
				path = rel
			}
		}
		return "---\ntheme:\n  path: '" + strings.ReplaceAll(filepath.ToSlash(path), "'", "''") + "'\n---\n\n"
	}
	if theme.Name != "" {
		return "---\ntheme: " + strings.ToLower(strings.TrimSpace(theme.Name)) + "\n---\n\n"
	}
	return ""
}

// stemOf is the base name of path without its extension.
func stemOf(path string) string {
	return strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
}

// refuseExisting is an error naming the deck, or the assets directory when
// there are assets to put in it, if it already exists.
func refuseExisting(out, assetsDir string, hasAssets bool) error {
	targets := []string{out}
	if hasAssets {
		targets = append(targets, filepath.Join(filepath.Dir(out), assetsDir))
	}
	for _, t := range targets {
		if _, err := os.Lstat(t); err == nil {
			return fmt.Errorf("%s already exists; use -force to overwrite", t)
		}
	}
	return nil
}

// writeImport writes the assets, then the deck. The deck goes to a temporary
// file in its own directory first and is renamed into place once everything
// else is written, so a failed import never leaves a half-written deck. The
// temporary file is made before the assets so that an unwritable output
// directory fails before anything else is written. Nothing is deleted, and a
// file is replaced, never written through, so a symlink in its place stays a
// problem for its owner and not for whatever it points at.
func writeImport(out, assetsDir, markdown string, assets []convert.Asset) error {
	tmp, err := stageFile(out)
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // a no-op once renamed
	if len(assets) > 0 {
		dir := filepath.Join(filepath.Dir(out), assetsDir)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		for _, a := range assets {
			if err := replaceFile(filepath.Join(dir, a.Name), a.Data); err != nil {
				return err
			}
		}
	}
	return replaceWith(tmp, []byte(markdown), out)
}

// replaceFile replaces path with data through a temporary file and a rename.
func replaceFile(path string, data []byte) error {
	tmp, err := stageFile(path)
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // a no-op once renamed
	return replaceWith(tmp, data, path)
}

// stageFile makes an empty temporary file next to path, with the permissions
// of an ordinary file.
func stageFile(path string) (*os.File, error) {
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return nil, err
	}
	if err := f.Chmod(0o644); err != nil {
		f.Close()
		os.Remove(f.Name())
		return nil, err
	}
	return f, nil
}

// replaceWith fills the staged file tmp with data and renames it to path.
func replaceWith(tmp *os.File, data []byte, path string) error {
	_, err := tmp.Write(data)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// importSummary is what follows "wrote DECK: " on the summary line; assets is
// the path of the assets directory.
func importSummary(slides, warnings, images int, assets string) string {
	s := fmt.Sprintf("%s, %s", count(slides, "slide"), count(warnings, "warning"))
	if images > 0 {
		s += fmt.Sprintf(", %s (%s/)", count(images, "image"), assets)
	}
	return s
}

// count is "1 slide" or "2 slides".
func count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// sameFile reports whether a and b name the same file, or would: one that does
// not exist yet is compared by its absolute path.
func sameFile(a, b string) bool {
	ai, aerr := os.Stat(a)
	bi, berr := os.Stat(b)
	if aerr == nil && berr == nil {
		return os.SameFile(ai, bi)
	}
	aa, aerr := filepath.Abs(a)
	ba, berr := filepath.Abs(b)
	return aerr == nil && berr == nil && aa == ba
}
