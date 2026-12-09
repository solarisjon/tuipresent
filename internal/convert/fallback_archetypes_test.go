package convert_test

import (
	"math"
	"slices"
	"testing"

	"github.com/solarisjon/tuipresent/internal/convert"

	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
)

// Slide archetypes of a script-generated deck (960 x 540 pt: pptxtest's default
// size; frames in points, run sizes in hundredths of a point), built from
// SYNTHETIC text. Each is a slide made only of free text boxes and filled
// rectangles, the shape of a real deck that the fallback layer refused.

func TestACoverWithATitleAndASubtitleInOneTextBoxIsATitleAndASubtitle(t *testing.T) {
	// A1: one text box holds the 34 pt title and the 20 pt subtitle.
	res := slideOf(t,
		card(0, 0, 960, 169),
		pptxtest.TextBox(frame(61, 45, 835, 108), sized("Quarterly Kickoff", 34), sized("Working session with the team", 20)),
		pptxtest.TextBox(frame(61, 216, 835, 144),
			sized("Alex Doe  ·  Sam Roe", 18), sized("A listening session.", 18), sized("The program ties the work to the principles.", 17)),
		text(61, 425, 835, 58, 15, "September 2026"))

	want := "Quarterly Kickoff\n===\n\n<!-- subtitle: Working session with the team -->\n\n" +
		"Alex Doe  ·  Sam Roe\n\nA listening session.\n\nThe program ties the work to the principles.\n\nSeptember 2026\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}

func TestTypedBulletsInOneTextBoxThenACalloutAreAListAndTwoParagraphs(t *testing.T) {
	// A2: a rule under the title, a box of two typed bullets, and a callout (a
	// panel with a heading and a sentence, 16 pt and 17 pt).
	res := slideOf(t,
		text(50, 30, 864, 50, 28, "Why we asked"),
		card(50, 85, 108, 4),
		pptxtest.TextBox(frame(50, 115, 864, 230),
			sized("•  First point of the program.", 17), sized("•  Second point, a little longer than the first.", 17)),
		card(50, 342, 864, 108),
		pptxtest.TextBox(frame(72, 359, 821, 79), sized("Success today", 16), sized("Hear how you see the culture.", 17)))

	want := "Why we asked\n===\n\n* First point of the program.\n* Second point, a little longer than the first.\n\n" +
		"Success today\n\nHear how you see the culture.\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}

// spec is a shape of an archetype in points, so a test can rescale it: a filled
// rectangle when it has no paragraphs, a text box otherwise.
type spec struct {
	x, y, w, h float64
	paras      []specPara
}

// specPara is a paragraph of a spec: its size in points, its text, and whether it
// has a real bullet.
type specPara struct {
	size   float64
	text   string
	bullet bool
}

func rectSpec(x, y, w, h float64) spec { return spec{x: x, y: y, w: w, h: h} }

func boxSpec(x, y, w, h float64, paras ...specPara) spec {
	return spec{x: x, y: y, w: w, h: h, paras: paras}
}

func para(size float64, s string) specPara { return specPara{size: size, text: s} }

func realBullet(size float64, s string) specPara { return specPara{size: size, text: s, bullet: true} }

// build is the shapes of specs on a slide rescaled by sc (x and widths by sc.x, y
// and heights by sc.y, font sizes by sc.size), back to front when reversed.
func build(specs []spec, sc scale, reversed bool) []pptxtest.Shape {
	var shapes []pptxtest.Shape
	for _, sp := range specs {
		f := pptxtest.Frame{X: sc.emu(sp.x, sc.x), Y: sc.emu(sp.y, sc.y), W: sc.emu(sp.w, sc.x), H: sc.emu(sp.h, sc.y)}
		if len(sp.paras) == 0 {
			shapes = append(shapes, pptxtest.Rect(f, true))
			continue
		}
		var paras []pptxtest.Paragraph
		for _, p := range sp.paras {
			run := pptxtest.Run{Text: p.text, Size: int(math.Round(p.size * sc.size * 100))}
			para := pptxtest.Paragraph{Runs: []pptxtest.Run{run}}
			if p.bullet {
				para.PPr = pptxtest.BuChar("•")
			}
			paras = append(paras, para)
		}
		shapes = append(shapes, pptxtest.TextBox(f, paras...))
	}
	if reversed {
		slices.Reverse(shapes)
	}
	return shapes
}

// archetypeDeck is a one-slide deck of 960 x 540 pt, rescaled by sc, holding specs.
func archetypeDeck(specs []spec, sc scale, reversed bool) *pptxtest.Deck {
	d := pptxtest.New(pptxtest.WithSlideSize(int64(math.Round(12192000*sc.x)), int64(math.Round(6858000*sc.y))))
	d.AddSlide("titleOnly").Add(build(specs, sc, reversed)...)
	return d
}

// a3 is two cards side by side, each a heading and two typed bullets in one text
// box, and a note under them.
func a3() []spec {
	return []spec{
		boxSpec(50, 30, 864, 50, para(28, "The role and its guardrails")),
		rectSpec(50, 85, 108, 4),
		rectSpec(50, 126, 410, 256),
		boxSpec(72, 142, 367, 223, para(19, "Ambassadors"), para(16, "•  Eyes and ears"), para(16, "•  Patterns, not people")),
		rectSpec(504, 126, 410, 256),
		boxSpec(526, 142, 367, 223, para(19, "You"), para(16, "•  Set direction"), para(16, "•  Remove barriers")),
		boxSpec(50, 407, 864, 79, para(16, "We are not the culture police.")),
	}
}

const a3Want = "The role and its guardrails\n===\n\n<!-- column_layout: [1, 1] -->\n\n<!-- column: 0 -->\n\nAmbassadors\n\n" +
	"* Eyes and ears\n* Patterns, not people\n\n<!-- column: 1 -->\n\nYou\n\n* Set direction\n* Remove barriers\n\n" +
	"<!-- reset_layout -->\n\nWe are not the culture police.\n"

func TestTwoCardsOfAHeadingAndBulletsThenANoteAreTwoColumnsThenAParagraph(t *testing.T) {
	// A3
	res := slideOf(t, build(a3(), asSampled, false)...)

	if res.Markdown != a3Want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, a3Want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}

// a5 is an irregular grid: two cards stacked in the left column, one tall card in
// the right column, each with a rule along its top edge.
func a5() []spec {
	return []spec{
		boxSpec(43, 26, 691, 68, para(31, "Clarify roles")),
		rectSpec(43, 100, 428, 117), rectSpec(43, 100, 428, 5),
		boxSpec(61, 114, 360, 25, para(14, "THE MISSION")),
		boxSpec(61, 144, 396, 72, para(13.5, "Ambassadors reinforce the principles.")),
		rectSpec(43, 230, 428, 184), rectSpec(43, 230, 428, 5),
		boxSpec(61, 244, 396, 25, para(13, "BEHAVIORS")),
		boxSpec(61, 277, 396, 133, realBullet(13, "Lead with curiosity"), realBullet(13, "Notice who is missing")),
		rectSpec(488, 100, 428, 313), rectSpec(488, 100, 428, 5),
		boxSpec(506, 114, 360, 25, para(14, "ROLE & RESPONSIBILITIES")),
		boxSpec(506, 147, 396, 259, realBullet(13.5, "Model the behaviors"), realBullet(13.5, "Surface patterns")),
	}
}

const a5Want = "Clarify roles\n===\n\n<!-- column_layout: [1, 1] -->\n\n<!-- column: 0 -->\n\nTHE MISSION\n\n" +
	"Ambassadors reinforce the principles.\n\nBEHAVIORS\n\n* Lead with curiosity\n* Notice who is missing\n\n" +
	"<!-- column: 1 -->\n\nROLE &amp; RESPONSIBILITIES\n\n* Model the behaviors\n* Surface patterns\n"

func TestAnIrregularGridOfCardsAlignedInTwoColumnsIsOneColumnLayout(t *testing.T) {
	// A5
	res := slideOf(t, build(a5(), asSampled, false)...)

	if res.Markdown != a5Want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, a5Want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}

// The same slides rescaled to half size or to 4:3, or with the shape tree
// reversed (the z-order is not the reading order), convert to the same deck.
func TestTheArchetypesConvertIdenticallyWhenRescaledOrReordered(t *testing.T) {
	archetypes := []struct {
		name  string
		specs []spec
		want  string
	}{
		{"A3 two cards and a note", a3(), a3Want},
		{"A4 numbered rows", a4(), a4Want},
		{"A5 irregular grid", a5(), a5Want},
	}
	perturbations := []struct {
		name     string
		sc       scale
		reversed bool
	}{
		{"half size", scale{0.5, 0.5, 0.5}, false},
		{"4:3: slide and x scaled to three quarters, sizes and y kept", scale{0.75, 1, 1}, false},
		{"shape tree reversed", asSampled, true},
	}
	for _, a := range archetypes {
		for _, p := range perturbations {
			t.Run(a.name+", "+p.name, func(t *testing.T) {
				res := convertDeck(t, archetypeDeck(a.specs, p.sc, p.reversed), convert.Options{})

				if res.Markdown != a.want {
					t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, a.want)
				}
				if len(res.Warnings) != 0 {
					t.Errorf("warnings = %q, want none", res.Warnings)
				}
			})
		}
	}
}

// a4 is numbered rows: a caption, then two full-width cards, each a number badge
// and a heading on the left, a rule, and two bullets on the right.
func a4() []spec {
	specs := []spec{
		boxSpec(43, 26, 691, 68, para(31, "Use your time well")),
		boxSpec(43, 105, 874, 30, para(15, "About four hours a month:")),
	}
	rows := []struct{ n, heading, a, b string }{
		{"1", "Connect with peers", "Join a huddle", "Compare notes"},
		{"2", "Surface wins", "Capture one win", "Flag friction"},
	}
	for r, row := range rows {
		y0 := 143 + 88*float64(r)
		specs = append(specs,
			rectSpec(43, y0, 874, 79),
			boxSpec(57, y0+16, 47, 47, para(18, row.n)),
			boxSpec(119, y0, 264, 79, para(16, row.heading)),
			rectSpec(395, y0+14, 1, 50),
			boxSpec(409, y0, 489, 79, realBullet(12, row.a), realBullet(12, row.b)))
	}
	return specs
}

const a4Want = "Use your time well\n===\n\nAbout four hours a month:\n\n1\n\nConnect with peers\n\n* Join a huddle\n* Compare notes\n\n" +
	"2\n\nSurface wins\n\n* Capture one win\n* Flag friction\n"

func TestAStackOfFullWidthCardsIsSequentialParagraphsInBandOrder(t *testing.T) {
	// A4: one card per row, all at one left edge: no columns and no spacer.
	res := slideOf(t, build(a4(), asSampled, false)...)

	if res.Markdown != a4Want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, a4Want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}
