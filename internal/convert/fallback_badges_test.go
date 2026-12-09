package convert_test

import (
	"testing"

	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
)

// P6: blank boxes never count, and a number badge is never a title or a subtitle.

func TestANumberBadgeRightUnderTheTitleIsAParagraphNotASubtitle(t *testing.T) {
	// 40 pt title; the badge is 20 pt and 56 pt under its top, where a sentence
	// would be the subtitle.
	res := slideOf(t,
		text(50, 20, 500, 50, 40, "Big Title"),
		text(50, 76, 100, 30, 20, "01"),
		text(50, 300, 500, 30, 16, "Body"))

	want := "Big Title\n===\n\n01\n\nBody\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}

func TestAnOversizedNumberBadgeInTheCornerIsAParagraphWhereReadingOrderPutsIt(t *testing.T) {
	// A 60 pt badge at the top right, above the title's row, is the first text on
	// the slide, but the title is the 31 pt line.
	res := slideOf(t,
		text(864, 4, 82, 87, 60, "02"),
		text(43, 26, 691, 68, 31, "Real title"),
		text(43, 300, 691, 30, 16, "Body text"))

	want := "Real title\n===\n\n02\n\nBody text\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}

func TestBlankTextBoxesNeverCount(t *testing.T) {
	// A big blank box above the slide's text (it would make a text start at the
	// top, and so not be centred), a blank one over the title (it would overlap),
	// one in a card (it would make two items), and a blank one at the title's size
	// (it would tie): none counts.
	blank := func(x, y, w, h, size float64) pptxtest.Shape {
		return pptxtest.TextBox(frame(x, y, w, h), sized("   ", size), sized("", size))
	}
	res := slideOf(t,
		blank(50, 10, 300, 40, 60),
		text(50, 200, 500, 60, 40, "Title"),
		blank(60, 210, 300, 40, 40),
		card(50, 300, 400, 100), text(60, 310, 380, 30, 16, "Alone in its card"), blank(60, 350, 380, 30, 16),
		card(500, 300, 400, 100), text(510, 310, 380, 30, 16, "Also alone"), blank(510, 350, 380, 30, 16))

	want := "<!-- jump_to_middle -->\n\nTitle\n===\n\nAlone in its card\n\nAlso alone\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}
