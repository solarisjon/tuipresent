package convert_test

import (
	"testing"

	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
)

// Slide archetypes of a script-generated deck (960 x 540 pt: pptxtest's default
// size; frames in points, run sizes in hundredths of a point), built from
// SYNTHETIC text. Each is a slide made only of free text boxes and filled
// rectangles, the shape of a real deck that the fallback layer refused.

func TestACoverWithATitleAndASubtitleInOneTextBoxIsATitleAndASubtitle(t *testing.T) {
	// A1: one text box holds the 34 pt title and the 20 pt subtitle.
	res := slideOf(t,
		card(0, 0, 960, 169),
		pptxtest.TextBox(frame(61, 45, 835, 108), sized("Quarterly Kickoff", 34), sized("Working session with the team", 20)),
		pptxtest.TextBox(frame(61, 216, 835, 144),
			sized("Alex Doe  ·  Sam Roe", 18), sized("A listening session.", 18), sized("The program ties the work to the principles.", 17)),
		text(61, 425, 835, 58, 15, "September 2026"))

	want := "Quarterly Kickoff\n===\n\n<!-- subtitle: Working session with the team -->\n\n" +
		"Alex Doe  ·  Sam Roe\n\nA listening session.\n\nThe program ties the work to the principles.\n\nSeptember 2026\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}

func TestTypedBulletsInOneTextBoxThenACalloutAreAListAndTwoParagraphs(t *testing.T) {
	// A2: a rule under the title, a box of two typed bullets, and a callout (a
	// panel with a heading and a sentence, 16 pt and 17 pt).
	res := slideOf(t,
		text(50, 30, 864, 50, 28, "Why we asked"),
		card(50, 85, 108, 4),
		pptxtest.TextBox(frame(50, 115, 864, 230),
			sized("•  First point of the program.", 17), sized("•  Second point, a little longer than the first.", 17)),
		card(50, 342, 864, 108),
		pptxtest.TextBox(frame(72, 359, 821, 79), sized("Success today", 16), sized("Hear how you see the culture.", 17)))

	want := "Why we asked\n===\n\n* First point of the program.\n* Second point, a little longer than the first.\n\n" +
		"Success today\n\nHear how you see the culture.\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}
