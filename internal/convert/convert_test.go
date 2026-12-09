package convert_test

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"reflect"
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

// lvl is a paragraph at list level n.
func lvl(n int, text string) pptxtest.Paragraph {
	p := pptxtest.P(text)
	p.Level = n
	return p
}

func TestBulletsNestByLevelAndASkippedLevelIsClamped(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("obj").Title("Nesting").Placeholder(pptxtest.PH{Idx: 1},
		lvl(0, "a"), lvl(1, "b"), lvl(2, "c"), lvl(2, "d"), lvl(0, "e"), lvl(2, "f skips a level"), lvl(1, "g"))

	got := convertDeck(t, d, convert.Options{}).Markdown

	want := `Nesting
===

* a
  * b
    * c
    * d
* e
  * f skips a level
  * g
`
	if got != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
	}
}

// numbered is a paragraph with an automatic number.
func numbered(level int, typ string, startAt int, text string) pptxtest.Paragraph {
	p := lvl(level, text)
	p.PPr = pptxtest.BuAutoNum(typ, startAt)
	return p
}

func TestNumberedItemsContinueAcrossNestedItemsAndRestartAtStartAt(t *testing.T) {
	plain := pptxtest.P("Unnumbered remark")
	plain.PPr = pptxtest.BuNone
	dash := pptxtest.P("Explicit dash bullet")
	dash.PPr = pptxtest.BuChar("–")

	d := pptxtest.New()
	d.AddSlide("obj").Title("Steps").Placeholder(pptxtest.PH{Idx: 1},
		numbered(0, "arabicPeriod", 0, "First"),
		numbered(0, "arabicPeriod", 0, "Second"),
		numbered(1, "alphaLcParenR", 0, "Sub a"),
		numbered(1, "alphaLcParenR", 0, "Sub b"),
		numbered(0, "arabicPeriod", 0, "Third (continues)"),
		numbered(1, "alphaLcParenR", 0, "Sub c restarts at one"),
		plain,
		numbered(0, "arabicPeriod", 5, "Restarted at five"),
		numbered(0, "arabicPeriod", 5, "Six"),
		dash)

	got := convertDeck(t, d, convert.Options{}).Markdown

	want := `Steps
===

1. First
2. Second
   1. Sub a
   2. Sub b
3. Third (continues)
   1. Sub c restarts at one

Unnumbered remark

5. Restarted at five
6. Six

* Explicit dash bullet
`
	if got != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
	}
}

func TestANewStartAtRestartsTheNumberingEvenWithoutAParagraphBetween(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("obj").Title("Two lists").Placeholder(pptxtest.PH{Idx: 1},
		numbered(0, "arabicPeriod", 0, "a"), numbered(0, "arabicPeriod", 0, "b"),
		numbered(0, "arabicPeriod", 7, "c"), numbered(0, "arabicPeriod", 7, "d"))

	got := convertDeck(t, d, convert.Options{}).Markdown

	want := "Two lists\n===\n\n1. a\n2. b\n7. c\n8. d\n"
	if got != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
	}
}

func TestInlineFormattingMarkersHugTheirTextAndMergeAdjacentRuns(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("obj").Title("Marks").Placeholder(pptxtest.PH{Idx: 1},
		pptxtest.Runs(pptxtest.Run{Text: "Plan", Bold: true}, pptxtest.Run{Text: " the "}, pptxtest.Run{Text: "work", Italic: true}),
		pptxtest.Runs(pptxtest.Run{Text: "Ship", Bold: true}, pptxtest.Run{Text: "ping", Bold: true}, pptxtest.Run{Text: " "},
			pptxtest.Run{Text: "faster ", Bold: true}, pptxtest.Run{Text: "now"}),
		pptxtest.Runs(pptxtest.Run{Text: "old", Strike: true}, pptxtest.Run{Text: " "}, pptxtest.Run{Text: "both", Bold: true, Italic: true}),
		pptxtest.Runs(pptxtest.Run{Text: "  ", Bold: true}, pptxtest.Run{Text: "spaces only are not bold"}),
		pptxtest.Runs(pptxtest.Run{Text: "a*b", Bold: true}, pptxtest.Run{Text: " c*d"}))

	got := convertDeck(t, d, convert.Options{}).Markdown

	want := `Marks
===

* **Plan** the *work*
* **Shipping** **faster** now
* ~~old~~ ***both***
* spaces only are not bold
* **a&#42;b** c&#42;d
`
	if got != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
	}
}

