package convert_test

import (
	"testing"

	"github.com/solarisjon/tuipresent/internal/convert"
	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
)

// Small slides of 960 x 540 pt (pptxtest's default size) that pin one rule of
// spec 5.3 at a time. Their text sits in the top fifth of the slide unless a
// test says otherwise, so none is centred and the expected Markdown stays short.

// slideOf converts a deck of one slide holding the shapes.
func slideOf(t *testing.T, shapes ...pptxtest.Shape) convert.Result {
	t.Helper()
	d := pptxtest.New()
	d.AddSlide("titleOnly").Add(shapes...)
	return convertDeck(t, d, convert.Options{})
}

func TestNumericTextIsNeverTheTitle(t *testing.T) {
	cases := []struct{ name, number string }{
		{"count", "01"},
		{"percent", "72%"},
		{"unit", "6.5 hrs"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := slideOf(t,
				text(100, 20, 300, 80, 60, c.number),
				text(100, 90, 500, 50, 40, "Heading"))

			want := "Heading\n===\n\n" + c.number + "\n"
			if res.Markdown != want {
				t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
			}
		})
	}
}

func TestEyebrowIsSmallAllCapsTextJustAboveTheTitle(t *testing.T) {
	// The title is 40 pt, so an eyebrow is at most 20 pt, with its top less than
	// 60 pt above the title's top, and starts within 96 pt (0.10 W) of its left edge.
	title := text(100, 90, 500, 50, 40, "Big Title")
	asEyebrow := "Big Title\n===\n\n<!-- subtitle: SMALL CAPS -->\n"
	asParagraph := func(s string) string { return "Big Title\n===\n\n" + s + "\n" }
	cases := []struct {
		name  string
		above pptxtest.Shape
		want  string
	}{
		{"all caps, small and close", text(100, 40, 200, 20, 12, "SMALL CAPS"), asEyebrow},
		{"mixed case", text(100, 40, 200, 20, 12, "Small Caps"), asParagraph("Small Caps")},
		{"too big", text(100, 40, 200, 30, 21, "SMALL CAPS"), asParagraph("SMALL CAPS")},
		{"fewer than three letters", text(100, 40, 200, 20, 12, "AI"), asParagraph("AI")},
		{"below the title", text(100, 200, 200, 20, 12, "SMALL CAPS"), asParagraph("SMALL CAPS")},
		{"just inside 1.5 T above", text(100, 30.5, 200, 20, 12, "SMALL CAPS"), asEyebrow},
		{"just outside 1.5 T above", text(100, 29.5, 200, 20, 12, "SMALL CAPS"), asParagraph("SMALL CAPS")},
		{"just inside 0.10 W to the right", text(195, 40, 200, 20, 12, "SMALL CAPS"), asEyebrow},
		{"just outside 0.10 W to the right", text(197, 40, 200, 20, 12, "SMALL CAPS"), asParagraph("SMALL CAPS")},
		{"just outside 0.10 W to the left", text(3, 40, 200, 20, 12, "SMALL CAPS"), asParagraph("SMALL CAPS")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := slideOf(t, c.above, title).Markdown; got != c.want {
				t.Errorf("markdown:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestOnlyTheNearestEligibleTextIsTheEyebrow(t *testing.T) {
	res := slideOf(t,
		text(100, 35, 200, 20, 12, "FAR LINE"),
		text(100, 60, 200, 20, 12, "NEAR LINE"),
		text(100, 90, 500, 50, 40, "Big Title"))

	want := "Big Title\n===\n\n<!-- subtitle: NEAR LINE -->\n\nFAR LINE\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}

func TestATitleNeedsAtLeastTwoLetters(t *testing.T) {
	res := slideOf(t,
		text(100, 20, 100, 120, 100, "A"),
		text(100, 100, 500, 50, 40, "Plain heading"))

	want := "Plain heading\n===\n\nA\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}

func TestSubtitleIsTheSmallTextUnderTheTitleThatIsNotPartOfAStack(t *testing.T) {
	// The title is 40 pt, so a subtitle is at most 30 pt, with its top less than
	// 72 pt (1.8 T: the title's line and 0.6 T) below the title's top.
	title := text(100, 40, 500, 50, 40, "Big Title")
	asSubtitle := "Big Title\n===\n\n<!-- subtitle: Just a sentence -->\n"
	asParagraph := "Big Title\n===\n\nJust a sentence\n"
	cases := []struct {
		name   string
		others []pptxtest.Shape
		want   string
	}{
		{"a sentence under the title", []pptxtest.Shape{text(100, 96, 500, 30, 20, "Just a sentence")}, asSubtitle},
		{"just inside 1.8 T", []pptxtest.Shape{text(100, 111, 500, 30, 20, "Just a sentence")}, asSubtitle},
		{"just outside 1.8 T", []pptxtest.Shape{text(100, 113, 500, 30, 20, "Just a sentence")}, asParagraph},
		{"just inside 0.75 T", []pptxtest.Shape{text(100, 96, 500, 40, 29.5, "Just a sentence")}, "Big Title\n===\n\n<!-- subtitle: Just a sentence -->\n"},
		{"just outside 0.75 T", []pptxtest.Shape{text(100, 96, 500, 40, 30.5, "Just a sentence")}, asParagraph},
		{"first of a stack of same-size lines", []pptxtest.Shape{
			text(100, 96, 500, 30, 20, "Just a sentence"),
			text(100, 130, 500, 30, 20.5, "Another sentence")},
			"Big Title\n===\n\nJust a sentence\n\nAnother sentence\n"},
		{"stack in one column by left edge", []pptxtest.Shape{
			text(100, 96, 500, 30, 20, "Just a sentence"),
			text(100, 130, 300, 30, 20, "Another sentence")},
			"Big Title\n===\n\nJust a sentence\n\nAnother sentence\n"},
		{"stack in one column by centre", []pptxtest.Shape{
			text(100, 96, 500, 30, 20, "Just a sentence"),
			text(200, 130, 300, 30, 20, "Another sentence")},
			"Big Title\n===\n\nJust a sentence\n\nAnother sentence\n"},
		{"same size but another column", []pptxtest.Shape{
			text(100, 96, 300, 30, 20, "Just a sentence"),
			text(600, 130, 300, 30, 20, "Another sentence")},
			"Big Title\n===\n\n<!-- subtitle: Just a sentence -->\n\nAnother sentence\n"},
		{"same column but another size", []pptxtest.Shape{
			text(100, 96, 300, 30, 20, "Just a sentence"),
			text(100, 130, 300, 30, 22, "Another sentence")},
			"Big Title\n===\n\n<!-- subtitle: Just a sentence -->\n\nAnother sentence\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := slideOf(t, append(c.others, title)...).Markdown; got != c.want {
				t.Errorf("markdown:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestAnEyebrowKeepsTheSubtitleSlotSoAShortSentenceIsAParagraph(t *testing.T) {
	res := slideOf(t,
		text(100, 40, 200, 20, 12, "SMALL CAPS"),
		text(100, 90, 500, 50, 40, "Big Title"),
		text(100, 146, 500, 30, 20, "Just a sentence"))

	want := "Big Title\n===\n\n<!-- subtitle: SMALL CAPS -->\n\nJust a sentence\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}
