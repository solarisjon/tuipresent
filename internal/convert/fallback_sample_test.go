package convert_test

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/solarisjon/tuipresent/internal/convert"
	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
)

// The real sample deck (a 1440 x 810 pt slide, no placeholders), slide by slide.
// The geometry, sizes and text are read off the sample (its numbers are in
// points; a text box's size is its font size, a rect is a filled rectangle with
// no text). The expected Markdown is testdata/keynote-sample.md, written by hand
// from spec 5.3 and never generated.

const sampleWidthEMU, sampleHeightEMU = 18288000, 10287000

// sampleShape is a text box (text != "") or a filled rectangle (text == "").
type sampleShape struct {
	x, y, w, h, size float64
	text             string
}

func box(x, y, w, h float64) sampleShape { return sampleShape{x: x, y: y, w: w, h: h} }

func line(size, x, y, w, h float64, s string) sampleShape {
	return sampleShape{x: x, y: y, w: w, h: h, size: size, text: s}
}

type sampleSlide struct {
	shapes []sampleShape // in z-order
	notes  string
}

// sampleSlides are the slides of the sample by number (1-based). A slide is
// added here when a test needs it.
var sampleSlides = map[int]sampleSlide{
	1: {notes: "Open warm. This is who I am and why I'm here: I don't write code, and that's the point.", shapes: []sampleShape{
		box(1125, -165, 510, 510),
		box(960, 675, 315, 315),
		box(90, 223, 164, 45),
		box(111, 233, 24, 24),
		line(18, 147, 235, 92, 24, "KEYNOTE"),
		line(78, 90, 304, 1237, 85, "AI isn’t just for coders anymore"),
		line(27, 90, 416, 990, 35, "A field guide for everyone who thought this train already left without them."),
		box(90, 514, 72, 72),
		box(109, 534, 33, 33),
		line(25.5, 180, 524, 368, 33, "Jon Bowman"),
		line(19.5, 180, 554, 368, 25, "IT Leader · AI Evangelist for Non-Coders"),
	}},
	3: {notes: "Land the emotional truth: fear of code, not lack of ability, is the barrier.", shapes: []sampleShape{
		box(-120, -150, 390, 390),
		line(19.5, 120, 297, 1320, 25, "SECTION 01"),
		line(69, 120, 343, 1155, 78, "The fear holding teams back"),
		line(25.5, 120, 452, 927, 63, "Most people stop before they start — not because AI is hard, but because they’ve decided it’s not for them."),
	}},
	4: {notes: "Pause here. Let the line breathe before moving on.", shapes: []sampleShape{
		line(135, 135, 252, 1287, 138, "“"),
		line(43.5, 135, 357, 1158, 114, "You don’t need to write a single line of code to change how your team works. You just need to ask a better question."),
		box(135, 513, 4, 42),
		line(22.5, 157, 510, 348, 29, "Jon Bowman"),
		line(18, 157, 536, 348, 24, "IT Leader & AI Evangelist for Non-Coders"),
	}},
	8: {notes: "End on the invitation, not a summary. Leave contact info up as people file out.", shapes: []sampleShape{
		box(-165, 525, 465, 465),
		box(1215, -150, 360, 360),
		line(69, 331, 280, 777, 84, "Let’s build this together"),
		line(24, 295, 391, 849, 60, "You don’t need permission to start — you need one small question and the nerve to ask it."),
		line(22.5, 512, 502, 144, 29, "Jon Bowman"),
		box(665, 513, 4, 4),
		line(19.5, 673, 504, 260, 25, "jon.bowman@company.com"),
	}},
}

// scale rescales a sample deck: x and widths by x, y and heights by y, font
// sizes by size, and the slide itself by x and y.
type scale struct{ x, y, size float64 }

var asSampled = scale{1, 1, 1}

func (sc scale) emu(points, by float64) int64 { return int64(math.Round(points * by * 12700)) }

// addSample adds slide number n of the sample, rescaled, to d.
func addSample(d *pptxtest.Deck, n int, sc scale) {
	s := sampleSlides[n]
	slide := d.AddSlide("titleOnly")
	for _, sh := range s.shapes {
		f := pptxtest.Frame{X: sc.emu(sh.x, sc.x), Y: sc.emu(sh.y, sc.y), W: sc.emu(sh.w, sc.x), H: sc.emu(sh.h, sc.y)}
		if sh.text == "" {
			slide.Add(pptxtest.Rect(f, true))
			continue
		}
		slide.Add(pptxtest.TextBox(f, sized(sh.text, sh.size*sc.size)))
	}
	if s.notes != "" {
		slide.Notes(pptxtest.P(s.notes))
	}
}

// sampleDeck is an empty deck of the sample's slide size, rescaled.
func sampleDeck(sc scale) *pptxtest.Deck {
	return pptxtest.New(pptxtest.WithSlideSize(
		int64(math.Round(sampleWidthEMU*sc.x)), int64(math.Round(sampleHeightEMU*sc.y))))
}

// goldenSlide is the Markdown of slide n of the sample: the n-th chunk of the
// golden between its end_slide lines, with the blank lines around it trimmed.
func goldenSlide(t *testing.T, n int) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "keynote-sample.md"))
	if err != nil {
		t.Fatal(err)
	}
	var chunks []string
	var cur []string
	for _, l := range strings.Split(string(data), "\n") {
		if l == "<!-- end_slide -->" {
			chunks = append(chunks, strings.Join(cur, "\n"))
			cur = nil
			continue
		}
		cur = append(cur, l)
	}
	chunks = append(chunks, strings.Join(cur, "\n"))
	if n < 1 || n > len(chunks) {
		t.Fatalf("the golden has %d slides, not %d", len(chunks), n)
	}
	return strings.Trim(chunks[n-1], "\n") + "\n"
}

// checkSampleSlide converts slide n of the sample on its own and compares it
// with its chunk of the golden. It returns the warnings.
func checkSampleSlide(t *testing.T, n int) []string {
	t.Helper()
	d := sampleDeck(asSampled)
	addSample(d, n, asSampled)
	res := convertDeck(t, d, convert.Options{})
	if want := goldenSlide(t, n); res.Markdown != want {
		t.Errorf("sample slide %d:\n%s\nwant (testdata/keynote-sample.md):\n%s", n, res.Markdown, want)
	}
	return res.Warnings
}

func TestSampleSlide1CoverWithEyebrowTitleAndByline(t *testing.T) {
	if warns := checkSampleSlide(t, 1); len(warns) != 0 {
		t.Errorf("warnings = %q, want none", warns)
	}
}

func TestSampleSlide3SectionWithTheSentenceAsAParagraph(t *testing.T) {
	if warns := checkSampleSlide(t, 3); len(warns) != 0 {
		t.Errorf("warnings = %q, want none", warns)
	}
}

func TestSampleSlide8ClosingWithoutAnEyebrow(t *testing.T) {
	if warns := checkSampleSlide(t, 8); len(warns) != 0 {
		t.Errorf("warnings = %q, want none", warns)
	}
}

func TestSampleSlide4QuoteWithItsAttribution(t *testing.T) {
	if warns := checkSampleSlide(t, 4); len(warns) != 0 {
		t.Errorf("warnings = %q, want none", warns)
	}
}
