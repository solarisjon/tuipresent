package main

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/solarisjon/tuipresent/internal/deck"
	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
	"github.com/solarisjon/tuipresent/internal/render"
)

// twoSlides writes a two-slide .pptx called name into its own temp directory
// and returns the path. The first slide has two bullets and a speaker note.
func twoSlides(t *testing.T, name string) string {
	t.Helper()
	d := pptxtest.New()
	d.AddSlide("obj").Title("First").
		Placeholder(pptxtest.PH{Idx: 1}, pptxtest.P("one"), pptxtest.P("two")).
		Notes(pptxtest.P("n1"))
	d.AddSlide("obj").Title("Second").
		Placeholder(pptxtest.PH{Idx: 1}, pptxtest.P("three"))
	path := filepath.Join(t.TempDir(), name)
	if err := d.WriteFile(path); err != nil {
		t.Fatal(err)
	}
	return path
}

// runIn runs the import with dir as the working directory and returns the exit
// code and what it printed.
func runIn(t *testing.T, dir string, o importOpts) (code int, stdout, stderr string) {
	t.Helper()
	t.Chdir(dir)
	if o.w == 0 {
		o.w, o.h = 100, 30 // the flag defaults
	}
	var out, errb bytes.Buffer
	code = runImport(o, &out, &errb)
	return code, out.String(), errb.String()
}

func TestImportWritesTheDeckNextToTheWorkingDirectory(t *testing.T) {
	in := twoSlides(t, "quarterly.pptx")
	cwd := t.TempDir()

	code, stdout, stderr := runIn(t, cwd, importOpts{paths: []string{in}})

	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if want := "wrote quarterly.md: 2 slides, 0 warnings\n"; stdout != want {
		t.Errorf("stdout %q, want %q", stdout, want)
	}
	if stderr != "" {
		t.Errorf("stderr %q, want nothing", stderr)
	}
	if names := dirNames(t, cwd); len(names) != 1 || names[0] != "quarterly.md" {
		t.Errorf("the working directory holds %v, want only quarterly.md (no temp file, no assets directory without images)", names)
	}
	d, err := deck.Load(filepath.Join(cwd, "quarterly.md"))
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Slides) != 2 || d.Slides[0].Title != "First" || d.Slides[1].Title != "Second" {
		t.Errorf("the written deck has %d slides, want First and Second", len(d.Slides))
	}
	if len(d.Slides[0].Notes) != 1 || len(d.Slides[1].Notes) != 0 {
		t.Errorf("notes: slide 1 has %d, slide 2 has %d, want 1 and 0", len(d.Slides[0].Notes), len(d.Slides[1].Notes))
	}
}

func TestImportSummaryUsesTheSingularForOneSlide(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("obj").Title("Only").Placeholder(pptxtest.PH{Idx: 1}, pptxtest.P("one"))
	in := filepath.Join(t.TempDir(), "solo.pptx")
	if err := d.WriteFile(in); err != nil {
		t.Fatal(err)
	}

	_, stdout, _ := runIn(t, t.TempDir(), importOpts{paths: []string{in}})

	if want := "wrote solo.md: 1 slide, 0 warnings\n"; stdout != want {
		t.Errorf("stdout %q, want %q", stdout, want)
	}
}