func TestTrailingWhitespaceIsNotCarriedIntoTheDeck(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("obj").Title("Edges").Placeholder(pptxtest.PH{Idx: 1},
		pptxtest.P("ends in spaces   "),
		pptxtest.Runs(pptxtest.Run{Text: "bold at the end ", Bold: true}, pptxtest.Run{Text: "  "}))

	got := convertDeck(t, d, convert.Options{}).Markdown

	want := "Edges\n===\n\n* ends in spaces\n* **bold at the end**\n"
	if got != want {
		t.Errorf("markdown:\n%q\nwant:\n%q", got, want)
	}
}

func TestExternalLinksBecomeMarkdownLinksAndInternalLinksArePlainText(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("obj").Title("Links").Placeholder(pptxtest.PH{Idx: 1},
		pptxtest.Runs(pptxtest.Run{Text: "Design: "}, pptxtest.Run{Text: "the spec", Link: "https://example.com/spec?a=1&b=2"}),
		pptxtest.Runs(pptxtest.Run{Text: "the ", Link: "https://x.com/a b(c)"}, pptxtest.Run{Text: "docs", Link: "https://x.com/a b(c)", Bold: true}, pptxtest.Run{Text: " ok"}),
		pptxtest.Runs(pptxtest.Run{Text: "see "}, pptxtest.Run{Text: "next slide", LinkSlide: 2}),
		pptxtest.Runs(pptxtest.Run{Text: " edge ", Link: "https://x.com"}, pptxtest.Run{Text: "[x]"}))
	d.AddSlide("titleOnly").Title("Next")

	got := convertDeck(t, d, convert.Options{}).Markdown

	want := `Links
===

* Design: [the spec](https://example.com/spec?a=1&b=2)
* [the **docs**](https://x.com/a%20b%28c%29) ok
* see next slide
* [edge](https://x.com) &#91;x&#93;

<!-- end_slide -->

Next
===
`
	if got != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
	}
}

func TestTwoBodiesInATwoContentLayoutBecomeColumns(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("twoObj").Title("Pros and Cons").
		Placeholder(pptxtest.PH{Sz: "half", Idx: 1}, pptxtest.P("Left A"), lvl(1, "Left deep")).
		Placeholder(pptxtest.PH{Sz: "half", Idx: 2}, pptxtest.P("Right A"), pptxtest.P("Right B")).
		Add(pptxtest.TextBox(pptxtest.Frame{X: 914400, Y: 5000000, W: 4572000, H: 400000}, pptxtest.P("Source: finance")))
	d.AddSlide("twoObj").Title("Columns last").
		Placeholder(pptxtest.PH{Sz: "half", Idx: 1}, pptxtest.P("L")).
		Placeholder(pptxtest.PH{Sz: "half", Idx: 2}, pptxtest.P("R"))

	got := convertDeck(t, d, convert.Options{}).Markdown

	want := `Pros and Cons
===

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->

* Left A
  * Left deep

<!-- column: 1 -->

* Right A
* Right B

<!-- reset_layout -->

Source: finance

<!-- end_slide -->

Columns last
===

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->

* L

<!-- column: 1 -->

* R
`
	if got != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
	}
}

