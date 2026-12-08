// Package pptxtest builds small, deterministic .pptx files for tests.
//
// It is scaffolding for the internal/pptx reader and the converter built on it:
// a test describes a deck in a few lines, calls Write, and gets the path of a
// real zip package in t.TempDir(). The same Deck always produces the same bytes
// (sorted entries, fixed timestamps), so a deck built here can also be committed
// as a golden fixture.
//
// The builder writes what PowerPoint writes: a presentation part with a
// sldIdLst, one slide master with text styles, a set of slide layouts, slides
// with their relationships and, on request, notes slides. Every part is plain
// OOXML text, and Raw (with Slide.Add) lets a test add any shape XML the typed
// helpers do not cover; RawEntry and RawEntryHeader do the same for whole zip
// entries. Misuse (an unknown layout type, say) panics: this is test code.
//
// Units are EMU (English Metric Units: 914400 per inch, 12700 per point) for
// positions and sizes, and hundredths of a point for font sizes (sz="1800" is
// 18 pt), exactly as in the XML, so that a test's expected values read straight
// from the OOXML.
package pptxtest

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// Standard slide sizes in EMU.
const (
	Width16x9  int64 = 12192000
	Height16x9 int64 = 6858000
	Width4x3   int64 = 9144000
	Height4x3  int64 = 6858000
)

// Deck describes a presentation. Create one with New, add slides, then call
// Write (or Bytes).
type Deck struct {
	// Width and Height are the slide size in EMU. New sets 16:9
	// (12192000 x 6858000); WithSlideSize or direct assignment changes it.
	Width, Height int64

	// Strict writes the package with Strict OOXML namespaces and relationship
	// types (http://purl.oclc.org/ooxml/...) instead of the Transitional ones
	// PowerPoint writes by default.
	Strict bool

	// DefaultTextStyle is the inner XML of the presentation's
	// p:defaultTextStyle (a:lvl1pPr ... a:lvl9pPr). Empty means PowerPoint's
	// usual one, 18 pt at every level without bullets; NoDefaultTextStyle
	// writes none at all.
	DefaultTextStyle   string
	NoDefaultTextStyle bool

	// Master holds the text styles of the one slide master. New fills in
	// PowerPoint's usual defaults (44 pt titles without bullets, bulleted body
	// text from 28 pt down); a test replaces a field to change what slides
	// inherit.
	Master Master

	layouts []*Layout
	slides  []*Slide
	media   []*Media
	raw     []rawEntry
}

// Media is a file in ppt/media, such as an image. Create one with Deck.Media
// and refer to it from any number of pictures.
type Media struct {
	name string
	data []byte
}

// Media adds a part ppt/media/<name> holding data. The name's extension is
// only a name: a picture's format is whatever the bytes are, as in real files
// where a .jpg may hold PNG data.
func (d *Deck) Media(name string, data []byte) *Media {
	m := &Media{name: name, data: data}
	d.media = append(d.media, m)
	return m
}

type rawEntry struct {
	header *zip.FileHeader // nil: a normal deflated entry named name
	name   string
	data   []byte
}

// RawEntry adds a zip entry with exactly this name and content, deflated like
// the others. If the package already has a part of that name, the raw entry
// replaces it, so a test can swap in a broken slide or a hand-written
// [Content_Types].xml. A name ending in "/" makes a directory entry. Names are
// not checked: "../x", a backslash name and "/abs" are all allowed, which is the
// point. Raw entries are written after the generated parts, in the order added.
func (d *Deck) RawEntry(name string, data []byte) {
	d.raw = append(d.raw, rawEntry{name: name, data: data})
}

// RawEntryHeader adds an entry through zip.Writer.CreateRaw: the header (name,
// method, CRC32, CompressedSize64 and UncompressedSize64) is written exactly
// as given and data is written as is, neither compressed nor checked. A test
// uses it to declare a huge UncompressedSize64 for a few bytes of data. It
// replaces a generated part of the same name, like RawEntry.
func (d *Deck) RawEntryHeader(h zip.FileHeader, data []byte) {
	d.raw = append(d.raw, rawEntry{header: &h, name: h.Name, data: data})
}

// Option configures New.
type Option func(*Deck)

// WithSlideSize sets the slide size in EMU, for example
// WithSlideSize(Width4x3, Height4x3).
func WithSlideSize(width, height int64) Option {
	return func(d *Deck) { d.Width, d.Height = width, height }
}

// New returns a 16:9 deck with a master and the standard layouts (see
// Layout) and no slides.
func New(opts ...Option) *Deck {
	d := &Deck{Width: Width16x9, Height: Height16x9, Master: defaultMaster()}
	d.layouts = defaultLayouts()
	for _, o := range opts {
		o(d)
	}
	return d
}

// Master is the slide master's text styles. Each field is the inner XML of the
// matching element of p:txStyles (a sequence of a:lvl1pPr ... a:lvl9pPr).
type Master struct {
	TitleStyle string // p:titleStyle: title and ctrTitle placeholders
	BodyStyle  string // p:bodyStyle: body, obj and subTitle placeholders

	// TitleLstStyle and BodyLstStyle are the inner XML of a:lstStyle in the
	// master's own title and body placeholders. PowerPoint leaves them empty;
	// other generators put sizes and bullets there.
	TitleLstStyle string
	BodyLstStyle  string
}

// Layout is one slide layout: its type attribute and the placeholders on it.
type Layout struct {
	// Type is the value of p:sldLayout/@type: "title", "obj", "secHead",
	// "twoObj", "twoTxTwoObj", "titleOnly", or any other value a test wants.
	Type string
	Name string
	// Placeholders are the layout's shapes. Tests change their LstStyle to
	// change what slides inherit.
	Placeholders []*LayoutPlaceholder
}

