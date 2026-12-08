package convert_test

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/solarisjon/tuipresent/internal/convert"
	"github.com/solarisjon/tuipresent/internal/deck"
	"github.com/solarisjon/tuipresent/internal/pptx"
	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
	"github.com/solarisjon/tuipresent/internal/render"
	"github.com/solarisjon/tuipresent/internal/report"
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
	2: {notes: "Walk through the shape of the talk before diving in.", shapes: []sampleShape{
		line(19.5, 90, 75, 1386, 25, "AGENDA"),
		line(54, 90, 112, 1386, 66, "What we’ll cover today"),
		box(90, 230, 615, 244),
		line(48, 123, 263, 59, 51, "01"),
		line(25.5, 200, 263, 482, 33, "Why the coding wall never had to exist"),
		line(19.5, 200, 302, 482, 25, "The fear that stops good people before they try."),
		box(735, 230, 615, 244),
		line(48, 768, 263, 64, 51, "02"),
		line(25.5, 850, 263, 485, 33, "What’s already changed on the ground"),
		line(19.5, 850, 302, 485, 25, "Real teams, real tickets, real time back."),
		box(90, 505, 615, 244),
		line(48, 123, 538, 66, 51, "03"),
		line(25.5, 207, 538, 473, 33, "Where the numbers say we’re headed"),
		line(19.5, 207, 577, 473, 25, "The shift is bigger than any one team."),
		box(735, 505, 615, 244),
		line(48, 768, 538, 67, 51, "04"),
		line(25.5, 853, 538, 339, 33, "What you can try this week"),
		line(19.5, 853, 577, 339, 25, "Small, low-risk starting points."),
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
	5: {notes: "Ground the talk in concrete, boring, believable examples.", shapes: []sampleShape{
		line(19.5, 90, 208, 514, 25, "ON THE GROUND"),
		line(51, 90, 245, 482, 115, "Small wins, every day"),
		box(90, 393, 27, 27),
		line(22.5, 132, 390, 438, 55, "A help desk lead triages tickets by asking, not scripting."),
		box(90, 467, 27, 27),
		line(22.5, 132, 464, 438, 55, "An onboarding coordinator drafts every welcome doc in minutes."),
		box(90, 540, 27, 27),
		line(22.5, 132, 537, 438, 81, "A project manager turns meeting notes into status updates on the walk back to their desk."),
	}},
	6: {notes: "Swap these figures for your own team's data before presenting.", shapes: []sampleShape{
		line(19.5, 90, 75, 1386, 25, "BY THE NUMBERS"),
		line(51, 90, 112, 1386, 63, "The shift behind the stories"),
		box(90, 292, 297, 360),
		line(34.5, 184, 670, 119, 43, "6.5 hrs"),
		line(18, 122, 729, 232, 24, "saved per person, per week"),
		box(411, 220, 297, 432),
		line(34.5, 524, 670, 76, 43, "72%"),
		line(18, 421, 729, 276, 24, "of tickets triaged without a script"),
		box(732, 377, 297, 275),
		line(34.5, 850, 670, 66, 43, "140"),
		line(18, 744, 729, 272, 24, "non-coders onboarded this year"),
		box(1053, 440, 297, 211),
		line(34.5, 1182, 670, 43, 43, "31"),
		line(18, 1044, 729, 314, 24, "teams running their own automations"),
	}},
	7: {notes: "Set expectations for what's coming, keep it concrete and dated.", shapes: []sampleShape{
		line(19.5, 90, 75, 1386, 25, "LOOKING AHEAD"),
		line(51, 90, 112, 1386, 63, "Where we’re headed from here"),
		box(90, 409, 1260, 3),
		box(90, 409, 579, 3),
		box(90, 454, 30, 30),
		line(19.5, 90, 505, 326, 25, "NOW"),
		line(19.5, 90, 534, 305, 48, "A no-code AI toolkit for every new hire"),
		box(411, 454, 30, 30),
		line(19.5, 411, 505, 326, 25, "NEXT QUARTER"),
		line(19.5, 411, 534, 305, 48, "Office hours for teams trying their first automation"),
		box(732, 454, 30, 30),
		line(19.5, 732, 505, 326, 25, "THIS YEAR"),
		line(19.5, 732, 534, 305, 48, "An internal library of prompts, by department"),
		box(1053, 454, 30, 30),
		line(19.5, 1053, 505, 326, 25, "BEYOND"),
		line(19.5, 1053, 534, 305, 48, "Every team fluent, no coding degree required"),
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

// addSample adds slide number n of the sample, rescaled, to d. With reversed the
// shapes are added back to front: the z-order is not the reading order.
func addSample(d *pptxtest.Deck, n int, sc scale, reversed bool) {
	s := sampleSlides[n]
	slide := d.AddSlide("titleOnly")
	shapes := slices.Clone(s.shapes)
	if reversed {
		slices.Reverse(shapes)
	}
	for _, sh := range shapes {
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
	addSample(d, n, asSampled, false)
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

func TestSampleSlide6FourStatsInOneRowAndTheBarsAreNotAChart(t *testing.T) {
	if warns := checkSampleSlide(t, 6); len(warns) != 0 {
		t.Errorf("warnings = %q, want none", warns)
	}
}

func TestSampleSlide2TwoByTwoCardsAreTwoRowsOfColumns(t *testing.T) {
	if warns := checkSampleSlide(t, 2); len(warns) != 0 {
		t.Errorf("warnings = %q, want none", warns)
	}
}

func TestSampleSlide7FourLabelsWithTheirTextAreColumnsNotATimeline(t *testing.T) {
	if warns := checkSampleSlide(t, 7); len(warns) != 0 {
		t.Errorf("warnings = %q, want none", warns)
	}
}

func TestSampleSlide5MarkersBesideSameSizeLinesMakeAList(t *testing.T) {
	if warns := checkSampleSlide(t, 5); len(warns) != 0 {
		t.Errorf("warnings = %q, want none", warns)
	}
}

// wholeGolden is the golden deck as it is on disk.
func wholeGolden(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "keynote-sample.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// convertSample converts the eight slides of the sample as one deck.
func convertSample(t *testing.T, sc scale, reversed bool) convert.Result {
	t.Helper()
	d := sampleDeck(sc)
	for n := 1; n <= 8; n++ {
		addSample(d, n, sc, reversed)
	}
	return convertDeck(t, d, convert.Options{})
}

func TestTheWholeSampleDeckConvertsToTheWholeGolden(t *testing.T) {
	res := convertSample(t, asSampled, false)

	if golden := wholeGolden(t); res.Markdown != golden {
		t.Errorf("markdown differs from testdata/keynote-sample.md:\n%s\nwant:\n%s", res.Markdown, golden)
	}
	if res.Slides != 8 || res.Notes != 8 || len(res.Warnings) != 0 {
		t.Errorf("Slides = %d, Notes = %d, Warnings = %q, want 8, 8 and none", res.Slides, res.Notes, res.Warnings)
	}
}

// The round trip of spec section 8: the converted sample is a deck that loads
// with the same slides and notes and fits a terminal.
func TestTheConvertedSampleDeckLoadsAndFits(t *testing.T) {
	res := convertSample(t, asSampled, false)

	if err := convert.Verify(res.Markdown, res.Slides, res.Notes); err != nil {
		t.Errorf("Verify: %v", err)
	}
	d, err := deck.Parse(res.Markdown)
	if err != nil {
		t.Fatal(err)
	}
	for _, width := range []int{80, 100} {
		if warns := report.LayoutWarnings(render.New(d), width); len(warns) > 0 {
			t.Errorf("layout warnings at %d columns: %q", width, warns)
		}
	}
}

func TestTheSampleDeckConvertsIdenticallyWhenItsShapesAreRescaledOrReordered(t *testing.T) {
	cases := []struct {
		name     string
		sc       scale
		reversed bool
	}{
		{"half size", scale{0.5, 0.5, 0.5}, false},
		{"4:3: slide and x scaled to three quarters, sizes and y kept", scale{0.75, 1, 1}, false},
		{"shape tree of every slide reversed", asSampled, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := convertSample(t, c.sc, c.reversed)

			if golden := wholeGolden(t); res.Markdown != golden {
				t.Errorf("markdown differs from testdata/keynote-sample.md:\n%s", res.Markdown)
			}
			if len(res.Warnings) != 0 {
				t.Errorf("warnings = %q, want none", res.Warnings)
			}
		})
	}
}

// The real file is not committed. Point TUIPRESENT_PPTX_SAMPLE at it to check
// that it, and not only the deck rebuilt from its numbers, converts to the golden.
func TestTheRealSampleFileConvertsToTheWholeGolden(t *testing.T) {
	path := os.Getenv("TUIPRESENT_PPTX_SAMPLE")
	if path == "" {
		t.Skip("set TUIPRESENT_PPTX_SAMPLE to the real sample .pptx to run this")
	}
	p, err := pptx.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	res, err := convert.Deck(p, convert.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if golden := wholeGolden(t); res.Markdown != golden {
		t.Errorf("markdown differs from testdata/keynote-sample.md:\n%s\nwant:\n%s", res.Markdown, golden)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}

// With no font size anywhere (no sz, no default text style) nothing can be
// guessed: every slide is refused with its own warning and keeps its text.
func TestTheSampleDeckWithoutFontSizesIsRefusedSlideBySlide(t *testing.T) {
	sc := scale{1, 1, 0} // a size of 0 writes no sz
	d := sampleDeck(sc)
	d.NoDefaultTextStyle = true
	for n := 1; n <= 8; n++ {
		addSample(d, n, sc, false)
	}

	res := convertDeck(t, d, convert.Options{})

	if len(res.Warnings) != 8 {
		t.Fatalf("warnings = %q, want one per slide", res.Warnings)
	}
	for i, w := range res.Warnings {
		if want := fmt.Sprintf("slide %d: ", i+1); !strings.HasPrefix(w, want) || !strings.Contains(w, "font size") {
			t.Errorf("warning %d = %q, want 'slide %d: ... font size ...'", i, w, i+1)
		}
	}
	for _, guessed := range []string{"===", "<!-- subtitle", "<!-- column_layout", "<!-- jump_to_middle", "*“", "\n* "} {
		if strings.Contains(res.Markdown, guessed) {
			t.Errorf("markdown holds %q, a structure that was guessed:\n%s", guessed, res.Markdown)
		}
	}
	for _, kept := range []string{"AGENDA", "What we’ll cover today", "“", "6.5 hrs", "jon.bowman&#64;company.com"} {
		if !strings.Contains(res.Markdown, kept) {
			t.Errorf("markdown lost %q", kept)
		}
	}
}