func TestAComparisonLayoutPutsEachHeadingWithItsContent(t *testing.T) {
	heading := func(text string) pptxtest.Paragraph {
		p := pptxtest.P(text)
		p.PPr = pptxtest.BuNone
		return p
	}
	item := func(text string) pptxtest.Paragraph {
		p := pptxtest.P(text)
		p.PPr = pptxtest.BuChar("•")
		return p
	}
	d := pptxtest.New()
	d.AddSlide("twoTxTwoObj").Title("Old vs new").
		Placeholder(pptxtest.PH{Type: "body", Idx: 1}, heading("Old")).
		Placeholder(pptxtest.PH{Sz: "half", Idx: 2}, item("slow")).
		Placeholder(pptxtest.PH{Type: "body", Idx: 3}, heading("New")).
		Placeholder(pptxtest.PH{Sz: "half", Idx: 4}, item("fast"))

	got := convertDeck(t, d, convert.Options{}).Markdown

	want := `Old vs new
===

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->

Old

* slow

<!-- column: 1 -->

New

* fast
`
	if got != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
	}
}

func TestHiddenSlidesAreSkippedWithTheirNotes(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Title("One")
	d.AddSlide("titleOnly").Title("Backup").Hide().Notes(pptxtest.P("backup notes"))
	d.AddSlide("titleOnly").Title("Three").Notes(pptxtest.P("notes three"))

	res := convertDeck(t, d, convert.Options{})

	want := "One\n===\n\n<!-- end_slide -->\n\nThree\n===\n\n<!-- speaker_note:\nnotes three\n-->\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if res.Slides != 2 || res.Notes != 1 {
		t.Errorf("Slides = %d, Notes = %d, want 2 and 1", res.Slides, res.Notes)
	}
	// Sources maps each slide of the deck to its position in the .pptx, so that a
	// caller can report a problem in the deck by the number the user sees in PowerPoint.
	if want := []int{1, 3}; !reflect.DeepEqual(res.Sources, want) {
		t.Errorf("Sources = %v, want %v", res.Sources, want)
	}
	// The warning names the slide's position in the .pptx, which the skip shifts.
	if len(res.Warnings) != 1 || !strings.HasPrefix(res.Warnings[0], "slide 2: ") || !strings.Contains(res.Warnings[0], "hidden") {
		t.Errorf("warnings = %q, want one 'slide 2: ... hidden ...'", res.Warnings)
	}
}

func TestFootersAreIgnoredAndASlideWithOnlyNotesIsKept(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Title("With footers").
		Placeholder(pptxtest.PH{Type: "dt", Idx: 10}, pptxtest.P("1/1/2024")).
		Placeholder(pptxtest.PH{Type: "ftr", Idx: 11}, pptxtest.P("Confidential")).
		Placeholder(pptxtest.PH{Type: "sldNum", Idx: 12}, pptxtest.P("1"))
	d.AddSlide("titleOnly").Notes(pptxtest.P("only notes"))

	res := convertDeck(t, d, convert.Options{})

	want := "With footers\n===\n\n<!-- end_slide -->\n\n<!-- speaker_note:\nonly notes\n-->\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if res.Slides != 2 || res.Notes != 1 {
		t.Errorf("Slides = %d, Notes = %d, want 2 and 1", res.Slides, res.Notes)
	}
}

func TestChartsSmartArtAndObjectsAreSkippedWithAWarning(t *testing.T) {
	frame := pptxtest.Frame{X: 914400, Y: 914400, W: 4572000, H: 2743200}
	d := pptxtest.New()
	d.AddSlide("titleOnly").Title("Figures").Add(
		pptxtest.GraphicFrame(frame, pptxtest.ChartURI),
		pptxtest.GraphicFrame(frame, pptxtest.DiagramURI),
		pptxtest.TextBox(frame, pptxtest.P("kept")))

	res := convertDeck(t, d, convert.Options{})

	if want := "Figures\n===\n\nkept\n"; res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 2 || !strings.Contains(res.Warnings[0], "chart") || !strings.Contains(res.Warnings[1], "SmartArt") ||
		!strings.HasPrefix(res.Warnings[0], "slide 1: ") {
		t.Errorf("warnings = %q, want 'slide 1: ... chart ...' then '... SmartArt ...'", res.Warnings)
	}
}

