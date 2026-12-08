package convert_test

import (
	"strings"
	"testing"

	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
)

// oneWarning checks that res has exactly one warning, for slide 1 and mentioning
// the keyword, which names the reason the layer gave up.
func oneWarning(t *testing.T, warnings []string, keyword string) {
	t.Helper()
	if len(warnings) != 1 || !strings.HasPrefix(warnings[0], "slide 1: ") || !strings.Contains(warnings[0], keyword) {
		t.Errorf("warnings = %q, want exactly one 'slide 1: ... %s ...'", warnings, keyword)
	}
}

func TestTextBoxesInOneRowAreReadLeftToRightWhateverTheirTopsWithinAQuarterOfTheirSize(t *testing.T) {
	// 20 pt text: tops within 5 pt are one row.
	cases := []struct {
		name     string
		rightTop float64
		want     string
	}{
		{"right box 2 pt higher", 148, "Row\n===\n\nLeft\n\nRight\n"},
		{"right box 6 pt higher", 144, "Row\n===\n\nRight\n\nLeft\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := slideOf(t,
				text(50, 20, 500, 60, 40, "Row"),
				text(100, 150, 200, 30, 20, "Left"),
				text(500, c.rightTop, 200, 30, 20, "Right"))

			if res.Markdown != c.want {
				t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, c.want)
			}
		})
	}
}

func TestASlideIsCentredWhenItsTopmostTextStartsAtAFifthOfTheHeightOrLower(t *testing.T) {
	// 540 pt high: 108 pt. The title is in one row with a smaller box that is a
	// hair higher, and it is the smaller box that decides.
	cases := []struct {
		name     string
		rightTop float64
		want     string
	}{
		{"topmost text just below the line", 108.2, "<!-- jump_to_middle -->\n\nRow\n===\n\nRight\n"},
		{"topmost text just above the line", 107, "Row\n===\n\nRight\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := slideOf(t,
				text(50, 108.5, 400, 60, 40, "Row"),
				text(500, c.rightTop, 200, 30, 20, "Right"))

			if res.Markdown != c.want {
				t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, c.want)
			}
		})
	}
}

func TestTwoTextsTyingForTheTitleInDifferentColumnsAreRefused(t *testing.T) {
	res := slideOf(t,
		text(50, 20, 400, 60, 40, "Left heading"),
		text(500, 150, 400, 60, 40, "Right heading"),
		text(50, 300, 400, 30, 20, "Some text"))

	want := "Left heading\n\nRight heading\n\nSome text\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	oneWarning(t, res.Warnings, "tie")
}

