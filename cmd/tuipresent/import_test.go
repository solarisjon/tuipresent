package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/solarisjon/tuipresent/internal/deck"
	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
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