func TestTablesBecomePipeTablesWithTheFirstRowAsHeader(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Title("Results").Add(pptxtest.Table(pptxtest.Frame{X: 914400, Y: 914400, W: 6000000, H: 1828800},
		pptxtest.Row("Region", "Q2", "Q3"),
		pptxtest.Row("EMEA", "10", "12"),
		[]pptxtest.Cell{
			{Paragraphs: []pptxtest.Paragraph{pptxtest.P("APAC | ANZ")}},
			{Paragraphs: []pptxtest.Paragraph{pptxtest.P("multi"), pptxtest.P("line")}},
			{HMerge: true},
		},
		[]pptxtest.Cell{
			{Paragraphs: []pptxtest.Paragraph{pptxtest.Runs(pptxtest.Run{Text: "site", Link: "https://x.com"})}},
			{Paragraphs: []pptxtest.Paragraph{pptxtest.Runs(pptxtest.Run{Text: "bold", Bold: true})}},
		}))

	got := convertDeck(t, d, convert.Options{}).Markdown

	want := `Results
===

| Region | Q2 | Q3 |
|---|---|---|
| EMEA | 10 | 12 |
| APAC &#124; ANZ | multi line |  |
| site | **bold** |  |
`
	if got != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", got, want)
	}
}

// pngBytes is a valid PNG; seed varies the pixel so two images differ.
func pngBytes(seed uint8) []byte {
	img := image.NewGray(image.Rect(0, 0, 1, 1))
	img.Pix[0] = seed
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		panic(err)
	}
	return b.Bytes()
}

// emfBytes is enough of an EMF header to be recognised as one.
func emfBytes() []byte {
	b := make([]byte, 88)
	b[0] = 1
	copy(b[40:], " EMF")
	return b
}

func TestPicturesAreWrittenOnceAndSizedByTheirFrame(t *testing.T) {
	logo, other, emf := pngBytes(1), pngBytes(2), emfBytes()
	d := pptxtest.New()
	mEMF, mLogo, mOther := d.Media("diagram.emf", emf), d.Media("logo.png", logo), d.Media("other.png", other)
	d.AddSlide("obj").Title("Architecture").
		Placeholder(pptxtest.PH{Idx: 1}, pptxtest.P("")). // an empty placeholder is not text
		Add(
			pptxtest.PicturePlaceholder(pptxtest.PH{Idx: 2}, "Architecture diagram: A -> B", mEMF),
			pptxtest.Picture(pptxtest.Frame{X: 0, Y: 0, W: 1500000, H: 1000000}, "Company logo", mLogo),
			pptxtest.Picture(pptxtest.Frame{X: 0, Y: 0, W: 1500000, H: 1000000}, "", mOther))
	d.AddSlide("titleOnly").Title("Icons").Add(
		pptxtest.Picture(pptxtest.Frame{X: 0, Y: 0, W: 600000, H: 600000}, "Icon", mLogo),
		pptxtest.Picture(pptxtest.Frame{X: 0, Y: 0, W: 12192000, H: 6858000}, "Wide", mOther))

	res := convertDeck(t, d, convert.Options{AssetsDir: "deck_assets"})

	want := `Architecture
===

![](deck_assets/image01.emf)

![image:width:12%](deck_assets/image02.png)

![image:width:12%](deck_assets/image03.png)

<!-- end_slide -->

Icons
===

![image:width:10%](deck_assets/image02.png)

![image:width:100%](deck_assets/image03.png)
`
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	wantAssets := []convert.Asset{{Name: "image01.emf", Data: emf}, {Name: "image02.png", Data: logo}, {Name: "image03.png", Data: other}}
	if !reflect.DeepEqual(res.Assets, wantAssets) {
		t.Errorf("assets = %v, want %v", names(res.Assets), names(wantAssets))
	}
	if len(res.Warnings) != 1 || !strings.HasPrefix(res.Warnings[0], "slide 1: ") || !strings.Contains(res.Warnings[0], "image01.emf") {
		t.Errorf("warnings = %q, want one 'slide 1: ... image01.emf ...'", res.Warnings)
	}
}