// LayoutPlaceholder is a placeholder on a layout.
type LayoutPlaceholder struct {
	PH PH
	// Frame is the placeholder's position; nil writes an empty p:spPr.
	Frame *Frame
	// LstStyle is the inner XML of the placeholder's a:lstStyle: a:lvl1pPr
	// ... a:lvl9pPr elements holding bullets (a:buNone, a:buChar) and sizes
	// (a:defRPr sz="2400").
	LstStyle string
}

// Layout returns the layout with the given type, for a test that needs to
// change it. It panics if the deck has none.
func (d *Deck) Layout(typ string) *Layout {
	for _, l := range d.layouts {
		if l.Type == typ {
			return l
		}
	}
	panic("pptxtest: no layout of type " + typ)
}

// Slide is one slide of a Deck.
type Slide struct {
	deck   *Deck
	layout *Layout
	file   int
	shapes []Shape

	notes     []Paragraph
	hasNotes  bool
	notesFile int
	hidden    bool
	target    string // verbatim relationship target from presentation.xml, if set
}

// AddSlide appends a slide that uses the layout of the given type. Slides are
// listed in sldIdLst in the order they are added, which is the presentation
// order; File decides which part name each one is stored under.
func (d *Deck) AddSlide(layoutType string) *Slide {
	s := &Slide{deck: d, layout: d.Layout(layoutType), file: len(d.slides) + 1}
	d.slides = append(d.slides, s)
	return s
}

// File sets the number in the slide's part name: File(7) stores the slide as
// ppt/slides/slide7.xml. The default is the slide's position, so a test that
// shuffles the numbers proves a reader follows sldIdLst and not file names.
func (s *Slide) File(n int) *Slide {
	s.file = n
	return s
}

// Notes gives the slide a notes slide whose body placeholder holds the given
// paragraphs. Like PowerPoint's own notes slides it also carries a slide image
// placeholder and a slide number placeholder (with a slidenum field), which a
// reader must not mistake for notes text.
func (s *Slide) Notes(ps ...Paragraph) *Slide {
	s.hasNotes, s.notes = true, ps
	if s.notesFile == 0 {
		s.notesFile = s.file
	}
	return s
}

// NotesFile sets the number in the notes slide's part name (ppt/notesSlides/
// notesSlide<n>.xml). The default is the slide's own file number; a test that
// sets something else proves a reader follows relationships and does not guess
// notesSlide<N> for slide<N>. Call it after Notes.
func (s *Slide) NotesFile(n int) *Slide {
	s.notesFile = n
	return s
}

// PartTarget sets the Target attribute of the relationship from
// ppt/presentation.xml to this slide, verbatim and unvalidated. The slide part
// itself is still written under its own file name. Use it to write hostile or
// odd targets such as "../../evil.xml".
func (s *Slide) PartTarget(target string) *Slide {
	s.target = target
	return s
}

// Hide marks the slide hidden (show="0").
func (s *Slide) Hide() *Slide {
	s.hidden = true
	return s
}

// Bytes returns the .pptx package as zip bytes.
func (d *Deck) Bytes() []byte {
	parts := d.parts()
	if d.Strict {
		for n, data := range parts {
			parts[n] = strictify(data)
		}
	}
	for _, r := range d.raw {
		delete(parts, r.name)
	}
	names := make([]string, 0, len(parts))
	for n := range parts {
		names = append(names, n)
	}
	sort.Strings(names)

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, n := range names {
		fh := &zip.FileHeader{Name: n, Method: zip.Deflate, Modified: time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)}
		fh.SetMode(0o644)
		w, err := zw.CreateHeader(fh)
		if err != nil {
			panic(err)
		}
		if _, err := w.Write(parts[n]); err != nil {
			panic(err)
		}
	}
	for _, r := range d.raw {
		var w io.Writer
		var err error
		if r.header != nil {
			w, err = zw.CreateRaw(r.header)
		} else {
			fh := &zip.FileHeader{Name: r.name, Method: zip.Deflate, Modified: time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)}
			fh.SetMode(0o644)
			w, err = zw.CreateHeader(fh)
		}
		if err != nil {
			panic(err)
		}
		if _, err := w.Write(r.data); err != nil {
			panic(err)
		}
	}
	if err := zw.Close(); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// strictify rewrites the Transitional namespace and relationship URLs of a part
// into their Strict counterparts. The package-level relationships namespace
// (.../package/2006/relationships) is the same in both and is left alone.
func strictify(data []byte) []byte {
	r := strings.NewReplacer(
		"http://schemas.openxmlformats.org/drawingml/2006/main", "http://purl.oclc.org/ooxml/drawingml/main",
		"http://schemas.openxmlformats.org/presentationml/2006/main", "http://purl.oclc.org/ooxml/presentationml/main",
		"http://schemas.openxmlformats.org/officeDocument/2006/relationships", "http://purl.oclc.org/ooxml/officeDocument/relationships",
	)
	return []byte(r.Replace(string(data)))
}

// WriteFile writes the package to path. It is how a maintainer generates a
// fixture to commit; tests use Write.
func (d *Deck) WriteFile(path string) error {
	return os.WriteFile(path, d.Bytes(), 0o644)
}

// Write writes the package to deck.pptx in t.TempDir() and returns its path.
func (d *Deck) Write(t testing.TB) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "deck.pptx")
	if err := d.WriteFile(path); err != nil {
		t.Fatal(err)
	}
	return path
}
