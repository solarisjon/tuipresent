package convert_test

import (
	"strings"
	"testing"

	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
)

// P3: inside a card or column group the text boxes are read in row bands, not by
// raw top: a box joins the band of the boxes above it when its top is above the
// bottom of the band, and a band is read left to right.

// badgeCards is two cards side by side, each a number badge, a heading and a line
// of detail. The badge sits lower than the heading, but left of it.
func badgeCards(badge func(x float64, n string) pptxtest.Shape) []pptxtest.Shape {
	return []pptxtest.Shape{
		text(50, 20, 500, 60, 40, "Cards"),
		card(50, 150, 400, 200), badge(60, "01"),
		text(120, 160, 300, 30, 24, "Heading A"), text(120, 200, 300, 30, 16, "detail A"),
		card(500, 150, 400, 200), badge(510, "02"),
		text(570, 160, 300, 30, 24, "Heading B"), text(570, 200, 300, 30, 16, "detail B"),
	}
}

func TestInACardTheBadgeLeftOfAHigherHeadingIsReadFirst(t *testing.T) {
	// The heading is at 160..190 and the badge at 175, so they share a band.
	res := slideOf(t, badgeCards(func(x float64, n string) pptxtest.Shape { return text(x, 175, 40, 40, 20, n) })...)

	want := "Cards\n===\n\n<!-- column_layout: [1, 1] -->\n\n<!-- column: 0 -->\n\n01\n\nHeading A\n\ndetail A\n\n" +
		"<!-- column: 1 -->\n\n02\n\nHeading B\n\ndetail B\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}

func TestABoxJoinsTheBandOfTheBoxesAboveItUntilItsTopIsAtTheirBottom(t *testing.T) {
	// The heading ends at 190. A badge starting a little above that is in its
	// band, and read first as it is the leftmost; one starting a little below is
	// in the next band.
	cases := []struct {
		name string
		top  float64
		want string
	}{
		{"just inside the band", 189.5, "01\n\nHeading A\n\ndetail A"},
		{"just under the band", 190.5, "Heading A\n\n01\n\ndetail A"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := slideOf(t, badgeCards(func(x float64, n string) pptxtest.Shape { return text(x, c.top, 40, 9, 8, n) })...)

			if want := "<!-- column: 0 -->\n\n" + c.want + "\n\n<!-- column: 1 -->"; !strings.Contains(res.Markdown, want) {
				t.Errorf("markdown:\n%s\nwant it to hold:\n%s", res.Markdown, want)
			}
		})
	}
}

func TestABandEndsAtTheLargestBottomSoFarNotTheLastBoxs(t *testing.T) {
	// Alpha is tall and at the left, Bravo is short and at the right, Charlie is
	// between them and starts below Bravo's bottom but inside Alpha's. All three
	// are in Alpha's band, so Charlie is read before Bravo.
	res := slideOf(t,
		text(50, 20, 500, 60, 40, "Cards"),
		card(50, 150, 400, 200),
		text(60, 160, 80, 100, 16, "Alpha"), text(300, 170, 100, 20, 16, "Bravo"), text(150, 200, 100, 20, 16, "Charlie"),
		card(500, 150, 400, 200), text(570, 160, 300, 30, 16, "Delta"), text(570, 200, 300, 30, 16, "Echo"), text(570, 250, 300, 30, 16, "Foxtrot"))

	if want := "<!-- column: 0 -->\n\nAlpha\n\nCharlie\n\nBravo\n\n<!-- column: 1 -->"; !strings.Contains(res.Markdown, want) {
		t.Errorf("markdown:\n%s\nwant it to hold:\n%s", res.Markdown, want)
	}
}

func TestTheParagraphsOfOneBoxStayTogetherInABand(t *testing.T) {
	// The tall box on the left has three paragraphs, and the box beside it starts
	// a little lower than the first of them: both are in one band, so the left box
	// is read whole before it.
	res := slideOf(t,
		text(50, 20, 500, 60, 40, "Cards"),
		card(50, 150, 400, 200),
		pptxtest.TextBox(frame(60, 160, 100, 100), sized("one", 16), sized("two", 16), sized("three", 16)),
		text(200, 170, 100, 20, 16, "beside"),
		card(500, 150, 400, 200), text(570, 160, 300, 30, 16, "Delta"), text(570, 200, 300, 30, 16, "Echo"),
		text(570, 250, 300, 30, 16, "Foxtrot"), text(570, 290, 300, 30, 16, "Golf"))

	if want := "<!-- column: 0 -->\n\none\n\ntwo\n\nthree\n\nbeside\n\n<!-- column: 1 -->"; !strings.Contains(res.Markdown, want) {
		t.Errorf("markdown:\n%s\nwant it to hold:\n%s", res.Markdown, want)
	}
}

func TestABandGrowsWhenALaterBoxIsTallerThanTheFirst(t *testing.T) {
	// Bravo (right) starts the band and is short; Alpha (left), starting a little
	// lower, is tall; Charlie starts below Bravo's bottom but inside Alpha's. The
	// band reaches Alpha's bottom, so Charlie is in it and read before Bravo.
	res := slideOf(t,
		text(50, 20, 500, 60, 40, "Cards"),
		card(50, 150, 400, 200),
		text(300, 160, 100, 20, 16, "Bravo"), text(60, 170, 80, 100, 16, "Alpha"), text(150, 200, 100, 20, 16, "Charlie"),
		card(500, 150, 400, 200), text(570, 160, 300, 30, 16, "Delta"), text(570, 200, 300, 30, 16, "Echo"), text(570, 250, 300, 30, 16, "Foxtrot"))

	if want := "<!-- column: 0 -->\n\nAlpha\n\nCharlie\n\nBravo\n\n<!-- column: 1 -->"; !strings.Contains(res.Markdown, want) {
		t.Errorf("markdown:\n%s\nwant it to hold:\n%s", res.Markdown, want)
	}
}
