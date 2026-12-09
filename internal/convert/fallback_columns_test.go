package convert_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/solarisjon/tuipresent/internal/convert"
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
		{"text outside the cards", []pptxtest.Shape{
			card(50, 150, 400, 200), card(500, 150, 400, 200), a1, a2, b1, b2, text(60, 400, 300, 30, 20, "Footer")},
			"Cards\n===\n\n<!-- column_layout: [1, 1] -->\n\n<!-- column: 0 -->\n\nA1\n\nA2 more\n\n<!-- column: 1 -->\n\nB1\n\nB2 more\n\n<!-- reset_layout -->\n\nFooter\n"},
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

// Changed from TestColumnGroupsWithDifferentFontSizesAreRefused: groups need not
// share one pattern of font sizes any more.
func TestColumnGroupsNeedNotShareAPatternOfFontSizes(t *testing.T) {
	shapes := []pptxtest.Shape{text(20, 40, 600, 60, 50, "Stats")}
	shapes = append(shapes, stat(100, "10", 18, "per week")...)
	shapes = append(shapes, stat(500, "20", 24, "per day")...)

	res := slideOf(t, shapes...)

	want := "Stats\n===\n\n<!-- column_layout: [1, 1] -->\n\n<!-- column: 0 -->\n\n10\n\nper week\n\n<!-- column: 1 -->\n\n20\n\nper day\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}

// Changed from TestMoreThanFourColumnGroupsInARowAreRefused: five groups in a row
// are not refused; they are written one after another, with no column layout.
func TestMoreThanFourColumnGroupsInARowAreWrittenOneAfterTheOther(t *testing.T) {
	shapes := []pptxtest.Shape{text(20, 40, 600, 60, 50, "Stats")}
	for i, name := range []string{"one", "two", "three", "four", "five"} {
		shapes = append(shapes, stat(20+float64(i)*190, fmt.Sprint(i+1), 18, "cap "+name)...)
	}

	res := slideOf(t, shapes...)

	want := "Stats\n===\n\n1\n\ncap one\n\n2\n\ncap two\n\n3\n\ncap three\n\n4\n\ncap four\n\n5\n\ncap five\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}

// Changed from TestColumnGroupsWithADifferentNumberOfTextBoxesAreRefused: groups
// need not have the same number of text boxes any more.
func TestColumnGroupsNeedNotHaveTheSameNumberOfTextBoxes(t *testing.T) {
	shapes := []pptxtest.Shape{text(20, 40, 600, 60, 50, "Stats")}
	shapes = append(shapes, stat(100, "10", 18, "per week")...)
	shapes = append(shapes, stat(500, "20", 18, "per day")...)
	shapes = append(shapes, text(500, 300, 170, 30, 12, "(estimate)"))

	res := slideOf(t, shapes...)

	want := "Stats\n===\n\n<!-- column_layout: [1, 1] -->\n\n<!-- column: 0 -->\n\n10\n\nper week\n\n<!-- column: 1 -->\n\n20\n\nper day\n\n(estimate)\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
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

func TestSmallFilledShapesBesideSameSizeLinesMakeAList(t *testing.T) {
	// 960 x 540 pt: a marker is at most 24.3 pt (0.045 H) on a side and at most
	// 28.8 pt (0.03 W) from its line; the lines are 20 pt unless a case says so.
	const asList = "Wins\n===\n\n* one\n* two\n* three\n"
	const asParagraphs = "Wins\n===\n\none\n\ntwo\n\nthree\n"
	type markers struct {
		side     float64 // of every marker; 14 if 0
		wide     float64 // width of every marker, if not side
		tall     float64 // height of every marker, if not side
		unfilled bool
		textLeft float64    // of every line; 100 if 0 (the markers end at 84)
		dy       float64    // marker top relative to the line's top; 3 if 0
		sizes    [3]float64 // font sizes of the lines; 20 if 0
		without  []int      // 1-based lines that have no marker
	}
	cases := []struct {
		name string
		markers
		want string
	}{
		{"markers beside three lines", markers{}, asList},
		{"just small enough", markers{side: 24}, asList},
		{"too big", markers{side: 25}, asParagraphs},
		{"too wide, like a rail", markers{wide: 40}, asParagraphs},
		{"too tall, like a rail", markers{tall: 40}, asParagraphs},
		{"not filled", markers{unfilled: true}, asParagraphs},
		{"just near enough", markers{textLeft: 112}, asList},
		{"too far", markers{textLeft: 114}, asParagraphs},
		{"on the line", markers{textLeft: 80}, asParagraphs},
		{"far above the line", markers{dy: -140}, asParagraphs},
		{"far below the line", markers{dy: 140}, asParagraphs},
		{"two of three lines have a marker", markers{without: []int{1}}, "Wins\n===\n\none\n\n* two\n* three\n"},
		{"only one line has a marker", markers{without: []int{1, 3}}, asParagraphs},
		{"lines of different sizes", markers{sizes: [3]float64{20, 20, 26}}, asParagraphs},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := c.markers
			side, left, dy := m.side, m.textLeft, m.dy
			if side == 0 {
				side = 14
			}
			if left == 0 {
				left = 100
			}
			if dy == 0 {
				dy = 3
			}
			shapes := []pptxtest.Shape{text(50, 20, 500, 60, 40, "Wins")}
			for i, word := range []string{"one", "two", "three"} {
				y, size := 150+50*float64(i), m.sizes[i]
				if size == 0 {
					size = 20
				}
				if !slices.Contains(m.without, i+1) {
					w, h := side, side
					if m.wide != 0 {
						w = m.wide
					}
					if m.tall != 0 {
						h = m.tall
					}
					shapes = append(shapes, pptxtest.Rect(frame(70, y+dy, w, h), !m.unfilled))
				}
				shapes = append(shapes, text(left, y, 300, 30, size, word))
			}
			if got := slideOf(t, shapes...).Markdown; got != c.want {
				t.Errorf("markdown:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestMarkersOnlyMakeLinesNotClaimedByAnythingElseIntoAList(t *testing.T) {
	// A dot beside the eyebrow, and another beside a footnote of the same size.
	res := slideOf(t,
		pptxtest.Rect(frame(112, 62, 10, 10), true), text(130, 60, 200, 20, 12, "EYEBROW"),
		text(100, 100, 500, 50, 40, "Title"),
		pptxtest.Rect(frame(82, 302, 10, 10), true), text(100, 300, 200, 20, 12, "Footnote"))

	want := "Title\n===\n\n<!-- subtitle: EYEBROW -->\n\nFootnote\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}

func TestMarkersBesideTextBoxesInColumnsDoNotMakeALineAboveThemAListItem(t *testing.T) {
	shapes := []pptxtest.Shape{
		text(20, 20, 600, 60, 40, "Title"),
		pptxtest.Rect(frame(80, 262, 14, 14), true), // beside a caption that is in a column
		pptxtest.Rect(frame(280, 402, 14, 14), true), text(300, 400, 200, 25, 18, "Footnote"),
	}
	shapes = append(shapes, stat(100, "10", 18, "per week")...)
	shapes = append(shapes, stat(500, "20", 18, "per day")...)

	res := slideOf(t, shapes...)

	want := "Title\n===\n\n" +
		"<!-- column_layout: [1, 1] -->\n\n<!-- column: 0 -->\n\n10\n\nper week\n\n<!-- column: 1 -->\n\n20\n\nper day\n\n" +
		"<!-- reset_layout -->\n\nFootnote\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}

func TestABlankParagraphInAMarkedLineIsNotAnEmptyListItem(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Add(
		text(50, 20, 500, 60, 40, "Wins"),
		pptxtest.Rect(frame(70, 153, 14, 14), true),
		pptxtest.TextBox(frame(100, 150, 300, 60), sized("one", 20), sized("  ", 20)),
		pptxtest.Rect(frame(70, 203, 14, 14), true), text(100, 200, 300, 30, 20, "two"))

	got := convertDeck(t, d, convert.Options{}).Markdown

	if want := "Wins\n===\n\n* one\n* two\n"; got != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
	}
}
