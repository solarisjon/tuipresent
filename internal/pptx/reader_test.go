package pptx_test

import (
	"reflect"
	"testing"

	"github.com/solarisjon/tuipresent/internal/pptx"
	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
)

// titleText returns the text of the slide's title placeholder.
func titleText(t *testing.T, s pptx.Slide) string {
	t.Helper()
	for _, sh := range s.Shapes {
		if sh.Kind == pptx.ShapeTitle {
			var text string
			for _, p := range sh.Paragraphs {
				for _, r := range p.Runs {
					text += r.Text
				}
			}
			return text
		}
	}
	t.Fatalf("slide has no title shape: %+v", s.Shapes)
	return ""
}

func TestOpenReturnsSlidesInSldIdLstOrderNotFileNameOrder(t *testing.T) {
	d := pptxtest.New()
	// Presentation order is first, second, third; the files are numbered backwards.
	d.AddSlide("title").File(3).Title("First")
	d.AddSlide("obj").File(2).Title("Second")
	d.AddSlide("obj").File(1).Title("Third")

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	var got []string
	for _, s := range p.Slides {
		got = append(got, titleText(t, s))
	}
	if want := []string{"First", "Second", "Third"}; !reflect.DeepEqual(got, want) {
		t.Errorf("slide titles = %q, want %q", got, want)
	}
	// ppt/presentation.xml declares <p:sldSz cx="12192000" cy="6858000"/>: 960 x 540 pt.
	if want := (pptx.Size{Width: 960, Height: 540}); p.SlideSize != want {
		t.Errorf("SlideSize = %+v, want %+v", p.SlideSize, want)
	}
}