func TestEqualLinesInOneColumnHaveNoTitleAndAreNotRefused(t *testing.T) {
	res := slideOf(t,
		text(50, 20, 400, 40, 30, "one"),
		text(50, 80, 400, 40, 30.5, "two"),
		text(50, 140, 400, 40, 30, "three"))

	want := "one\n\ntwo\n\nthree\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}

func TestTextBoxesLyingOverEachOtherAreRefused(t *testing.T) {
	res := slideOf(t,
		text(50, 20, 400, 60, 40, "Heading"),
		text(60, 40, 200, 30, 20, "Over the heading"))

	want := "Heading\n\nOver the heading\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	oneWarning(t, res.Warnings, "overlap")
}

func TestTheDroppedQuoteMarkMayLieOverTheQuote(t *testing.T) {
	res := slideOf(t,
		text(100, 40, 700, 300, 80, "“"), // its box covers the quote below
		text(100, 160, 700, 60, 30, "To be or not to be."),
		text(100, 240, 300, 30, 20, "Somebody"))

	want := "*“To be or not to be.”*\n\n**Somebody**\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}

func TestTextBoxesOverlapWhenTheyShareHalfOfTheSmallerOne(t *testing.T) {
	// The heading box covers 20..80 pt down; a 30 pt tall box starting at y
	// shares (80 - y) / 30 of itself with it.
	cases := []struct {
		name    string
		y       float64
		refused bool
	}{
		{"60 percent", 62, true},
		{"40 percent", 68, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := slideOf(t,
				text(50, 20, 400, 60, 40, "Heading"),
				text(60, c.y, 200, 30, 20, "Under"))

			if got := len(res.Warnings) == 1; got != c.refused {
				t.Errorf("refused = %v (warnings %q), want %v", got, res.Warnings, c.refused)
			}
		})
	}
}

func TestASlideWithAConnectorIsADiagramAndIsRefused(t *testing.T) {
	res := slideOf(t,
		text(50, 20, 400, 60, 40, "Flow"),
		text(100, 150, 120, 30, 20, "Start"),
		pptxtest.Connector(frame(230, 164, 260, 0)),
		text(500, 150, 120, 30, 20, "End"))

	want := "Flow\n\nStart\n\nEnd\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	oneWarning(t, res.Warnings, "connector")
}

func TestATextBoxWithParagraphsOfDifferentSizesIsRefused(t *testing.T) {
	cases := []struct {
		name    string
		second  float64
		want    string
		refused bool
	}{
		{"30 pt and 16 pt", 16, "Title\n\nHeading line\n\nsmall print\n", true},
		{"30 pt and 30 pt", 30, "Title\n===\n\nHeading line\n\nsmall print\n", false},
		{"30 pt and 29 pt", 29, "Title\n===\n\nHeading line\n\nsmall print\n", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := slideOf(t,
				text(50, 20, 400, 60, 50, "Title"),
				pptxtest.TextBox(frame(50, 200, 400, 100), sized("Heading line", 30), sized("small print", c.second)))

			if res.Markdown != c.want {
				t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, c.want)
			}
			if c.refused {
				oneWarning(t, res.Warnings, "mix")
			} else if len(res.Warnings) != 0 {
				t.Errorf("warnings = %q, want none", res.Warnings)
			}
		})
	}
}

func TestAChartIsSkippedWithAWarningAndTheRestOfTheSlideStillConverts(t *testing.T) {
	res := slideOf(t,
		text(50, 20, 400, 60, 40, "Revenue"),
		pptxtest.GraphicFrame(frame(100, 150, 500, 300), pptxtest.ChartURI),
		text(100, 470, 300, 30, 20, "Source: finance"))

	want := "Revenue\n===\n\nSource: finance\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	oneWarning(t, res.Warnings, "chart")
}

func TestTextBoxesOffTheSlideAreIgnored(t *testing.T) {
	cases := []struct {
		name string
		box  pptxtest.Shape
	}{
		{"left of the slide", text(-500, 100, 400, 120, 100, "Hidden in the wings")},
		{"above the slide", text(100, -300, 400, 120, 100, "Hidden in the wings")},
		{"right of the slide", text(1000, 100, 400, 120, 100, "Hidden in the wings")},
		{"below the slide", text(100, 560, 400, 120, 100, "Hidden in the wings")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := slideOf(t, c.box, text(50, 20, 400, 60, 40, "Title"), text(50, 150, 400, 30, 20, "Body"))

			if want := "Title\n===\n\nBody\n"; res.Markdown != want {
				t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
			}
			if len(res.Warnings) != 0 {
				t.Errorf("warnings = %q, want none", res.Warnings)
			}
		})
	}
}

func TestATableWithoutRowsWritesNothing(t *testing.T) {
	res := slideOf(t,
		text(50, 20, 300, 60, 50, "Title"),
		pptxtest.Table(frame(50, 150, 400, 100)))

	if want := "Title\n===\n"; res.Markdown != want {
		t.Errorf("markdown:\n%q\nwant:\n%q", res.Markdown, want)
	}
}

func TestAFallbackTitleTooWideForALineIsABoldParagraphWithAWarning(t *testing.T) {
	wide := strings.Repeat("w", 73)
	res := slideOf(t, text(50, 20, 900, 60, 40, wide), text(50, 150, 300, 30, 20, "Body"))

	want := "**" + wide + "**\n\nBody\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	oneWarning(t, res.Warnings, "title")
}
