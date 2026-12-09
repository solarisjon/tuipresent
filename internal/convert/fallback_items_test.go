package convert_test

import (
	"testing"

	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
)

// P1: every non-blank paragraph of a text box is an item of its own, with its
// own font size and an estimated top.

func TestASlideOfOnlyTextBoxesThatMixFontSizesStillHasATitle(t *testing.T) {
	// The old refusal case: every box has paragraphs of several sizes.
	res := slideOf(t,
		pptxtest.TextBox(frame(50, 20, 500, 150), sized("Big idea", 40), sized("supporting line", 18), sized("another line", 18)),
		pptxtest.TextBox(frame(50, 300, 500, 100), sized("Second head", 24), sized("detail", 14)))

	want := "Big idea\n===\n\nsupporting line\n\nanother line\n\nSecond head\n\ndetail\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}

func TestAParagraphThatWrapsPushesTheNextOneDown(t *testing.T) {
	// A 40 pt title and a 20 pt line in one 300 pt wide box. Text is estimated at
	// half its font size per character: 15 characters of 40 pt are 300 pt, one
	// line; 16 are 320 pt, two. The subtitle's top is then 48 pt or 96 pt under
	// the title's, and a subtitle is at most 1.8 T = 72 pt under it.
	cases := []struct {
		name, title, want string
	}{
		{"a title of 15 characters fits on a line", "Fifteen chars!!",
			"Fifteen chars!!\n===\n\n<!-- subtitle: and a line under it -->\n"},
		{"a title of 16 characters wraps onto two lines", "Sixteen chars!!!",
			"Sixteen chars!!!\n===\n\nand a line under it\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := slideOf(t, pptxtest.TextBox(frame(50, 20, 300, 150),
				sized(c.title, 40), sized("and a line under it", 20)))

			if res.Markdown != c.want {
				t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, c.want)
			}
		})
	}
}

func TestTheItemsOfOneBoxStayTogetherWhenTheyWrapPastTheNextBoxsTop(t *testing.T) {
	// The first paragraph of the narrow box is 40 characters of 16 pt (320 pt in
	// a 120 pt box: three lines), so the second starts about 58 pt down, at y 158,
	// below the top of the box under it (y 130). That box still comes after both.
	res := slideOf(t,
		pptxtest.TextBox(frame(50, 100, 120, 40), sized("a paragraph of about forty characters!!", 16), sized("second", 16)),
		text(50, 130, 300, 30, 16, "below"))

	want := "a paragraph of about forty characters!!\n\nsecond\n\nbelow\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}

func TestOneTextBoxBesideThreeMarkersGivesThreeListItems(t *testing.T) {
	// Three 20 pt paragraphs in one box, each 24 pt under the one before it, and
	// a dot beside each.
	res := slideOf(t,
		text(50, 20, 500, 60, 40, "Wins"),
		pptxtest.Rect(frame(70, 153, 14, 14), true),
		pptxtest.Rect(frame(70, 177, 14, 14), true),
		pptxtest.Rect(frame(70, 201, 14, 14), true),
		pptxtest.TextBox(frame(100, 150, 300, 90), sized("one", 20), sized("two", 20), sized("three", 20)))

	want := "Wins\n===\n\n* one\n* two\n* three\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}

func TestALineIsEstimatedAtOnePointTwoTimesItsFontSize(t *testing.T) {
	// Three 20 pt paragraphs from y 150 start at 150, 174 and 198, and the middle
	// of each first line is 10 pt under that: 160, 184 and 208. A marker 14 pt
	// high at y counts for the lines whose middle is within [y - 10, y + 34]. One
	// marker, placed either side of the second line, tells where it was put:
	cases := []struct {
		name   string
		y      float64
		marked string // what the marker makes of the lines
		want   string
	}{
		// [183.5, 227.5]: the second and third lines. With lines of 1.15 times
		// the font size the second would start at 173, its middle at 183, too high.
		{"a marker that only a line at 1.2 times reaches", 193.5, "lines 2 and 3", "one\n\n* two\n* three\n"},
		// [140.5, 184.5]: the first and second lines. With lines of 1.25 times
		// the font size the second would start at 175, its middle at 185.
		{"a marker that a line at 1.25 times is too low for", 150.5, "lines 1 and 2", "* one\n* two\n\nthree\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := slideOf(t,
				text(50, 20, 500, 60, 40, "Wins"),
				pptxtest.Rect(frame(70, c.y, 14, 14), true),
				pptxtest.TextBox(frame(100, 150, 300, 90), sized("one", 20), sized("two", 20), sized("three", 20)))

			if want := "Wins\n===\n\n" + c.want; res.Markdown != want {
				t.Errorf("marker serving %s:\n%s\nwant:\n%s", c.marked, res.Markdown, want)
			}
		})
	}
}