func names(as []convert.Asset) []string {
	var out []string
	for _, a := range as {
		out = append(out, a.Name)
	}
	return out
}

func TestAnImageOfUnknownFormatIsKeptAsABinFile(t *testing.T) {
	d := pptxtest.New()
	m := d.Media("scan.dat", []byte("not any image format we know"))
	d.AddSlide("titleOnly").Title("Scan").Add(pptxtest.Picture(pptxtest.Frame{X: 0, Y: 0, W: 6096000, H: 3000000}, "A scan", m))

	res := convertDeck(t, d, convert.Options{AssetsDir: "d_assets"})

	if want := "Scan\n===\n\n![image:width:50%](d_assets/image01.bin)\n"; res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Assets) != 1 || res.Assets[0].Name != "image01.bin" {
		t.Errorf("assets = %v, want image01.bin", names(res.Assets))
	}
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "image01.bin") {
		t.Errorf("warnings = %q, want one naming image01.bin", res.Warnings)
	}
}

// PowerPoint writes an empty notes body when the notes pane was opened and left
// blank. It is not a note: nothing is written for it and it is not counted.
func TestAnEmptyNotesBodyIsNotANote(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Title("Blank notes").Notes(pptxtest.P(""))
	d.AddSlide("titleOnly").Title("Spaces only").Notes(pptxtest.P("   "), pptxtest.P(""))
	d.AddSlide("titleOnly").Title("Real notes").Notes(pptxtest.P("said"))

	res := convertDeck(t, d, convert.Options{})

	want := "Blank notes\n===\n\n<!-- end_slide -->\n\nSpaces only\n===\n\n<!-- end_slide -->\n\nReal notes\n===\n\n<!-- speaker_note:\nsaid\n-->\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if res.Notes != 1 {
		t.Errorf("Notes = %d, want 1", res.Notes)
	}
	if err := convert.Verify(res.Markdown, res.Slides, res.Notes); err != nil {
		t.Errorf("Verify: %v", err)
	}
}

func TestAPresentationWithNoSlidesLeftIsAnError(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Title("Only slide").Hide()
	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	_, err = convert.Deck(p, convert.Options{})

	if err == nil || err.Error() != "no slides to convert" {
		t.Errorf("error = %v, want \"no slides to convert\"", err)
	}
}

// PowerPoint's title layout always has a subtitle placeholder, usually empty.
func TestAnEmptySubtitlePlaceholderWritesNothing(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("title").
		Placeholder(pptxtest.PH{Type: "ctrTitle"}, pptxtest.P("Hello")).
		Placeholder(pptxtest.PH{Type: "subTitle", Idx: 1}, pptxtest.P(""))

	res := convertDeck(t, d, convert.Options{})

	if want := "<!-- jump_to_middle -->\n\nHello\n===\n"; res.Markdown != want {
		t.Errorf("markdown:\n%q\nwant:\n%q", res.Markdown, want)
	}
}

func TestSubtitleParagraphsKeepTheirFormattingAndLinks(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("title").
		Placeholder(pptxtest.PH{Type: "ctrTitle"}, pptxtest.P("Hello")).
		Placeholder(pptxtest.PH{Type: "subTitle", Idx: 1}, pptxtest.P("Line one"),
			pptxtest.Runs(pptxtest.Run{Text: "Line "}, pptxtest.Run{Text: "two", Bold: true}, pptxtest.Run{Text: " "},
				pptxtest.Run{Text: "site", Link: "https://x.com"}))

	res := convertDeck(t, d, convert.Options{})

	want := "<!-- jump_to_middle -->\n\nHello\n===\n\nLine one\n\nLine **two** [site](https://x.com)\n"
	if res.Markdown != want {
		t.Errorf("markdown:\n%q\nwant:\n%q", res.Markdown, want)
	}
}

