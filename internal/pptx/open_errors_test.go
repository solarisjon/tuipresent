package pptx_test

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/solarisjon/tuipresent/internal/pptx"
	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
)

// writeFile writes data to a new file in t.TempDir() and returns its path.
func writeFile(t *testing.T, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestOpenRejectsAFileThatIsNotAZip(t *testing.T) {
	_, err := pptx.Open(writeFile(t, "notes.pptx", []byte("this is plain text, not a zip archive")))

	if !errors.Is(err, pptx.ErrNotZip) {
		t.Fatalf("err = %v, want pptx.ErrNotZip", err)
	}
	if !strings.Contains(err.Error(), ".pptx") {
		t.Errorf("error %q should mention .pptx", err)
	}
}

func TestOpenRejectsALegacyPptFileAndSaysToSaveAsPptx(t *testing.T) {
	// The OLE compound file signature that every .ppt (and every encrypted
	// .pptx) starts with: D0 CF 11 E0 A1 B1 1A E1.
	ole := append([]byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}, make([]byte, 512)...)

	_, err := pptx.Open(writeFile(t, "old.ppt", ole))

	if !errors.Is(err, pptx.ErrLegacyPPT) {
		t.Fatalf("err = %v, want pptx.ErrLegacyPPT", err)
	}
	if !strings.Contains(err.Error(), "save as a regular .pptx") {
		t.Errorf("error %q should tell the user to save as .pptx", err)
	}
}

func TestOpenFailsLoudlyOnStrictOOXML(t *testing.T) {
	d := pptxtest.New()
	d.Strict = true
	d.AddSlide("titleOnly").Title("Hello")

	_, err := pptx.Open(d.Write(t))

	if !errors.Is(err, pptx.ErrStrict) {
		t.Fatalf("err = %v, want pptx.ErrStrict", err)
	}
	if got, want := err.Error(), "Strict OOXML is not supported; save as a regular .pptx"; got != want {
		t.Errorf("error = %q, want %q", got, want)
	}
}

func TestOpenRejectsARelationshipTargetThatEscapesThePackage(t *testing.T) {
	// From ppt/presentation.xml, ../../ climbs out of the package root.
	for _, target := range []string{"../../evil.xml", `..\..\evil.xml`} {
		t.Run(target, func(t *testing.T) {
			d := pptxtest.New()
			d.AddSlide("titleOnly").Title("Hello").PartTarget(target)

			_, err := pptx.Open(d.Write(t))

			if !errors.Is(err, pptx.ErrBadPackage) || !strings.Contains(err.Error(), "escapes the package") {
				t.Fatalf("err = %v, want pptx.ErrBadPackage mentioning that the target escapes the package", err)
			}
		})
	}
}

func TestOpenReportsAMissingPartByName(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Title("Hello").PartTarget("slides/nope.xml")

	_, err := pptx.Open(d.Write(t))

	if !errors.Is(err, pptx.ErrBadPackage) || !strings.Contains(err.Error(), "ppt/slides/nope.xml") {
		t.Fatalf("err = %v, want pptx.ErrBadPackage naming ppt/slides/nope.xml", err)
	}
}

func TestOpenIgnoresZipSlipNamesDirectoryEntriesAndContentTypesForMissingParts(t *testing.T) {
	// archive/zip refuses insecure names under this setting (a possible future
	// default). The reader never turns an entry name into a path, so it must not care.
	t.Setenv("GODEBUG", "zipinsecurepath=0")
	d := pptxtest.New()
	d.AddSlide("titleOnly").Title("Hello")
	// What a generator can legitimately or maliciously leave in the archive.
	d.RawEntry("../x", []byte("zip slip"))
	d.RawEntry(`..\x`, []byte("zip slip, backslashes"))
	d.RawEntry("/abs/x", []byte("absolute"))
	d.RawEntry("ppt/slides/", nil) // a directory entry
	d.RawEntry("[Content_Types].xml", []byte(`<?xml version="1.0"?>`+
		`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">`+
		`<Override PartName="/ppt/slideMasters/slideMaster2.xml" ContentType="application/xml"/></Types>`))

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	if len(p.Slides) != 1 || titleText(t, p.Slides[0]) != "Hello" {
		t.Errorf("deck did not read normally: %+v", p.Slides)
	}
	for _, name := range []string{"x", "../x", "/abs/x"} {
		if _, err := os.Stat(name); err == nil {
			t.Errorf("%s exists: an entry name was used as a path", name)
		}
	}
}

// deckWithEntries returns a one-slide deck padded with unused raw entries so
// that its zip archive has exactly n entries.
func deckWithEntries(t *testing.T, n int) *pptxtest.Deck {
	t.Helper()
	d := pptxtest.New()
	d.AddSlide("titleOnly").Title("Hello")
	zr, err := zip.NewReader(bytes.NewReader(d.Bytes()), int64(len(d.Bytes())))
	if err != nil {
		t.Fatal(err)
	}
	for i := len(zr.File); i < n; i++ {
		d.RawEntry(fmt.Sprintf("customXml/item%d.xml", i), []byte("<x/>"))
	}
	return d
}

func TestOpenAccepts20000ZipEntriesAndRejects20001(t *testing.T) {
	if _, err := pptx.Open(deckWithEntries(t, 20000).Write(t)); err != nil {
		t.Errorf("20000 entries: %v, want success", err)
	}

	_, err := pptx.Open(deckWithEntries(t, 20001).Write(t))

	if !errors.Is(err, pptx.ErrLimit) || !strings.Contains(err.Error(), "entries") {
		t.Fatalf("20001 entries: err = %v, want pptx.ErrLimit mentioning entries", err)
	}
}

