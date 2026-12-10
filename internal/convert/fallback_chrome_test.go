package convert_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/solarisjon/tuipresent/internal/convert"
	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
)

// A script-made deck repeats a tagline or a source line at the foot of every
// slide, as plain text boxes. It is chrome, not content: text repeated on three
// or more slides in the top or bottom tenth of the slide is left out, with a
// warning that says what was dropped.
func TestTextRepeatedAtTheFootOfThreeSlidesIsChromeAndLeftOut(t *testing.T) {
	d := pptxtest.New() // 960 x 540 pt: the bottom tenth starts at 486
	for i := 1; i <= 4; i++ {
		s := d.AddSlide("titleOnly")
		s.Add(
			text(50, 30, 860, 50, 28, fmt.Sprintf("Slide %d title", i)),
			text(50, 120, 860, 40, 18, fmt.Sprintf("Body %d", i)),
			text(43, 506, 220, 22, 8.5, "SAMPLE PROGRAM TAGLINE"),
			text(753, 508, 163, 16, 11, "Example  Organisation |"),
			text(50, 220, 400, 30, 14, "Confidential")) // repeated, but in the body: content
		if i == 2 {
			s.Add(text(50, 500, 400, 20, 9, "Source: survey")) // at the foot, but on one slide only
		}
		if i <= 2 {
			s.Add(text(800, 4, 100, 20, 9, "Draft")) // at the head, but on only two slides
		}
	}

	res := convertDeck(t, d, convert.Options{})

	want := `Slide 1 title
===

Draft

Body 1

Confidential

<!-- end_slide -->

Slide 2 title
===

Draft

Body 2

Confidential

Source: survey

<!-- end_slide -->

Slide 3 title
===

Body 3

Confidential

<!-- end_slide -->

Slide 4 title
===

Body 4

Confidential
`
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 2 {
		t.Fatalf("warnings = %q, want one for each repeated text", res.Warnings)
	}
	for i, text := range []string{"SAMPLE PROGRAM TAGLINE", "Example Organisation |"} {
		w := res.Warnings[i]
		if !strings.HasPrefix(w, "slide 1: ") || !strings.Contains(w, text) || !strings.Contains(w, "4 slides") || !strings.Contains(w, "bottom") {
			t.Errorf("warning %d = %q, want 'slide 1: ... %q ... bottom ... 4 slides ...'", i, w, text)
		}
	}
}

func TestChromeAtTheHeadOfASlideIsLeftOutToo(t *testing.T) {
	d := pptxtest.New()
	for i := 1; i <= 3; i++ {
		d.AddSlide("titleOnly").Add(
			text(40, 8, 300, 24, 9, "ACME CORP · INTERNAL"),
			text(50, 60, 860, 50, 28, fmt.Sprintf("Title %d", i)))
	}

	res := convertDeck(t, d, convert.Options{})

	if want := "Title 1\n===\n\n<!-- end_slide -->\n\nTitle 2\n===\n\n<!-- end_slide -->\n\nTitle 3\n===\n"; res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "top") || !strings.Contains(res.Warnings[0], "ACME CORP · INTERNAL") {
		t.Errorf("warnings = %q, want one naming the text and 'top'", res.Warnings)
	}
}

// Chrome is repeated across slides, not within one: a text twice on each of two
// slides is still on two slides.
func TestATextRepeatedWithinSlidesButOnlyOnTwoSlidesIsNotChrome(t *testing.T) {
	d := pptxtest.New()
	for i := 1; i <= 2; i++ {
		d.AddSlide("titleOnly").Add(
			text(50, 60, 860, 50, 28, fmt.Sprintf("Title %d", i)),
			text(43, 500, 200, 20, 9, "Tagline"),
			text(500, 500, 200, 20, 9, "Tagline"))
	}

	res := convertDeck(t, d, convert.Options{})

	if !strings.Contains(res.Markdown, "Tagline") || len(res.Warnings) != 0 {
		t.Errorf("markdown %q, warnings %q: want the tagline kept and no warning", res.Markdown, res.Warnings)
	}
}
