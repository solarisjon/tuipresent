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
		{"exactly three letters", text(100, 40, 200, 20, 12, "NEW"), "Big Title\n===\n\n<!-- subtitle: NEW -->\n"},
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

func TestAQuoteIsAnOpeningQuotationMarkAtLeastTenPercentOfTheSlideHeight(t *testing.T) {
	// The slide is 540 pt high, so the mark must be at least 54 pt.
	quote := text(100, 160, 700, 60, 30, "To be or not to be.")
	byline := text(100, 230, 300, 30, 20, "Somebody")
	cases := []struct {
		name string
		mark pptxtest.Shape
		want string
	}{
		{"curly", text(100, 40, 100, 120, 80, "“"), "*“To be or not to be.”*\n\n**Somebody**\n"},
		{"straight", text(100, 40, 100, 120, 80, `"`), "*“To be or not to be.”*\n\n**Somebody**\n"},
		{"guillemet", text(100, 40, 100, 120, 80, "«"), "*“To be or not to be.”*\n\n**Somebody**\n"},
		{"just big enough", text(100, 40, 100, 120, 54, "“"), "*“To be or not to be.”*\n\n**Somebody**\n"},
		{"too small", text(100, 40, 100, 120, 53, "“"), "To be or not to be.\n===\n\n“\n\nSomebody\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := slideOf(t, c.mark, quote, byline).Markdown; got != c.want {
				t.Errorf("markdown:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestAQuoteMarkWithNothingAfterItIsJustText(t *testing.T) {
	res := slideOf(t, text(100, 40, 100, 120, 80, "“"))

	if want := "“\n"; res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}

func TestAQuoteWithNoAttributionIsStillAQuote(t *testing.T) {
	res := slideOf(t,
		text(100, 40, 100, 120, 80, "“"),
		text(100, 160, 700, 60, 30, "To be or not to be."))

	if want := "*“To be or not to be.”*\n"; res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}

func TestAQuoteOfSeveralParagraphsIsQuotedOnceAndItsMarkupSurvives(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Add(
		text(100, 40, 100, 120, 80, "“"),
		pptxtest.TextBox(frame(100, 160, 700, 100),
			sized("First thought.", 30),
			pptxtest.Runs(pptxtest.Run{Text: "Second ", Size: 3000}, pptxtest.Run{Text: "thought", Size: 3000, Bold: true}, pptxtest.Run{Text: " & more.", Size: 3000})),
		text(100, 280, 300, 30, 20, "Somebody"))

	got := convertDeck(t, d, convert.Options{}).Markdown

	want := "*“First thought.*\n\n*Second* ***thought*** *&amp; more.”*\n\n**Somebody**\n"
	if got != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
	}
}

func TestTextAboveAQuoteIsClassifiedAsUsual(t *testing.T) {
	res := slideOf(t,
		text(100, 20, 500, 50, 40, "Praise"),
		text(100, 80, 100, 120, 80, "“"),
		text(100, 200, 700, 60, 30, "Worth every minute."),
		text(100, 270, 300, 30, 20, "A customer"),
		text(100, 300, 300, 30, 20, "Somewhere"))

	want := "Praise\n===\n\n*“Worth every minute.”*\n\n**A customer**\n\nSomewhere\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}

func TestTheQuoteIsTheNextTextWithLettersAndAPictureIsNotItsAttribution(t *testing.T) {
	d := pptxtest.New()
	m := d.Media("face.png", pngBytes(1))
	d.AddSlide("titleOnly").Add(
		text(100, 20, 100, 120, 80, "“"),
		text(800, 90, 100, 30, 20, "1/3"), // no letters: not the quote
		text(100, 160, 700, 60, 30, "To be or not to be."),
		pptxtest.Picture(frame(100, 230, 96, 96), "A face", m), // not a text: the byline is still the first text after the quote
		text(100, 340, 300, 30, 20, "Somebody"))

	got := convertDeck(t, d, convert.Options{AssetsDir: "a_assets"}).Markdown

	want := "1/3\n\n*“To be or not to be.”*\n\n![image:width:10%](a_assets/image01.png)\n\n**Somebody**\n"
	if got != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
	}
}

func TestTheColumnToleranceIsAShareOfTheSlideWidth(t *testing.T) {
	// Two lines of one size under the title, their left edges and centres 8 pt
	// apart: one column (a stack, so no subtitle) when the slide is 960 pt wide
	// and the tolerance 9.6 pt, two columns when it is 480 pt wide (4.8 pt).
	cases := []struct {
		name  string
		width float64
		want  string
	}{
		{"960 pt wide", 960, "Big Title\n===\n\nJust a sentence\n\nAnother sentence\n"},
		{"480 pt wide", 480, "Big Title\n===\n\n<!-- subtitle: Just a sentence -->\n\nAnother sentence\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := pptxtest.New(pptxtest.WithSlideSize(emu(c.width), emu(540)))
			d.AddSlide("titleOnly").Add(
				text(100, 20, 300, 40, 40, "Big Title"),
				text(100, 70, 200, 25, 20, "Just a sentence"),
				text(108, 100, 200, 25, 20, "Another sentence"))

			if got := convertDeck(t, d, convert.Options{}).Markdown; got != c.want {
				t.Errorf("markdown:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestATextInTheTitlesRowIsNotUnderTheTitle(t *testing.T) {
	// 40 pt title: texts with a top within 10 pt of its top are in its row.
	cases := []struct {
		name string
		top  float64
		want string
	}{
		{"same top", 20, "Big Title\n===\n\nSide note\n"},
		{"just inside the row", 29, "Big Title\n===\n\nSide note\n"},
		{"just below the row", 31, "Big Title\n===\n\n<!-- subtitle: Side note -->\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := slideOf(t,
				text(50, 20, 300, 50, 40, "Big Title"),
				text(500, c.top, 200, 25, 20, "Side note"))

			if res.Markdown != c.want {
				t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, c.want)
			}
		})
	}
}

func TestATitleOfTwoLettersIsATitle(t *testing.T) {
	res := slideOf(t, text(50, 20, 300, 60, 50, "Go"), text(50, 150, 300, 30, 20, "Body"))

	if want := "Go\n===\n\nBody\n"; res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}