func TestOpenRejectsAnXMLPartThatDeclaresMoreThanTheLimitWithoutReadingIt(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Title("Hello")
	// Four bytes that are not valid deflate data, declared as a terabyte. If the
	// reader tried to decompress them the error would be a flate error, not a
	// limit error.
	d.RawEntryHeader(zip.FileHeader{
		Name:               "ppt/slides/slide1.xml",
		Method:             zip.Deflate,
		CompressedSize64:   4,
		UncompressedSize64: 1 << 40,
	}, []byte{0xFF, 0xFF, 0xFF, 0xFF})

	_, err := pptx.Open(d.Write(t))

	if !errors.Is(err, pptx.ErrLimit) || !strings.Contains(err.Error(), "ppt/slides/slide1.xml") {
		t.Fatalf("err = %v, want pptx.ErrLimit naming ppt/slides/slide1.xml", err)
	}
}

// lower sets a limit variable for the duration of the test.
func lower[T int | int64](t *testing.T, limit *T, to T) {
	t.Helper()
	old := *limit
	*limit = to
	t.Cleanup(func() { *limit = old })
}

func TestOpenStopsWhenTheTotalReadBudgetIsSpent(t *testing.T) {
	// Each slide part holds a 20000 byte title, so two of them are more than
	// 40000 bytes whatever else the package contains, and one is well under.
	lower(t, &pptx.MaxTotalRead, 40000)
	title := strings.Repeat("a", 20000)
	deckOf := func(slides int) string {
		d := pptxtest.New()
		for i := 0; i < slides; i++ {
			d.AddSlide("titleOnly").Title(title)
		}
		return d.Write(t)
	}

	if _, err := pptx.Open(deckOf(1)); err != nil {
		t.Errorf("one slide: %v, want success", err)
	}

	_, err := pptx.Open(deckOf(2))

	if !errors.Is(err, pptx.ErrLimit) || !strings.Contains(err.Error(), "total") {
		t.Fatalf("two slides: err = %v, want pptx.ErrLimit mentioning the total", err)
	}
}

func TestOpenRejectsAnXMLPartWithTooManyElements(t *testing.T) {
	// Not one of the spec's four limits: a 32 MiB part of "<a/>" would otherwise
	// become millions of tree nodes. Each paragraph below is four elements.
	lower(t, &pptx.MaxXMLElements, 50)
	var paras []pptxtest.Paragraph
	for i := 0; i < 20; i++ {
		paras = append(paras, pptxtest.P("line"))
	}
	d := pptxtest.New()
	d.AddSlide("titleOnly").Placeholder(pptxtest.PH{Type: "title"}, paras...)

	_, err := pptx.Open(d.Write(t))

	if !errors.Is(err, pptx.ErrLimit) || !strings.Contains(err.Error(), "elements") {
		t.Fatalf("err = %v, want pptx.ErrLimit mentioning elements", err)
	}
}

// Part names are cleaned and never end in "/", so an archive's directory entry
// cannot be mistaken for a part: aiming a relationship at one finds nothing.
func TestADirectoryEntryIsNotAPart(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Title("Hello").PartTarget("slides/") // the directory entry below
	d.RawEntry("ppt/slides/", nil)

	_, err := pptx.Open(d.Write(t))

	if !errors.Is(err, pptx.ErrBadPackage) || !strings.Contains(err.Error(), "missing part ppt/slides") {
		t.Fatalf("err = %v, want pptx.ErrBadPackage: missing part ppt/slides", err)
	}
}

func TestOpenReportsAPartThatIsNotWellFormedXMLByName(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Title("Hello")
	d.RawEntry("ppt/slides/slide1.xml", []byte("<p:sld><p:cSld>this is cut off"))

	_, err := pptx.Open(d.Write(t))

	if !errors.Is(err, pptx.ErrBadPackage) || !strings.Contains(err.Error(), "ppt/slides/slide1.xml") {
		t.Fatalf("err = %v, want pptx.ErrBadPackage naming ppt/slides/slide1.xml", err)
	}
}

func TestOpenRejectsGroupsNestedDeeperThanTheLimit(t *testing.T) {
	// Reading groups recurses once per level, so a hostile file could nest them
	// until the stack is gone. Real decks nest a handful of levels.
	lower(t, &pptx.MaxGroupDepth, 2)
	f := pptxtest.Frame{X: 0, Y: 0, W: 1000, H: 1000}
	leaf := pptxtest.TextBox(f, pptxtest.P("deep"))
	nest := func(levels int) pptxtest.Shape {
		s := leaf
		for i := 0; i < levels; i++ {
			s = pptxtest.Group(f, f, s)
		}
		return s
	}
	ok := pptxtest.New()
	ok.AddSlide("titleOnly").Add(nest(2))
	if _, err := pptx.Open(ok.Write(t)); err != nil {
		t.Errorf("two levels: %v, want success", err)
	}
	tooDeep := pptxtest.New()
	tooDeep.AddSlide("titleOnly").Add(nest(3))

	_, err := pptx.Open(tooDeep.Write(t))

	if !errors.Is(err, pptx.ErrLimit) || !strings.Contains(err.Error(), "groups") {
		t.Fatalf("three levels: err = %v, want pptx.ErrLimit mentioning groups", err)
	}
}
