package convert_test

import (
	"testing"

	"github.com/solarisjon/tuipresent/internal/convert"
	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
)

// P2: a paragraph with no real bullet that starts with a bullet glyph and a space
// is a list item, in both paths (the placeholder one and the fallback one).

// noBullets makes the body placeholder of the "obj" layout give no bullet: the
// default layout inherits the master's, and the paragraphs of A6 have none.
func noBullets(d *pptxtest.Deck) {
	d.Layout("obj").Placeholders[1].LstStyle = `<a:lvl1pPr marL="0" indent="0"><a:buNone/></a:lvl1pPr>`
}

func TestTypedBulletsInAPlaceholderBecomeAListThatEndsAtThePlainParagraph(t *testing.T) {
	// A6: the layout gives these paragraphs no bullet.
	d := pptxtest.New()
	noBullets(d)
	d.AddSlide("obj").Title("Plan").Placeholder(pptxtest.PH{Idx: 1},
		pptxtest.P("•  one"), pptxtest.P("•  two"), pptxtest.P("three"))

	got := convertDeck(t, d, convert.Options{}).Markdown

	if want := "Plan\n===\n\n* one\n* two\n\nthree\n"; got != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
	}
}

func TestOnlyAGlyphFollowedByWhitespaceAndTextMakesATypedBullet(t *testing.T) {
	// A7: one body, each line its own paragraph, no real bullets. "•no space" and
	// "-5 degrees" are text (the escaper leaves both as they are); "- dash item"
	// and "* star item" are list items, and the list goes on past the lone "•",
	// which is blank.
	d := pptxtest.New()
	noBullets(d)
	d.AddSlide("obj").Title("Edges").Placeholder(pptxtest.PH{Idx: 1},
		pptxtest.P("•no space"), pptxtest.P("-5 degrees"), pptxtest.P("- dash item"), pptxtest.P("•"), pptxtest.P("* star item"))

	got := convertDeck(t, d, convert.Options{}).Markdown

	if want := "Edges\n===\n\n•no space\n\n-5 degrees\n\n* dash item\n* star item\n"; got != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
	}
}

// typedBody converts one "obj" slide whose body has these paragraphs and no
// bullets from the layout, and returns the markdown after the title.
func typedBody(t *testing.T, paras ...pptxtest.Paragraph) string {
	t.Helper()
	d := pptxtest.New()
	noBullets(d)
	d.AddSlide("obj").Title("T").Placeholder(pptxtest.PH{Idx: 1}, paras...)
	return convertDeck(t, d, convert.Options{}).Markdown
}

func TestEveryBulletGlyphMakesATypedBullet(t *testing.T) {
	for _, glyph := range []string{"•", "●", "▪", "■", "◦", "‣", "∙", "-", "*"} {
		t.Run(glyph, func(t *testing.T) {
			if got, want := typedBody(t, pptxtest.P(glyph+" item")), "T\n===\n\n* item\n"; got != want {
				t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestOtherCharactersFollowedBySpacesAreNotBullets(t *testing.T) {
	for _, lead := range []string{"+", "–", "—", "○", "1.", "o", "→"} {
		t.Run(lead, func(t *testing.T) {
			got := typedBody(t, pptxtest.P(lead+" item"))
			if want := "T\n===\n\n"; len(got) < len(want) || got[:len(want)] != want || got[len(want)] == '*' {
				t.Errorf("markdown:\n%s\nwant a paragraph, not a list item", got)
			}
		})
	}
}

func TestATypedBulletKeepsTheFormattingOfTheTextAfterIt(t *testing.T) {
	// The glyph and the spaces are in runs of their own, or in the first run.
	got := typedBody(t,
		pptxtest.Runs(pptxtest.Run{Text: "•", Bold: true}, pptxtest.Run{Text: "  "}, pptxtest.Run{Text: "strong", Bold: true}, pptxtest.Run{Text: " text"}),
		pptxtest.Runs(pptxtest.Run{Text: "• ", Italic: true}, pptxtest.Run{Text: "leaning", Italic: true}))

	if want := "T\n===\n\n* **strong** text\n* *leaning*\n"; got != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
	}
}

func TestATypedBulletAfterAnEmptyRunIsStillABullet(t *testing.T) {
	got := typedBody(t, pptxtest.Runs(pptxtest.Run{Text: ""}, pptxtest.Run{Text: "•  after an empty run"}))

	if want := "T\n===\n\n* after an empty run\n"; got != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
	}
}

func TestARealBulletIsLeftAlone(t *testing.T) {
	got := typedBody(t, pptxtest.Paragraph{PPr: pptxtest.BuChar("•"), Runs: []pptxtest.Run{{Text: "•  typed as well"}}})

	if want := "T\n===\n\n* •  typed as well\n"; got != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
	}
}

func TestATypedBulletIsAtLevelZero(t *testing.T) {
	// Level 1 under a real bullet would be nested.
	got := typedBody(t,
		pptxtest.Paragraph{PPr: pptxtest.BuChar("•"), Runs: []pptxtest.Run{{Text: "real"}}},
		pptxtest.Paragraph{Level: 1, PPr: pptxtest.BuNone, Runs: []pptxtest.Run{{Text: "•  typed"}}})

	if want := "T\n===\n\n* real\n* typed\n"; got != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
	}
}

func TestABulletGlyphInATextBoxOfItsOwnIsBlankAndDropped(t *testing.T) {
	res := slideOf(t,
		text(50, 20, 500, 60, 40, "Plan"),
		text(60, 150, 20, 30, 20, "•"),
		text(100, 150, 400, 30, 20, "first thing"))

	if want := "Plan\n===\n\nfirst thing\n"; res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}
