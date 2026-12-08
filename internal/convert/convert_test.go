package convert_test

import (
	"strings"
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

func TestTitleSlideIsCenteredAndItsSubtitleIsADirective(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("title").
		Placeholder(pptxtest.PH{Type: "ctrTitle"}, pptxtest.P("Quarterly Review")).
		Placeholder(pptxtest.PH{Type: "subTitle", Idx: 1}, pptxtest.P("Engineering · Q3"))

	got := convertDeck(t, d, convert.Options{}).Markdown

	want := "<!-- jump_to_middle -->\n\nQuarterly Review\n===\n\n<!-- subtitle: Engineering · Q3 -->\n"
	if got != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
	}
}

func TestSubtitlesThatDoNotFitOnALineAreParagraphs(t *testing.T) {
	long := "A field guide for everyone who thought this train already left without them"
	if len([]rune(long)) <= 72 {
		t.Fatal("test text must be longer than 72 cells")
	}
	cases := []struct {
		name  string
		paras []pptxtest.Paragraph
		want  string
	}{
		{"too wide", []pptxtest.Paragraph{pptxtest.P(long)}, long + "\n"},
		{"several paragraphs", []pptxtest.Paragraph{pptxtest.P("Engineering"), pptxtest.P("Jane Doe")}, "Engineering\n\nJane Doe\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := pptxtest.New()
			d.AddSlide("title").
				Placeholder(pptxtest.PH{Type: "ctrTitle"}, pptxtest.P("Hello")).
				Placeholder(pptxtest.PH{Type: "subTitle", Idx: 1}, c.paras...)

			got := convertDeck(t, d, convert.Options{}).Markdown

			want := "<!-- jump_to_middle -->\n\nHello\n===\n\n" + c.want
			if got != want {
				t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestTextWithoutABulletIsAParagraph(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("secHead").Title("Part One").
		Placeholder(pptxtest.PH{Type: "body", Idx: 1, Sz: "quarter"}, pptxtest.P("Where we are today"))

	got := convertDeck(t, d, convert.Options{}).Markdown

	want := "<!-- jump_to_middle -->\n\nPart One\n===\n\nWhere we are today\n"
	if got != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
	}
}

func TestATitleTooWideForALineBecomesABoldParagraph(t *testing.T) {
	fits := strings.Repeat("a", 72)
	wide := strings.Repeat("a", 73)
	d := pptxtest.New()
	d.AddSlide("titleOnly").Title(fits)
	d.AddSlide("titleOnly").Title(wide)

	res := convertDeck(t, d, convert.Options{})

	want := fits + "\n===\n\n<!-- end_slide -->\n\n**" + wide + "**\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 1 || !strings.HasPrefix(res.Warnings[0], "slide 2: ") || !strings.Contains(res.Warnings[0], "title") {
		t.Errorf("warnings = %q, want one 'slide 2: ... title ...'", res.Warnings)
	}
}

func TestAnEmptyTitleWarnsAndNoTextIsPromoted(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("obj").Title("").Placeholder(pptxtest.PH{Idx: 1}, pptxtest.P("Orphaned content"))

	res := convertDeck(t, d, convert.Options{})

	if want := "* Orphaned content\n"; res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 1 || !strings.HasPrefix(res.Warnings[0], "slide 1: ") || !strings.Contains(res.Warnings[0], "empty title") {
		t.Errorf("warnings = %q, want one 'slide 1: empty title ...'", res.Warnings)
	}
}

func TestThemeOptionIsTheOnlyFrontMatter(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Title("Hello")

	cases := []struct{ theme, want string }{
		{"", "Hello\n===\n"},
		{"nord", "---\ntheme: nord\n---\n\nHello\n===\n"},
		{"my theme: dark.yaml", "---\ntheme: 'my theme: dark.yaml'\n---\n\nHello\n===\n"},
	}
	for _, c := range cases {
		if got := convertDeck(t, d, convert.Options{Theme: c.theme}).Markdown; got != c.want {
			t.Errorf("theme %q: markdown:\n%s\nwant:\n%s", c.theme, got, c.want)
		}
	}
}
