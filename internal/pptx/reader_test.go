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

// titleRuns returns the runs of the first paragraph of the first slide's title.
func titleRuns(t *testing.T, path string) []pptx.Run {
	t.Helper()
	p, err := pptx.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, sh := range p.Slides[0].Shapes {
		if sh.Kind == pptx.ShapeTitle {
			return sh.Paragraphs[0].Runs
		}
	}
	t.Fatal("no title shape")
	return nil
}

func TestRunsKeepFormattingAndOrder(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Placeholder(pptxtest.PH{Type: "title"}, pptxtest.Runs(
		pptxtest.Run{Text: "Plan", Bold: true},
		pptxtest.Run{Text: " the "},
		pptxtest.Run{Text: "work", Italic: true},
		pptxtest.Run{Text: "old", Strike: true},
		pptxtest.Run{Break: true},
		pptxtest.Run{Text: "next"},
	))

	got := titleRuns(t, d.Write(t))

	want := []pptx.Run{
		{Text: "Plan", Bold: true},
		{Text: " the "},
		{Text: "work", Italic: true},
		{Text: "old", Strike: true},
		{Break: true},
		{Text: "next"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("runs = %+v\nwant   %+v", got, want)
	}
}

func TestFieldsBecomeTextExceptSlideNumberAndDate(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Placeholder(pptxtest.PH{Type: "title"}, pptxtest.Runs(
		pptxtest.Run{Text: "Page "},
		pptxtest.Run{Field: "slidenum", Text: "3"},
		pptxtest.Run{Text: " of Q3 "},
		pptxtest.Run{Field: "datetime1", Text: "1/1/2024"},
		pptxtest.Run{Text: " "},
		pptxtest.Run{Field: "datetimeFigureOut", Text: "6/7/2024"},
		pptxtest.Run{Text: " by "},
		pptxtest.Run{Field: "authorname", Text: "Jane", Bold: true},
	))

	got := titleRuns(t, d.Write(t))

	// The slide number and both dates are dropped; their cached text is stale.
	want := []pptx.Run{
		{Text: "Page "},
		{Text: " of Q3 "},
		{Text: " "},
		{Text: " by "},
		{Text: "Jane", Bold: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("runs = %+v\nwant   %+v", got, want)
	}
}

func TestExternalHyperlinksResolveThroughRelationshipsInternalOnesCarryNoURL(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Placeholder(pptxtest.PH{Type: "title"}, pptxtest.Runs(
		pptxtest.Run{Text: "see "},
		pptxtest.Run{Text: "the spec", Link: "https://example.com/spec?a=1&b=2"},
		pptxtest.Run{Text: " or "},
		pptxtest.Run{Text: "next slide", LinkSlide: 2},
	))
	d.AddSlide("titleOnly").Title("Second")

	got := titleRuns(t, d.Write(t))

	want := []pptx.Run{
		{Text: "see "},
		{Text: "the spec", Link: "https://example.com/spec?a=1&b=2"},
		{Text: " or "},
		{Text: "next slide"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("runs = %+v\nwant   %+v", got, want)
	}
}

func TestAlternateContentReadsFirstChoiceElseFallback(t *testing.T) {
	title := pptxtest.PH{Type: "title"}
	d := pptxtest.New()
	d.AddSlide("titleOnly").Add(pptxtest.AlternateContent(
		pptxtest.Placeholder(title, pptxtest.P("from choice")),
		pptxtest.Placeholder(title, pptxtest.P("from fallback"))))
	d.AddSlide("titleOnly").Add(pptxtest.AlternateContent(
		nil,
		pptxtest.Placeholder(title, pptxtest.P("only a fallback"))))

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	for i, want := range []string{"from choice", "only a fallback"} {
		s := p.Slides[i]
		if len(s.Shapes) != 1 {
			t.Errorf("slide %d has %d shapes, want 1: %+v", i+1, len(s.Shapes), s.Shapes)
			continue
		}
		if got := titleText(t, s); got != want {
			t.Errorf("slide %d title = %q, want %q", i+1, got, want)
		}
	}
}

// runsOf returns the runs of each paragraph of the first shape of the given kind.
func runsOf(t *testing.T, s pptx.Slide, kind pptx.ShapeKind) [][]pptx.Run {
	t.Helper()
	for _, sh := range s.Shapes {
		if sh.Kind == kind {
			var out [][]pptx.Run
			for _, p := range sh.Paragraphs {
				out = append(out, p.Runs)
			}
			return out
		}
	}
	t.Fatalf("slide has no shape of kind %v: %+v", kind, s.Shapes)
	return nil
}

func TestFixtureBTextRuns(t *testing.T) {
	p, err := pptx.Open("testdata/fixture-b-bullets.pptx")
	if err != nil {
		t.Fatal(err)
	}
	s := p.Slides[0]

	// slide1.xml: <a:t>Roadmap &amp; Risks</a:t>
	if got, want := titleText(t, s), "Roadmap & Risks"; got != want {
		t.Errorf("title = %q, want %q", got, want)
	}

	// The content placeholder of slide1.xml, paragraph by paragraph.
	want := [][]pptx.Run{
		{{Text: "Plan", Bold: true}, {Text: " the "}, {Text: "work", Italic: true}},
		{{Text: "Design: "}, {Text: "the spec", Link: "https://example.com/spec?a=1&b=2"}},
		{{Text: "line one"}, {Break: true}, {Text: "line two"}},
		{{Text: "snake_case_name and 2*3*4 and [x] and <b> and a==b"}},
		{{Text: "Ship", Bold: true}, {Text: "ping", Bold: true}, {Text: " "}, {Text: "faster ", Bold: true}, {Text: "now"}},
		{{Text: "see "}, {Text: "next slide"}}, // a jump to slide 2: no URL
	}
	if got := runsOf(t, s, pptx.ShapeObject); !reflect.DeepEqual(got, want) {
		t.Errorf("content runs = %+v\nwant          %+v", got, want)
	}
}