// Modern PowerPoint decks are full of SVG icons that tuipresent cannot draw.
// One warning per slide and format says so; the tiny ones are kept in the assets
// but not placed, since a labelled box for each would bury the slide.
func TestSmallUndrawableIconsAreSavedNotPlacedAndWarnedOncePerSlide(t *testing.T) {
	svg := func(n int) []byte {
		return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="1"/>`, n))
	}
	emf, icon := emfBytes(), pngBytes(7)
	small := pptxtest.Frame{X: 914400, Y: 914400, W: 419100, H: 342900} // 33 x 27 pt on a 960 x 540 pt slide
	d := pptxtest.New()
	s1, s2, s3 := d.Media("a.svg", svg(1)), d.Media("b.svg", svg(2)), d.Media("c.svg", svg(3))
	mEMF, mPNG := d.Media("diagram.emf", emf), d.Media("icon.png", icon)
	d.AddSlide("titleOnly").Title("Icons").Add(
		pptxtest.PictureWithSVG(small, "", nil, s1),
		pptxtest.PictureWithSVG(small, "", nil, s2),
		pptxtest.PictureWithSVG(small, "", nil, s3),
		pptxtest.PictureWithSVG(small, "", nil, s1), // the same icon twice on one slide counts once
		pptxtest.Picture(small, "", mPNG),
		pptxtest.Picture(pptxtest.Frame{X: 914400, Y: 914400, W: 6096000, H: 3000000}, "", mEMF))
	d.AddSlide("titleOnly").Title("Again").Add(pptxtest.PictureWithSVG(small, "", nil, s1)) // the same icon on another slide

	res := convertDeck(t, d, convert.Options{AssetsDir: "d_assets"})

	want := `Icons
===

![image:width:10%](d_assets/image04.png)

![image:width:50%](d_assets/image05.emf)

<!-- end_slide -->

Again
===
`
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if got, want := strings.Join(names(res.Assets), ","), "image01.svg,image02.svg,image03.svg,image04.png,image05.emf"; got != want {
		t.Errorf("assets = %s, want %s", got, want)
	}
	if len(res.Warnings) != 3 {
		t.Fatalf("warnings = %q, want one for SVG and one for EMF on slide 1, and one for SVG on slide 2", res.Warnings)
	}
	svg1, emf1, svg2 := res.Warnings[0], res.Warnings[1], res.Warnings[2]
	if !strings.HasPrefix(svg1, "slide 1: ") || !strings.Contains(svg1, "3 images") || !strings.Contains(svg1, "SVG") ||
		!strings.Contains(svg1, "image01.svg") || !strings.Contains(svg1, "not placed") {
		t.Errorf("SVG warning = %q, want 'slide 1: 3 images ... SVG ... image01.svg ... not placed'", svg1)
	}
	if !strings.HasPrefix(emf1, "slide 1: ") || !strings.Contains(emf1, "image05.emf") || !strings.Contains(emf1, "EMF") || strings.Contains(emf1, "not placed") {
		t.Errorf("EMF warning = %q, want 'slide 1: image05.emf is EMF ... labelled box', and not 'not placed'", emf1)
	}
	if !strings.HasPrefix(svg2, "slide 2: ") || !strings.Contains(svg2, "image01.svg") {
		t.Errorf("slide 2 warning = %q, want 'slide 2: ... image01.svg ...'", svg2)
	}
}

func TestAManyIconsWarningNamesThreeAndCountsTheRest(t *testing.T) {
	small := pptxtest.Frame{X: 914400, Y: 914400, W: 419100, H: 342900}
	d := pptxtest.New()
	slide := d.AddSlide("titleOnly").Title("Many")
	for i := 1; i <= 5; i++ {
		m := d.Media(fmt.Sprintf("i%d.svg", i), []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="1"/>`, i)))
		slide.Add(pptxtest.PictureWithSVG(small, "", nil, m))
	}

	res := convertDeck(t, d, convert.Options{AssetsDir: "d_assets"})

	if len(res.Warnings) != 1 {
		t.Fatalf("warnings = %q, want one", res.Warnings)
	}
	w := res.Warnings[0]
	if !strings.Contains(w, "5 images") || !strings.Contains(w, "image01.svg, image02.svg, image03.svg and 2 more") || !strings.Contains(w, "5 small ones") {
		t.Errorf("warning = %q, want '5 images ... image01.svg, image02.svg, image03.svg and 2 more ... 5 small ones ...'", w)
	}
}

