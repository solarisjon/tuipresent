package convert_test

import (
	"testing"

	"github.com/solarisjon/tuipresent/internal/convert"
	"github.com/solarisjon/tuipresent/internal/pptx"
	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
)

// convertDeck writes d as a .pptx, reads it back and converts it: the same
// path the CLI takes.
func convertDeck(t *testing.T, d *pptxtest.Deck, opt convert.Options) convert.Result {
	t.Helper()
	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}
	res, err := convert.Deck(p, opt)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestSlidesAreSeparatedAndNotesUseTheMultiLineForm(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("obj").Title("First").
		Placeholder(pptxtest.PH{Idx: 1}, pptxtest.P("one"), pptxtest.P("two")).
		Notes(pptxtest.P("n1"))
	d.AddSlide("obj").Title("Second").
		Placeholder(pptxtest.PH{Idx: 1}, pptxtest.P("three"))

	res := convertDeck(t, d, convert.Options{})

	want := `First
===

* one
* two

<!-- speaker_note:
n1
-->

<!-- end_slide -->

Second
===

* three
`
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if res.Slides != 2 || res.Notes != 1 {
		t.Errorf("Slides = %d, Notes = %d, want 2 and 1", res.Slides, res.Notes)
	}
}
