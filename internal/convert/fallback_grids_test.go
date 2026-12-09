package convert_test

import (
	"testing"

	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
)

// P4 and P5: how the groups of a slide (cards, stacks of text boxes) are laid out.

func TestAPanelWithOneBoxOfSeveralParagraphsIsACardAsMuchAsOneWithTwoBoxes(t *testing.T) {
	// A 2x2 grid of panels. Three hold one text box (a heading and two typed
	// bullets); the fourth holds two boxes side by side. All four are cards.
	res := slideOf(t,
		text(43, 26, 691, 68, 31, "Define the way we work"),
		card(43, 120, 425, 155),
		pptxtest.TextBox(frame(61, 132, 389, 130), sized("First role", 20), sized("•  one", 16), sized("•  two", 16)),
		card(492, 120, 425, 155),
		pptxtest.TextBox(frame(510, 132, 389, 130), sized("Second role", 20), sized("•  three", 16), sized("•  four", 16)),
		card(43, 295, 425, 155),
		pptxtest.TextBox(frame(61, 308, 188, 130), sized("DO", 18), sized("•  keep", 12), sized("•  go", 12)),
		pptxtest.TextBox(frame(262, 308, 188, 130), sized("DON'T", 18), sized("•  skip", 12), sized("•  stop", 12)),
		card(492, 295, 425, 155),
		pptxtest.TextBox(frame(510, 308, 389, 130), sized("Starting out", 18), sized("•  five", 14), sized("•  six", 14)))

	want := "Define the way we work\n===\n\n" +
		"<!-- column_layout: [1, 1] -->\n\n<!-- column: 0 -->\n\nFirst role\n\n* one\n* two\n\n<!-- column: 1 -->\n\nSecond role\n\n* three\n* four\n\n" +
		"<!-- reset_layout -->\n\n&#8203;\n\n" +
		"<!-- column_layout: [1, 1] -->\n\n<!-- column: 0 -->\n\nDO\n\n* keep\n* go\n\nDON'T\n\n* skip\n* stop\n\n<!-- column: 1 -->\n\nStarting out\n\n* five\n* six\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}

func TestGroupsInDifferentColumnsThatAreNotSideBySideAreNotColumns(t *testing.T) {
	// The bullets and the callout under them start 22 pt apart and centre 18 pt
	// apart, so they are two columns by their left edges, but the callout starts
	// below where the bullets end: a staircase, not columns.
	res := slideOf(t,
		text(50, 30, 864, 50, 28, "Why we asked"),
		pptxtest.TextBox(frame(50, 115, 540, 230), sized("•  First point of the program.", 17), sized("•  Second point, a little longer.", 17)),
		card(50, 342, 500, 108),
		pptxtest.TextBox(frame(72, 359, 460, 79), sized("Success today", 16), sized("Hear how you see the culture.", 17)))

	want := "Why we asked\n===\n\n* First point of the program.\n* Second point, a little longer.\n\nSuccess today\n\nHear how you see the culture.\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}

func TestCardsThatShareACentreAreInOneColumnOfAnIrregularGrid(t *testing.T) {
	// The second card on the left is narrower and starts 20 pt further right than
	// the first, but they are centred on one line. The third card is on the right.
	res := slideOf(t,
		text(43, 26, 691, 68, 31, "Centred"),
		card(43, 100, 428, 100), text(61, 110, 390, 25, 14, "ALPHA"), text(61, 140, 390, 50, 13, "first"),
		card(63, 230, 388, 100), text(81, 240, 350, 25, 14, "BRAVO"), text(81, 270, 350, 50, 13, "second"),
		card(488, 100, 428, 313), text(506, 110, 390, 25, 14, "CHARLIE"), text(506, 140, 390, 50, 13, "third"))

	want := "Centred\n===\n\n<!-- column_layout: [1, 1] -->\n\n<!-- column: 0 -->\n\nALPHA\n\nfirst\n\nBRAVO\n\nsecond\n\n" +
		"<!-- column: 1 -->\n\nCHARLIE\n\nthird\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}

func TestTheColumnsOfAnIrregularGridAreInOrderOfTheirLeftEdgeWhicheverStartsHigher(t *testing.T) {
	// The card on the right starts higher, so it is met first in reading order,
	// and is still the second column.
	res := slideOf(t,
		text(43, 26, 691, 68, 31, "Mirrored"),
		card(43, 150, 428, 100), text(61, 160, 390, 25, 14, "ALPHA"), text(61, 190, 390, 50, 13, "first"),
		card(43, 270, 428, 100), text(61, 280, 390, 25, 14, "BRAVO"), text(61, 310, 390, 50, 13, "second"),
		card(488, 100, 428, 313), text(506, 110, 390, 25, 14, "CHARLIE"), text(506, 140, 390, 50, 13, "third"))

	want := "Mirrored\n===\n\n<!-- column_layout: [1, 1] -->\n\n<!-- column: 0 -->\n\nALPHA\n\nfirst\n\nBRAVO\n\nsecond\n\n" +
		"<!-- column: 1 -->\n\nCHARLIE\n\nthird\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}

func TestStacksOfTextBoxesStartingAtDifferentHeightsAreColumnsWhileTheyOverlapInHeight(t *testing.T) {
	// The left stack's boxes run from 100 to 180 and the right stack starts at
	// 175: the stacks are not in one row, but they are side by side.
	res := slideOf(t,
		text(50, 20, 600, 50, 36, "Offset"),
		text(50, 100, 300, 40, 20, "Left one"), text(50, 140, 300, 40, 20, "Left two"),
		text(500, 175, 300, 40, 20, "Right one"), text(500, 215, 300, 40, 20, "Right two"))

	want := "Offset\n===\n\n<!-- column_layout: [1, 1] -->\n\n<!-- column: 0 -->\n\nLeft one\n\nLeft two\n\n" +
		"<!-- column: 1 -->\n\nRight one\n\nRight two\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}

func TestAGridWhoseSecondRowIsShiftedIsNotRegularAndIsWrittenOneGroupAfterTheOther(t *testing.T) {
	// Three stacks of two boxes in each of two rows. The second row starts 20 pt
	// to the right of the first, so the rows do not line up and there are six
	// columns by left edge: too many for a column layout.
	shapes := []pptxtest.Shape{text(50, 20, 600, 50, 40, "Shifted")}
	names := [][]string{{"Ant", "Bee"}, {"Cat", "Dog"}, {"Elk", "Fox"}, {"Gnu", "Hen"}, {"Ibis", "Jay"}, {"Kiwi", "Lynx"}}
	for i, pair := range names {
		x := 50 + 300*float64(i%3) + 20*float64(i/3)
		y := 100 + 120*float64(i/3)
		shapes = append(shapes, text(x, y, 200, 40, 16, pair[0]), text(x, y+50, 200, 40, 16, pair[1]))
	}

	res := slideOf(t, shapes...)

	want := "Shifted\n===\n\nAnt\n\nBee\n\nCat\n\nDog\n\nElk\n\nFox\n\nGnu\n\nHen\n\nIbis\n\nJay\n\nKiwi\n\nLynx\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}

func TestGroupsWrittenOneAfterTheOtherAreReadInBandsNotInRows(t *testing.T) {
	// Five stacks of two boxes. The first is tall, so the others are all in its
	// band and are read left to right, though the second starts lower than the
	// third, fourth and fifth, which are in an earlier row.
	shapes := []pptxtest.Shape{
		text(20, 20, 400, 50, 40, "Bands"),
		text(20, 100, 150, 40, 16, "One top"), text(20, 140, 150, 300, 16, "One bottom"),
	}
	for i, y := range []float64{160, 110, 120, 130} {
		x := 200 + 180*float64(i)
		name := []string{"Two", "Three", "Four", "Five"}[i]
		shapes = append(shapes, text(x, y, 150, 40, 16, name+" top"), text(x, y+50, 150, 40, 16, name+" bottom"))
	}

	res := slideOf(t, shapes...)

	want := "Bands\n===\n\nOne top\n\nOne bottom\n\nTwo top\n\nTwo bottom\n\nThree top\n\nThree bottom\n\n" +
		"Four top\n\nFour bottom\n\nFive top\n\nFive bottom\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}

func TestGroupsInDifferentColumnsThatOverlapAcrossAreNotColumnAligned(t *testing.T) {
	// Cards cluster into two columns by their left edges, or into four, but a card
	// of one column reaches over the card of another: not columns, so the cards
	// are written one after another, in bands.
	cases := []struct {
		name   string
		shapes []pptxtest.Shape
		want   string
	}{
		{"a wide card over two narrow ones", []pptxtest.Shape{
			text(43, 26, 691, 68, 31, "Wide over two"),
			card(43, 100, 860, 80), text(61, 110, 820, 25, 14, "WIDE"), text(61, 140, 820, 30, 13, "wide text"),
			card(43, 200, 420, 100), text(61, 210, 380, 25, 14, "LEFT"), text(61, 240, 380, 40, 13, "left text"),
			card(483, 200, 420, 100), text(501, 210, 380, 25, 14, "RIGHT"), text(501, 240, 380, 40, 13, "right text")},
			"Wide over two\n===\n\nWIDE\n\nwide text\n\nLEFT\n\nleft text\n\nRIGHT\n\nright text\n"},
		{"a grid whose second row is shifted by 20 pt", []pptxtest.Shape{
			text(43, 26, 691, 68, 31, "Staggered"),
			card(43, 100, 400, 100), text(61, 110, 360, 25, 14, "A1"), text(61, 140, 360, 40, 13, "a1 text"),
			card(488, 100, 400, 100), text(506, 110, 360, 25, 14, "B1"), text(506, 140, 360, 40, 13, "b1 text"),
			card(63, 230, 400, 100), text(81, 240, 360, 25, 14, "A2"), text(81, 270, 360, 40, 13, "a2 text"),
			card(508, 230, 400, 100), text(526, 240, 360, 25, 14, "B2"), text(526, 270, 360, 40, 13, "b2 text")},
			"Staggered\n===\n\nA1\n\na1 text\n\nB1\n\nb1 text\n\nA2\n\na2 text\n\nB2\n\nb2 text\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := slideOf(t, c.shapes...).Markdown; got != c.want {
				t.Errorf("markdown:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestAnIrregularGridOfFourColumnsIsOneColumnLayoutOfFour(t *testing.T) {
	// Four columns of cards, the first with a second card under it, so the rows
	// differ (four cards, then one) and the grid is not regular.
	shapes := []pptxtest.Shape{text(20, 20, 600, 50, 40, "Four")}
	for i, name := range []string{"Ant", "Bee", "Cat", "Dog"} {
		x := 20 + 235*float64(i)
		shapes = append(shapes, card(x, 100, 215, 100), text(x+10, 110, 195, 30, 16, name+" top"), text(x+10, 150, 195, 30, 16, name+" bottom"))
	}
	shapes = append(shapes, card(20, 220, 215, 100), text(30, 230, 195, 30, 16, "Elk top"), text(30, 270, 195, 30, 16, "Elk bottom"))

	res := slideOf(t, shapes...)

	want := "Four\n===\n\n<!-- column_layout: [1, 1, 1, 1] -->\n\n" +
		"<!-- column: 0 -->\n\nAnt top\n\nAnt bottom\n\nElk top\n\nElk bottom\n\n" +
		"<!-- column: 1 -->\n\nBee top\n\nBee bottom\n\n" +
		"<!-- column: 2 -->\n\nCat top\n\nCat bottom\n\n" +
		"<!-- column: 3 -->\n\nDog top\n\nDog bottom\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}

func TestGroupsApartButNotLevelWithEachOtherAreNotColumns(t *testing.T) {
	// The second stack is to the right of the first, with room between them, but
	// starts below where the first ends: a diagonal, not columns.
	res := slideOf(t,
		text(50, 20, 600, 50, 36, "Diagonal"),
		text(50, 100, 300, 40, 20, "Left one"), text(50, 140, 300, 40, 20, "Left two"),
		text(500, 220, 300, 40, 20, "Right one"), text(500, 260, 300, 40, 20, "Right two"))

	want := "Diagonal\n===\n\nLeft one\n\nLeft two\n\nRight one\n\nRight two\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}

func TestATextBoxBelongsToTheCardThatHoldsTheCentreOfItsFrame(t *testing.T) {
	// The first box of the left card starts 10 pt above its panel but is centred
	// inside it, so both cards have two boxes. The note under the left card is in
	// the same column but outside the panel, so it is not part of the card.
	res := slideOf(t,
		text(50, 20, 600, 50, 40, "Frames"),
		card(50, 150, 400, 100), text(60, 140, 380, 40, 16, "ALPHA"), text(60, 190, 380, 40, 16, "first"),
		card(500, 150, 400, 100), text(510, 160, 380, 30, 16, "BRAVO"), text(510, 200, 380, 30, 16, "second"),
		text(60, 300, 380, 30, 16, "Note below"))

	want := "Frames\n===\n\n<!-- column_layout: [1, 1] -->\n\n<!-- column: 0 -->\n\nALPHA\n\nfirst\n\n<!-- column: 1 -->\n\nBRAVO\n\nsecond\n\n" +
		"<!-- reset_layout -->\n\nNote below\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}