// A picture is an icon only if it is small both ways: a tall narrow one is a
// drawing, and is placed.
func TestATallNarrowUndrawablePictureIsNotAnIcon(t *testing.T) {
	d := pptxtest.New()
	m := d.Media("rule.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="9"/>`))
	d.AddSlide("titleOnly").Title("Tall").Add(pptxtest.PictureWithSVG(pptxtest.Frame{X: 914400, Y: 914400, W: 254000, H: 3810000}, "", nil, m)) // 20 x 300 pt

	res := convertDeck(t, d, convert.Options{AssetsDir: "d_assets"})

	if want := "Tall\n===\n\n![image:width:10%](d_assets/image01.svg)\n"; res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
}

func TestTheIconWarningCountsSmallAndLargeSeparatelyAndAgrees(t *testing.T) {
	svg := func(n int) []byte {
		return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="1"/>`, n))
	}
	small := pptxtest.Frame{X: 914400, Y: 914400, W: 419100, H: 342900}
	banner := pptxtest.Frame{X: 914400, Y: 914400, W: 6984295, H: 576290} // 550 x 45 pt
	d := pptxtest.New()
	d.AddSlide("titleOnly").Title("Mix").Add(
		pptxtest.PictureWithSVG(small, "", nil, d.Media("a.svg", svg(1))),
		pptxtest.PictureWithSVG(small, "", nil, d.Media("b.svg", svg(2))),
		pptxtest.PictureWithSVG(banner, "", nil, d.Media("c.svg", svg(3))),
		pptxtest.PictureWithSVG(banner, "", nil, d.Media("d.svg", svg(4))))

	res := convertDeck(t, d, convert.Options{AssetsDir: "d_assets"})

	if len(res.Warnings) != 1 {
		t.Fatalf("warnings = %q, want one", res.Warnings)
	}
	w := res.Warnings[0]
	if !strings.Contains(w, "4 images") || !strings.Contains(w, "2 small ones are saved but not placed in the deck") || !strings.Contains(w, "2 are shown as labelled boxes") {
		t.Errorf("warning = %q, want '4 images ... 2 small ones ... 2 are shown as labelled boxes'", w)
	}
}

func TestOneLargeSVGAmongIconsIsShownAsABoxInTheSingular(t *testing.T) {
	svg := func(n int) []byte {
		return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="1"/>`, n))
	}
	small := pptxtest.Frame{X: 914400, Y: 914400, W: 419100, H: 342900}
	banner := pptxtest.Frame{X: 914400, Y: 914400, W: 6984295, H: 576290}
	d := pptxtest.New()
	d.AddSlide("titleOnly").Title("Mix").Add(
		pptxtest.PictureWithSVG(small, "", nil, d.Media("a.svg", svg(1))),
		pptxtest.PictureWithSVG(small, "", nil, d.Media("b.svg", svg(2))),
		pptxtest.PictureWithSVG(banner, "", nil, d.Media("c.svg", svg(3))))

	res := convertDeck(t, d, convert.Options{AssetsDir: "d_assets"})

	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "1 is shown as a labelled box") {
		t.Errorf("warnings = %q, want one saying '1 is shown as a labelled box'", res.Warnings)
	}
}
