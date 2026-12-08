package convert_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
)

// shape is a text-less shape with a preset geometry and, if filled, a solid fill.
func shape(geometry string, f pptxtest.Frame, filled bool) pptxtest.Shape {
	fill := "<a:noFill/>"
	if filled {
		fill = `<a:solidFill><a:srgbClr val="1F2937"/></a:solidFill>`
	}
	return pptxtest.Raw(fmt.Sprintf(`<p:sp><p:nvSpPr><p:cNvPr id="900" name="Shape"/><p:cNvSpPr/><p:nvPr/></p:nvSpPr>`+
		`<p:spPr><a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="%s"><a:avLst/></a:prstGeom>%s</p:spPr></p:sp>`,
		f.X, f.Y, f.W, f.H, geometry, fill))
}

// card is a filled rectangle.
func card(x, y, w, h float64) pptxtest.Shape { return pptxtest.Rect(frame(x, y, w, h), true) }

func TestAFilledRectangleAroundTwoTextBoxesIsACard(t *testing.T) {
	// Each card holds a big and a small text box that are not in one column, so
	// only the rectangle says they belong together. 960 x 540 pt, so a card is
	// at most 181440 pt2.
	title := text(50, 30, 600, 60, 50, "Cards")
	a1, a2 := text(60, 160, 100, 40, 30, "A1"), text(180, 200, 230, 30, 20, "A2 more")
	b1, b2 := text(510, 160, 100, 40, 30, "B1"), text(630, 200, 230, 30, 20, "B2 more")
	asColumns := "Cards\n===\n\n<!-- column_layout: [1, 1] -->\n\n<!-- column: 0 -->\n\nA1\n\nA2 more\n\n<!-- column: 1 -->\n\nB1\n\nB2 more\n"
	asParagraphs := "Cards\n===\n\nA1\n\nB1\n\nA2 more\n\nB2 more\n"
	cases := []struct {
		name   string
		shapes []pptxtest.Shape
		want   string
	}{
		{"two cards", []pptxtest.Shape{card(50, 150, 400, 200), card(500, 150, 400, 200), a1, a2, b1, b2}, asColumns},
		{"rounded rectangles", []pptxtest.Shape{
			shape("roundRect", frame(50, 150, 400, 200), true), shape("roundRect", frame(500, 150, 400, 200), true), a1, a2, b1, b2}, asColumns},
		{"cards nested in a panel", []pptxtest.Shape{
			card(45, 145, 860, 210), card(50, 150, 400, 200), card(500, 150, 400, 200), a1, a2, b1, b2}, asColumns},
		{"rectangles without a fill", []pptxtest.Shape{
			pptxtest.Rect(frame(50, 150, 400, 200), false), pptxtest.Rect(frame(500, 150, 400, 200), false), a1, a2, b1, b2}, asParagraphs},
		{"ellipses", []pptxtest.Shape{
			shape("ellipse", frame(50, 150, 400, 200), true), shape("ellipse", frame(500, 150, 400, 200), true), a1, a2, b1, b2}, asParagraphs},
		{"panels over 35 percent of the slide", []pptxtest.Shape{card(30, 140, 460, 400), card(500, 140, 460, 400), a1, a2, b1, b2}, asParagraphs},
		{"a card with one text box", []pptxtest.Shape{
			card(50, 150, 400, 200), card(500, 150, 400, 200), a1, a2, b1, text(630, 420, 230, 30, 20, "B2 more")}, asParagraphs},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := slideOf(t, append(c.shapes, title)...)
			if res.Markdown != c.want {
				t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, c.want)
			}
			if len(res.Warnings) != 0 {
				t.Errorf("warnings = %q, want none", res.Warnings)
			}
		})
	}
}

// stat is a big number over a caption, as one stack of text boxes.
func stat(x float64, number string, captionSize float64, caption string) []pptxtest.Shape {
	return []pptxtest.Shape{
		text(x, 200, 170, 40, 34, number),
		text(x, 260, 170, 30, captionSize, caption),
	}
}

func TestColumnGroupsWithDifferentFontSizesAreRefused(t *testing.T) {
	shapes := []pptxtest.Shape{text(20, 40, 600, 60, 50, "Stats")}
	shapes = append(shapes, stat(100, "10", 18, "per week")...)
	shapes = append(shapes, stat(500, "20", 24, "per day")...)

	res := slideOf(t, shapes...)

	want := "Stats\n\n10\n\n20\n\nper week\n\nper day\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 1 || !strings.HasPrefix(res.Warnings[0], "slide 1: ") || !strings.Contains(res.Warnings[0], "font sizes") {
		t.Errorf("warnings = %q, want exactly one 'slide 1: ... font sizes ...'", res.Warnings)
	}
}

func TestMoreThanFourColumnGroupsInARowAreRefused(t *testing.T) {
	shapes := []pptxtest.Shape{text(20, 40, 600, 60, 50, "Stats")}
	for i, name := range []string{"one", "two", "three", "four", "five"} {
		shapes = append(shapes, stat(20+float64(i)*190, fmt.Sprint(i+1), 18, "cap "+name)...)
	}

	res := slideOf(t, shapes...)

	want := "Stats\n\n1\n\n2\n\n3\n\n4\n\n5\n\ncap one\n\ncap two\n\ncap three\n\ncap four\n\ncap five\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 1 || !strings.HasPrefix(res.Warnings[0], "slide 1: ") || !strings.Contains(res.Warnings[0], "more than 4") {
		t.Errorf("warnings = %q, want exactly one 'slide 1: ... more than 4 ...'", res.Warnings)
	}
}

func TestColumnGroupsWithADifferentNumberOfTextBoxesAreRefused(t *testing.T) {
	shapes := []pptxtest.Shape{text(20, 40, 600, 60, 50, "Stats")}
	shapes = append(shapes, stat(100, "10", 18, "per week")...)
	shapes = append(shapes, stat(500, "20", 18, "per day")...)
	shapes = append(shapes, text(500, 300, 170, 30, 12, "(estimate)"))

	res := slideOf(t, shapes...)

	want := "Stats\n\n10\n\n20\n\nper week\n\nper day\n\n(estimate)\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 1 {
		t.Errorf("warnings = %q, want exactly one", res.Warnings)
	}
}

func TestOneCardIsNotColumnsAndDoesNotHideTheStacksBesideIt(t *testing.T) {
	shapes := []pptxtest.Shape{
		text(20, 20, 600, 60, 40, "Mixed"),
		card(20, 100, 400, 90),
		text(30, 105, 80, 30, 20, "Note:"),
		text(200, 105, 150, 30, 20, "read this"),
	}
	shapes = append(shapes, stat(100, "10", 18, "per week")...)
	shapes = append(shapes, stat(500, "20", 18, "per day")...)

	res := slideOf(t, shapes...)

	want := "Mixed\n===\n\nNote:\n\nread this\n\n" +
		"<!-- column_layout: [1, 1] -->\n\n<!-- column: 0 -->\n\n10\n\nper week\n\n<!-- column: 1 -->\n\n20\n\nper day\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}

func TestCardsOneAboveTheOtherAreNotColumns(t *testing.T) {
	res := slideOf(t,
		text(50, 30, 600, 60, 50, "Cards"),
		card(50, 150, 400, 100), text(60, 160, 100, 40, 30, "A1"), text(180, 200, 230, 30, 20, "A2 more"),
		card(50, 300, 400, 100), text(60, 310, 100, 40, 30, "B1"), text(180, 350, 230, 30, 20, "B2 more"))

	want := "Cards\n===\n\nA1\n\nA2 more\n\nB1\n\nB2 more\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}