// dirNames lists the entries of dir.
func dirNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func TestImportRefusesToReplaceAnExistingDeckWithoutForce(t *testing.T) {
	in := twoSlides(t, "quarterly.pptx")
	cwd := t.TempDir()
	mine := filepath.Join(cwd, "quarterly.md")
	if err := os.WriteFile(mine, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := runIn(t, cwd, importOpts{paths: []string{in}})

	if code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if !strings.Contains(stderr, "quarterly.md") || !strings.Contains(stderr, "-force") {
		t.Errorf("stderr %q should name the file and say -force", stderr)
	}
	if stdout != "" {
		t.Errorf("stdout %q, want nothing", stdout)
	}
	if b, _ := os.ReadFile(mine); string(b) != "mine" {
		t.Errorf("the existing file now holds %q", b)
	}
	if names := dirNames(t, cwd); len(names) != 1 {
		t.Errorf("the working directory holds %v, want only the existing deck", names)
	}
}

func TestImportForceReplacesTheDeckAndNothingElse(t *testing.T) {
	in := twoSlides(t, "quarterly.pptx")
	cwd := t.TempDir()
	for name, content := range map[string]string{
		"quarterly.md":                "mine",
		"other.md":                    "other",
		"quarterly_assets/old.png":    "old image",
		"quarterly_assets/keep/me.md": "keep",
	} {
		path := filepath.Join(cwd, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	code, stdout, stderr := runIn(t, cwd, importOpts{paths: []string{in}, force: true})

	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if want := "wrote quarterly.md: 2 slides, 0 warnings\n"; stdout != want {
		t.Errorf("stdout %q, want %q", stdout, want)
	}
	if d, err := deck.Load(filepath.Join(cwd, "quarterly.md")); err != nil || len(d.Slides) != 2 {
		t.Errorf("quarterly.md was not replaced by the converted deck: %v", err)
	}
	for name, want := range map[string]string{"other.md": "other", "quarterly_assets/old.png": "old image", "quarterly_assets/keep/me.md": "keep"} {
		if b, err := os.ReadFile(filepath.Join(cwd, filepath.FromSlash(name))); err != nil || string(b) != want {
			t.Errorf("%s: %q, %v; -force must not touch files it does not write", name, b, err)
		}
	}
}

func TestImportDryRunWritesNothingAndSaysWhatItWouldWrite(t *testing.T) {
	in := twoSlides(t, "quarterly.pptx")
	cwd := t.TempDir()

	code, stdout, stderr := runIn(t, cwd, importOpts{paths: []string{in}, dryRun: true})

	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if want := "would write quarterly.md: 2 slides, 0 warnings\n"; stdout != want {
		t.Errorf("stdout %q, want %q", stdout, want)
	}
	if names := dirNames(t, cwd); len(names) != 0 {
		t.Errorf("a dry run wrote %v", names)
	}
}

func TestImportDryRunFailsWhereTheRealRunWould(t *testing.T) {
	in := twoSlides(t, "quarterly.pptx")
	cwd := t.TempDir()
	if err := os.WriteFile(filepath.Join(cwd, "quarterly.md"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := runIn(t, cwd, importOpts{paths: []string{in}, dryRun: true})

	if code != 1 || !strings.Contains(stderr, "-force") || stdout != "" {
		t.Errorf("exit %d, stdout %q, stderr %q; want exit 1, the -force error and no stdout", code, stdout, stderr)
	}
}

func TestImportOutChoosesTheDeckPath(t *testing.T) {
	in := twoSlides(t, "quarterly.pptx")
	cwd := t.TempDir()
	if err := os.Mkdir(filepath.Join(cwd, "talks"), 0o755); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join("talks", "q3.md")

	code, stdout, stderr := runIn(t, cwd, importOpts{paths: []string{in}, out: out})

	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if want := "wrote " + out + ": 2 slides, 0 warnings\n"; stdout != want {
		t.Errorf("stdout %q, want %q", stdout, want)
	}
	if d, err := deck.Load(filepath.Join(cwd, out)); err != nil || len(d.Slides) != 2 {
		t.Errorf("%s is not the converted deck: %v", out, err)
	}
	if names := dirNames(t, cwd); len(names) != 1 || names[0] != "talks" {
		t.Errorf("the working directory holds %v, want only talks", names)
	}
}

func TestImportThemeIsTheOnlyFrontMatter(t *testing.T) {
	in := twoSlides(t, "quarterly.pptx")
	cwd := t.TempDir()

	code, _, stderr := runIn(t, cwd, importOpts{paths: []string{in}, theme: "nord"})

	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	b, err := os.ReadFile(filepath.Join(cwd, "quarterly.md"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "---\ntheme: nord\n---\n\nFirst\n===\n"; !strings.HasPrefix(string(b), want) {
		t.Errorf("the deck starts with %q, want it to start with %q", firstLines(string(b), 6), want)
	}
	d, err := deck.Load(filepath.Join(cwd, "quarterly.md"))
	if err != nil {
		t.Fatal(err)
	}
	if d.Meta.Theme.Name != "nord" || len(d.Slides) != 2 {
		t.Errorf("theme %q, %d slides; want nord and 2", d.Meta.Theme.Name, len(d.Slides))
	}
}

func TestImportWithoutThemeWritesNoFrontMatter(t *testing.T) {
	in := twoSlides(t, "quarterly.pptx")
	cwd := t.TempDir()

	runIn(t, cwd, importOpts{paths: []string{in}})

	b, err := os.ReadFile(filepath.Join(cwd, "quarterly.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(string(b), "---") {
		t.Errorf("the deck starts with front matter: %q", firstLines(string(b), 4))
	}
}

// firstLines is the first n lines of s, for a failure message.
func firstLines(s string, n int) string {
	lines := strings.SplitAfter(s, "\n")
	if len(lines) > n {
		lines = lines[:n]
	}
	return strings.Join(lines, "")
}

func TestImportRejectsAnUnknownTheme(t *testing.T) {
	in := twoSlides(t, "quarterly.pptx")
	cwd := t.TempDir()

	code, stdout, stderr := runIn(t, cwd, importOpts{paths: []string{in}, theme: "nordd"})

	if code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if !strings.Contains(stderr, `unknown theme "nordd"`) || !strings.Contains(stderr, "nord") {
		t.Errorf("stderr %q should say the theme is unknown and suggest nord", stderr)
	}
	if stdout != "" {
		t.Errorf("stdout %q, want nothing", stdout)
	}
	if names := dirNames(t, cwd); len(names) != 0 {
		t.Errorf("an unknown theme still wrote %v", names)
	}
}

func TestImportThemeFileIsReferencedFromTheDeck(t *testing.T) {
	in := twoSlides(t, "quarterly.pptx")
	cwd := t.TempDir()
	if err := os.Mkdir(filepath.Join(cwd, "talks"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cwd, "brand.yaml"), []byte("extends: nord\naccent: \"#ff8800\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join("talks", "q3.md")

	code, _, stderr := runIn(t, cwd, importOpts{paths: []string{in}, out: out, theme: "brand.yaml"})

	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	d, err := deck.Load(filepath.Join(cwd, out))
	if err != nil {
		t.Fatal(err)
	}
	if got := d.Meta.Theme.Path; got != "../brand.yaml" {
		t.Fatalf("theme path %q (name %q), want ../brand.yaml: the path is relative to the deck", got, d.Meta.Theme.Name)
	}
	r := render.New(d)
	if err := r.ThemeErr(); err != nil {
		t.Fatal(err)
	}
	if got := r.Theme().Palette.Accent; got != "#ff8800" {
		t.Errorf("accent %q, want the theme file's #ff8800", got)
	}
}

func TestImportRejectsAMissingThemeFile(t *testing.T) {
	in := twoSlides(t, "quarterly.pptx")
	cwd := t.TempDir()

	code, _, stderr := runIn(t, cwd, importOpts{paths: []string{in}, theme: "nothere.yaml"})

	if code != 1 || !strings.Contains(stderr, "nothere.yaml") {
		t.Errorf("exit %d, stderr %q; want exit 1 naming nothere.yaml", code, stderr)
	}
	if names := dirNames(t, cwd); len(names) != 0 {
		t.Errorf("a missing theme file still wrote %v", names)
	}
}

func TestImportCannotBeCombinedWithOtherModes(t *testing.T) {
	cases := []struct {
		flag string
		set  func(*importOpts)
	}{
		{"-check", func(o *importOpts) { o.check = true }},
		{"-dump", func(o *importOpts) { o.dump = true }},
		{"-export", func(o *importOpts) { o.export = "tape" }},
		{"-notes", func(o *importOpts) { o.notes = true }},
		{"-install-skill", func(o *importOpts) { o.installSkill = true }},
		{"-print-skill", func(o *importOpts) { o.printSkill = true }},
	}
	in := twoSlides(t, "quarterly.pptx")
	for _, c := range cases {
		t.Run(c.flag, func(t *testing.T) {
			cwd := t.TempDir()
			o := importOpts{paths: []string{in}}
			c.set(&o)

			code, stdout, stderr := runIn(t, cwd, o)

			if code != 2 {
				t.Errorf("exit %d, want 2", code)
			}
			if !strings.Contains(stderr, "-import") || !strings.Contains(stderr, c.flag) {
				t.Errorf("stderr %q should say -import cannot be combined with %s", stderr, c.flag)
			}
			if stdout != "" {
				t.Errorf("stdout %q, want nothing", stdout)
			}
			if names := dirNames(t, cwd); len(names) != 0 {
				t.Errorf("a usage error still wrote %v", names)
			}
		})
	}
}

func TestImportWantsExactlyOnePath(t *testing.T) {
	in := twoSlides(t, "quarterly.pptx")
	for name, paths := range map[string][]string{"none": nil, "two": {in, in}} {
		t.Run(name, func(t *testing.T) {
			cwd := t.TempDir()

			code, stdout, stderr := runIn(t, cwd, importOpts{paths: paths})

			if code != 2 {
				t.Errorf("exit %d, want 2", code)
			}
			if !strings.Contains(stderr, "tuipresent -import deck.pptx") {
				t.Errorf("stderr %q should show the usage", stderr)
			}
			if stdout != "" || len(dirNames(t, cwd)) != 0 {
				t.Errorf("stdout %q, files %v; want nothing", stdout, dirNames(t, cwd))
			}
		})
	}
}

func TestImportReportsAnInputItCannotConvert(t *testing.T) {
	dir := t.TempDir()
	notZip := filepath.Join(dir, "notes.pptx")
	legacy := filepath.Join(dir, "old.ppt")
	strict := filepath.Join(dir, "strict.pptx")
	if err := os.WriteFile(notZip, []byte("just some text"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, append([]byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}, make([]byte, 512)...), 0o644); err != nil {
		t.Fatal(err)
	}
	sd := pptxtest.New()
	sd.Strict = true
	sd.AddSlide("obj").Title("Strict").Placeholder(pptxtest.PH{Idx: 1}, pptxtest.P("one"))
	if err := sd.WriteFile(strict); err != nil {
		t.Fatal(err)
	}

	cases := []struct{ name, path, want string }{
		{"missing file", filepath.Join(dir, "nothere.pptx"), "no such file"},
		{"not a zip", notZip, "not a zip archive"},
		{"legacy .ppt", legacy, "legacy .ppt"},
		{"strict OOXML", strict, "Strict OOXML is not supported; save as a regular .pptx"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cwd := t.TempDir()

			code, stdout, stderr := runIn(t, cwd, importOpts{paths: []string{c.path}})

			if code != 1 {
				t.Errorf("exit %d, want 1", code)
			}
			if !strings.Contains(stderr, c.want) {
				t.Errorf("stderr %q, want it to contain %q", stderr, c.want)
			}
			if stdout != "" || len(dirNames(t, cwd)) != 0 {
				t.Errorf("stdout %q, files %v; want nothing", stdout, dirNames(t, cwd))
			}
		})
	}
}

func TestImportFailsOnAPresentationWithNoSlides(t *testing.T) {
	in := filepath.Join(t.TempDir(), "empty.pptx")
	if err := pptxtest.New().WriteFile(in); err != nil {
		t.Fatal(err)
	}
	cwd := t.TempDir()

	code, stdout, stderr := runIn(t, cwd, importOpts{paths: []string{in}})

	if code != 1 || !strings.Contains(stderr, "no slides to convert") {
		t.Errorf("exit %d, stderr %q; want exit 1 and \"no slides to convert\"", code, stderr)
	}
	if stdout != "" || len(dirNames(t, cwd)) != 0 {
		t.Errorf("stdout %q, files %v; want nothing", stdout, dirNames(t, cwd))
	}
}

func TestImportForceReplacesASymlinkInsteadOfWritingThroughIt(t *testing.T) {
	in := twoSlides(t, "quarterly.pptx")
	cwd := t.TempDir()
	target := filepath.Join(cwd, "precious.md")
	if err := os.WriteFile(target, []byte("precious"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("precious.md", filepath.Join(cwd, "quarterly.md")); err != nil {
		t.Fatal(err)
	}

	code, _, stderr := runIn(t, cwd, importOpts{paths: []string{in}, force: true})

	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if b, _ := os.ReadFile(target); string(b) != "precious" {
		t.Errorf("the symlink's target now holds %q: the import wrote through it", b)
	}
	if d, err := deck.Load(filepath.Join(cwd, "quarterly.md")); err != nil || len(d.Slides) != 2 {
		t.Errorf("quarterly.md is not the converted deck: %v", err)
	}
}

// A deck that does not read back as converted is the converter's bug. The CLI
// still writes it, says so, and exits 1. A correct converter cannot be made to
// produce one, so the verifier is injected.
func TestImportStillWritesTheDeckWhenVerificationFails(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("obj").Title("First").Placeholder(pptxtest.PH{Idx: 1}, pptxtest.P("one"))
	in := filepath.Join(t.TempDir(), "deck.pptx")
	if err := d.WriteFile(in); err != nil {
		t.Fatal(err)
	}
	cwd := t.TempDir()
	var gotSlides, gotNotes int
	verify := func(markdown string, slides, notes int) error {
		gotSlides, gotNotes = slides, notes
		return errors.New("expected 1 slides, parsed 2")
	}

	code, stdout, stderr := runIn(t, cwd, importOpts{paths: []string{in}, verify: verify})

	if code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if !strings.Contains(stderr, "internal error: expected 1 slides, parsed 2") || !strings.Contains(stderr, "bug") {
		t.Errorf("stderr %q should start an internal error with the mismatch and ask for a bug report", stderr)
	}
	if want := "wrote deck.md: 1 slide, 0 warnings\n"; stdout != want {
		t.Errorf("stdout %q, want %q", stdout, want)
	}
	if gotSlides != 1 || gotNotes != 0 {
		t.Errorf("verifier got %d slides and %d notes, want the converter's 1 and 0", gotSlides, gotNotes)
	}
	if d, err := deck.Load(filepath.Join(cwd, "deck.md")); err != nil || len(d.Slides) != 1 {
		t.Errorf("the deck was not written: %v", err)
	}
}

// longList is a three-slide deck whose second slide has forty one-line bullets.
// A titled slide has h-7 body rows (LANGUAGE.md 11.3), so at 100x30 the list
// overflows by 40-23 = 17 rows and the other two slides fit.
func longList(t *testing.T) string {
	t.Helper()
	d := pptxtest.New()
	d.AddSlide("obj").Title("Short").Placeholder(pptxtest.PH{Idx: 1}, pptxtest.P("one"))
	var items []pptxtest.Paragraph
	for i := 1; i <= 40; i++ {
		items = append(items, pptxtest.P("item "+strconv.Itoa(i)))
	}
	d.AddSlide("obj").Title("Long").Placeholder(pptxtest.PH{Idx: 1}, items...)
	d.AddSlide("obj").Title("Also short").Placeholder(pptxtest.PH{Idx: 1}, pptxtest.P("two"))
	in := filepath.Join(t.TempDir(), "long.pptx")
	if err := d.WriteFile(in); err != nil {
		t.Fatal(err)
	}
	return in
}

func TestImportWarnsAboutSlidesThatOverflowButStillSucceeds(t *testing.T) {
	in := longList(t)

	code, stdout, stderr := runIn(t, t.TempDir(), importOpts{paths: []string{in}, w: 100, h: 30})

	if code != 0 {
		t.Errorf("exit %d, want 0: an overflow is advice, not an error", code)
	}
	if want := "slide 2: overflows 100x30 by 17 rows, 0 cols\n"; stderr != want {
		t.Errorf("stderr %q, want %q", stderr, want)
	}
	if want := "wrote long.md: 3 slides, 1 warning\n"; stdout != want {
		t.Errorf("stdout %q, want %q", stdout, want)
	}
}

func TestImportOverflowCheckUsesTheGivenScreenSize(t *testing.T) {
	in := longList(t)

	// 100x80 has 80-7 = 73 body rows: the forty items fit.
	code, stdout, stderr := runIn(t, t.TempDir(), importOpts{paths: []string{in}, w: 100, h: 80})
	if code != 0 || stderr != "" || stdout != "wrote long.md: 3 slides, 0 warnings\n" {
		t.Errorf("at 100x80: exit %d, stdout %q, stderr %q; want a clean import", code, stdout, stderr)
	}

	// 100x20 has 13 body rows: the list overflows by 40-13 = 27 and the
	// one-item slides still fit.
	code, _, stderr = runIn(t, t.TempDir(), importOpts{paths: []string{in}, w: 100, h: 20})
	if want := "slide 2: overflows 100x20 by 27 rows, 0 cols\n"; code != 0 || stderr != want {
		t.Errorf("at 100x20: exit %d, stderr %q, want exit 0 and %q", code, stderr, want)
	}
}

// A hidden slide is skipped by the converter, so a slide's position in the deck
// is not its position in the .pptx. Every warning uses the number the user sees
// in PowerPoint.
func TestImportNumbersEveryWarningByPositionInThePptx(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("obj").Title("Short").Placeholder(pptxtest.PH{Idx: 1}, pptxtest.P("one"))
	d.AddSlide("titleOnly").Title("Backup").Hide()
	var items []pptxtest.Paragraph
	for i := 1; i <= 40; i++ {
		items = append(items, pptxtest.P("item "+strconv.Itoa(i)))
	}
	d.AddSlide("obj").Title("Long").Placeholder(pptxtest.PH{Idx: 1}, items...)
	in := filepath.Join(t.TempDir(), "hidden.pptx")
	if err := d.WriteFile(in); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := runIn(t, t.TempDir(), importOpts{paths: []string{in}})

	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "slide 2: hidden slide skipped") {
		t.Errorf("stderr %q should say slide 2 was skipped", stderr)
	}
	if !strings.Contains(stderr, "slide 3: overflows 100x30 by 17 rows") || strings.Contains(stderr, "slide 2: overflows") {
		t.Errorf("stderr %q should report the long list as slide 3 (its position in the .pptx), not slide 2 (its position in the deck)", stderr)
	}
	if want := "wrote hidden.md: 2 slides, 2 warnings\n"; stdout != want {
		t.Errorf("stdout %q, want %q", stdout, want)
	}
}

func TestImportNeverOverwritesItsInput(t *testing.T) {
	in := twoSlides(t, "deck.pptx")
	before, err := os.ReadFile(in)
	if err != nil {
		t.Fatal(err)
	}

	for _, force := range []bool{false, true} {
		code, stdout, stderr := runIn(t, t.TempDir(), importOpts{paths: []string{in}, out: in, force: force})

		if code != 1 || stdout != "" || !strings.Contains(stderr, "input") {
			t.Errorf("force=%v: exit %d, stdout %q, stderr %q; want exit 1, nothing written, and a message naming the input", force, code, stdout, stderr)
		}
		if after, _ := os.ReadFile(in); !bytes.Equal(after, before) {
			t.Fatalf("force=%v: the input .pptx was changed", force)
		}
	}
}

// pictureDeck is a one-slide deck with a single picture, and the picture's bytes.
func pictureDeck(t *testing.T, name string) (path string, data []byte) {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, 1, 1))
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	d := pptxtest.New()
	m := d.Media("logo.png", b.Bytes())
	d.AddSlide("titleOnly").Title("Logo").Add(pptxtest.Picture(pptxtest.Frame{X: 0, Y: 0, W: 6096000, H: 3000000}, "Logo", m))
	path = filepath.Join(t.TempDir(), name)
	if err := d.WriteFile(path); err != nil {
		t.Fatal(err)
	}
	return path, b.Bytes()
}

func TestImportWritesTheImagesNextToTheDeckAndCountsThem(t *testing.T) {
	in, pngData := pictureDeck(t, "deck.pptx")
	cwd := t.TempDir()

	code, stdout, stderr := runIn(t, cwd, importOpts{paths: []string{in}})

	if code != 0 || stderr != "" {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if want := "wrote deck.md: 1 slide, 0 warnings, 1 image (deck_assets/)\n"; stdout != want {
		t.Errorf("stdout %q, want %q", stdout, want)
	}
	got, err := os.ReadFile(filepath.Join(cwd, "deck_assets", "image01.png"))
	if err != nil || !bytes.Equal(got, pngData) {
		t.Errorf("deck_assets/image01.png: %v, want the picture's bytes", err)
	}
	md, _ := os.ReadFile(filepath.Join(cwd, "deck.md"))
	if !strings.Contains(string(md), "![image:width:50%](deck_assets/image01.png)") {
		t.Errorf("deck.md should reference the image by its relative path:\n%s", md)
	}
	if d, err := deck.Load(filepath.Join(cwd, "deck.md")); err != nil || len(d.Slides) != 1 {
		t.Errorf("the written deck does not load: %v", err)
	}
}

func TestImportRefusesAnExistingAssetsDirectoryAndForceReplacesOnlyItsOwnFiles(t *testing.T) {
	in, pngData := pictureDeck(t, "deck.pptx")
	cwd := t.TempDir()
	if err := os.MkdirAll(filepath.Join(cwd, "deck_assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(cwd, "deck_assets", "mine.txt")
	stale := filepath.Join(cwd, "deck_assets", "image01.png")
	if err := os.WriteFile(other, []byte("keep me"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := runIn(t, cwd, importOpts{paths: []string{in}})
	if code != 1 || stdout != "" || !strings.Contains(stderr, "deck_assets") || !strings.Contains(stderr, "-force") {
		t.Errorf("without -force: exit %d, stdout %q, stderr %q; want exit 1 naming deck_assets and -force", code, stdout, stderr)
	}
	if _, err := os.Stat(filepath.Join(cwd, "deck.md")); err == nil {
		t.Error("without -force: the deck was written anyway")
	}
	if got, _ := os.ReadFile(stale); string(got) != "old" {
		t.Error("without -force: an existing image was touched")
	}

	code, _, stderr = runIn(t, cwd, importOpts{paths: []string{in}, force: true})
	if code != 0 {
		t.Fatalf("with -force: exit %d, stderr %q", code, stderr)
	}
	if got, _ := os.ReadFile(stale); !bytes.Equal(got, pngData) {
		t.Error("with -force: image01.png was not replaced")
	}
	if got, _ := os.ReadFile(other); string(got) != "keep me" {
		t.Error("with -force: a file the import does not write was changed or deleted")
	}
}

func TestImportPrintsTheConversionWarningsAsGivenAndCountsThem(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Title("One")
	d.AddSlide("titleOnly").Title("Backup").Hide()
	in := filepath.Join(t.TempDir(), "warn.pptx")
	if err := d.WriteFile(in); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := runIn(t, t.TempDir(), importOpts{paths: []string{in}})

	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if want := "slide 2: hidden slide skipped\n"; stderr != want {
		t.Errorf("stderr %q, want %q", stderr, want)
	}
	if want := "wrote warn.md: 1 slide, 1 warning\n"; stdout != want {
		t.Errorf("stdout %q, want %q", stdout, want)
	}
}

// Conversion warnings and overflow warnings are one list, sorted by slide.
func TestImportSortsConversionAndOverflowWarningsBySlide(t *testing.T) {
	d := pptxtest.New()
	var items []pptxtest.Paragraph
	for i := 1; i <= 40; i++ {
		items = append(items, pptxtest.P("item "+strconv.Itoa(i)))
	}
	d.AddSlide("obj").Title("Long").Placeholder(pptxtest.PH{Idx: 1}, items...) // slide 1 overflows
	d.AddSlide("titleOnly").Title("Chart").Add(pptxtest.GraphicFrame(pptxtest.Frame{X: 914400, Y: 914400, W: 4572000, H: 2743200}, pptxtest.ChartURI))
	in := filepath.Join(t.TempDir(), "mixed.pptx")
	if err := d.WriteFile(in); err != nil {
		t.Fatal(err)
	}

	code, _, stderr := runIn(t, t.TempDir(), importOpts{paths: []string{in}})

	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	lines := strings.Split(strings.TrimSpace(stderr), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "slide 1: overflows") || !strings.HasPrefix(lines[1], "slide 2: chart skipped") {
		t.Errorf("stderr lines = %q, want the slide 1 overflow line, then the slide 2 chart line", lines)
	}
}

func TestImportRefusesAnOutputDirectoryThatDoesNotExistEvenInADryRun(t *testing.T) {
	in := twoSlides(t, "deck.pptx")
	for _, dry := range []bool{false, true} {
		code, stdout, stderr := runIn(t, t.TempDir(), importOpts{paths: []string{in}, out: filepath.Join("no", "such", "dir", "x.md"), dryRun: dry})

		if code != 1 || stdout != "" {
			t.Errorf("dryRun=%v: exit %d, stdout %q, want exit 1 and nothing on stdout", dry, code, stdout)
		}
		if !strings.Contains(stderr, "directory") || !strings.Contains(stderr, filepath.Join("no", "such", "dir")) || strings.Contains(stderr, ".tmp") {
			t.Errorf("dryRun=%v: stderr %q should name the missing directory and not a temporary file", dry, stderr)
		}
	}
}
