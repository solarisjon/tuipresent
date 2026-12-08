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

// notesOf returns the text of each notes paragraph, run texts joined.
func notesOf(s pptx.Slide) []string {
	var out []string
	for _, p := range s.Notes {
		var text string
		for _, r := range p.Runs {
			text += r.Text
		}
		out = append(out, text)
	}
	return out
}

func TestNotesComeFromTheSlidesOwnRelationshipsAndOnlyTheBodyPlaceholder(t *testing.T) {
	d := pptxtest.New()
	// slide1.xml owns notesSlide2.xml and slide2.xml owns notesSlide1.xml: guessing
	// notesSlide<N> for slide<N> attaches the wrong notes. Every notes slide also
	// has a slide number placeholder holding a slidenum field.
	d.AddSlide("titleOnly").Title("One").File(1).Notes(pptxtest.P("note for one"), pptxtest.P("second paragraph")).NotesFile(2)
	d.AddSlide("titleOnly").Title("Two").File(2).Notes(pptxtest.P("note for two")).NotesFile(1)
	d.AddSlide("titleOnly").Title("Three").File(3)

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	want := [][]string{{"note for one", "second paragraph"}, {"note for two"}, nil}
	for i, w := range want {
		if got := notesOf(p.Slides[i]); !reflect.DeepEqual(got, w) {
			t.Errorf("slide %d notes = %q, want %q", i+1, got, w)
		}
	}
}

func TestHiddenSlidesAreIncludedAndFlagged(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Title("Shown")
	d.AddSlide("titleOnly").Title("Backup").Hide()

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	if len(p.Slides) != 2 {
		t.Fatalf("got %d slides, want 2 (hidden slides are kept)", len(p.Slides))
	}
	if p.Slides[0].Hidden || !p.Slides[1].Hidden {
		t.Errorf("Hidden = %v, %v; want false, true", p.Slides[0].Hidden, p.Slides[1].Hidden)
	}
}

// The committed fixtures were written by a different generator (testdata/gen),
// so they check the reader against files it did not see being built. Expected
// values are read off the fixtures' XML.
func TestFixtureCNotesTitlesAndHiddenSlide(t *testing.T) {
	p, err := pptx.Open("testdata/fixture-c-mixed.pptx")
	if err != nil {
		t.Fatal(err)
	}
	// sldIdLst order: slide4, slide2, slide7, slide1, slide3 (files are shuffled).
	// Their notes are notesSlide7, 3, 1, 5, none.
	wantTitles := []string{"Results", "Architecture", "Backup slide", "", "Wrap up"}
	wantNotes := [][]string{{"Table notes."}, {"Diagram notes."}, {"Hidden slide notes."}, {"Empty-title slide notes."}, nil}
	wantHidden := []bool{false, false, true, false, false}
	if len(p.Slides) != 5 {
		t.Fatalf("got %d slides, want 5", len(p.Slides))
	}
	for i, s := range p.Slides {
		if got := titleText(t, s); got != wantTitles[i] {
			t.Errorf("slide %d title = %q, want %q", i+1, got, wantTitles[i])
		}
		if got := notesOf(s); !reflect.DeepEqual(got, wantNotes[i]) {
			t.Errorf("slide %d notes = %q, want %q", i+1, got, wantNotes[i])
		}
		if s.Hidden != wantHidden[i] {
			t.Errorf("slide %d Hidden = %v, want %v", i+1, s.Hidden, wantHidden[i])
		}
	}
}

func TestFixtureANotesKeepEveryParagraphAndFixtureBKeepsAnEmptyOne(t *testing.T) {
	a, err := pptx.Open("testdata/fixture-a-title.pptx")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := notesOf(a.Slides[0]), []string{"Welcome everyone.", "Start with the headline number."}; !reflect.DeepEqual(got, want) {
		t.Errorf("fixture A slide 1 notes = %q, want %q", got, want)
	}
	if got := notesOf(a.Slides[1]); got != nil {
		t.Errorf("fixture A slide 2 notes = %q, want none", got)
	}

	b, err := pptx.Open("testdata/fixture-b-bullets.pptx")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Mention the --> arrow literally.", "", "Second paragraph of notes."}
	if got := notesOf(b.Slides[0]); !reflect.DeepEqual(got, want) {
		t.Errorf("fixture B slide 1 notes = %q, want %q", got, want)
	}
}

type listItem struct {
	level  int
	bullet pptx.Bullet
}

func listOf(t *testing.T, s pptx.Slide, kind pptx.ShapeKind) []listItem {
	t.Helper()
	for _, sh := range s.Shapes {
		if sh.Kind == kind {
			var out []listItem
			for _, p := range sh.Paragraphs {
				out = append(out, listItem{p.Level, p.Bullet})
			}
			return out
		}
	}
	t.Fatalf("slide has no shape of kind %v", kind)
	return nil
}

// Fixture B slide 2 ("Steps"): each paragraph says its own list level (lvl)
// and bullet (buAutoNum with or without startAt, buNone, buChar).
func TestFixtureBLevelsAndOwnBullets(t *testing.T) {
	p, err := pptx.Open("testdata/fixture-b-bullets.pptx")
	if err != nil {
		t.Fatal(err)
	}
	num := func(start int) pptx.Bullet { return pptx.Bullet{Kind: pptx.BulletAutoNum, StartAt: start} }
	want := []listItem{
		{0, num(1)},                             // First
		{0, num(1)},                             // Second
		{1, num(1)},                             // Sub a (alphaLcParenR)
		{1, num(1)},                             // Sub b
		{0, num(1)},                             // Third (continues)
		{0, pptx.Bullet{}},                      // Unnumbered remark (buNone)
		{0, num(5)},                             // Restarted at five (startAt="5")
		{0, num(5)},                             // Six
		{0, pptx.Bullet{Kind: pptx.BulletChar}}, // Explicit dash bullet (buChar)
	}
	if got := listOf(t, p.Slides[1], pptx.ShapeObject); !reflect.DeepEqual(got, want) {
		t.Errorf("list = %+v\nwant  %+v", got, want)
	}
}

// Fixture B slide 1: none of the content placeholder's paragraphs says anything
// about bullets. slideMaster1.xml's bodyStyle gives every level buChar.
func TestFixtureBInheritsBulletsFromTheMaster(t *testing.T) {
	p, err := pptx.Open("testdata/fixture-b-bullets.pptx")
	if err != nil {
		t.Fatal(err)
	}
	char := pptx.Bullet{Kind: pptx.BulletChar}
	want := []listItem{{0, char}, {1, char}, {2, char}, {2, char}, {0, char}, {1, char}}
	if got := listOf(t, p.Slides[0], pptx.ShapeObject); !reflect.DeepEqual(got, want) {
		t.Errorf("list = %+v\nwant  %+v", got, want)
	}
}

// Fixture A: slideMaster1.xml gives every level a bullet, but the layouts'
// subtitle and section header body placeholders say <a:buNone/> in their
// lstStyle. The slides themselves say nothing.
func TestFixtureALayoutTurnsOffTheMastersBullets(t *testing.T) {
	p, err := pptx.Open("testdata/fixture-a-title.pptx")
	if err != nil {
		t.Fatal(err)
	}
	none := pptx.Bullet{}

	// slide1.xml: a ctrTitle and a subTitle with two paragraphs
	if got, want := listOf(t, p.Slides[0], pptx.ShapeSubTitle), []listItem{{0, none}, {0, none}}; !reflect.DeepEqual(got, want) {
		t.Errorf("subtitle list = %+v, want %+v", got, want)
	}
	if got := p.Slides[0].Shapes[0].Kind; got != pptx.ShapeCtrTitle {
		t.Errorf("slide 1 first shape kind = %v, want ShapeCtrTitle", got)
	}
	// slide2.xml: a title and a body placeholder ("Where we are today")
	if got, want := listOf(t, p.Slides[1], pptx.ShapeBody), []listItem{{0, none}}; !reflect.DeepEqual(got, want) {
		t.Errorf("section body list = %+v, want %+v", got, want)
	}
}

func sizesOf(t *testing.T, s pptx.Slide, kind pptx.ShapeKind) []float64 {
	t.Helper()
	for _, sh := range s.Shapes {
		if sh.Kind == kind {
			var out []float64
			for _, p := range sh.Paragraphs {
				out = append(out, p.Size)
			}
			return out
		}
	}
	t.Fatalf("slide has no shape of kind %v", kind)
	return nil
}

// No run in these fixtures says sz. The sizes are in the master only: titleStyle
// sz="4400", and bodyStyle sz 2800, 2200, 2000 for levels 1, 2 and 3.
func TestSizesComeFromTheMasterTextStyles(t *testing.T) {
	c, err := pptx.Open("testdata/fixture-c-mixed.pptx")
	if err != nil {
		t.Fatal(err)
	}
	// fixture C slide 1 ("Results", a titleOnly layout with no size of its own)
	if got, want := sizesOf(t, c.Slides[0], pptx.ShapeTitle), []float64{44}; !reflect.DeepEqual(got, want) {
		t.Errorf("fixture C title sizes = %v, want %v", got, want)
	}

	b, err := pptx.Open("testdata/fixture-b-bullets.pptx")
	if err != nil {
		t.Fatal(err)
	}
	// fixture B slide 1: levels 0, 1, 2, 2, 0, 1 of the content placeholder
	if got, want := sizesOf(t, b.Slides[0], pptx.ShapeObject), []float64{28, 22, 20, 20, 28, 22}; !reflect.DeepEqual(got, want) {
		t.Errorf("fixture B body sizes = %v, want %v", got, want)
	}
}

// Fixture A: the layouts override the master's 44 pt titles and 28 pt body
// text: slideLayout1 gives ctrTitle 6000 and subTitle 2400, slideLayout3 (secHead)
// gives title 6000 and body 2400.
func TestLayoutPlaceholderSizesOverrideTheMaster(t *testing.T) {
	p, err := pptx.Open("testdata/fixture-a-title.pptx")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		slide int
		kind  pptx.ShapeKind
		want  []float64
	}{
		{0, pptx.ShapeCtrTitle, []float64{60}},
		{0, pptx.ShapeSubTitle, []float64{24, 24}},
		{1, pptx.ShapeTitle, []float64{60}},
		{1, pptx.ShapeBody, []float64{24}},
	} {
		if got := sizesOf(t, p.Slides[c.slide], c.kind); !reflect.DeepEqual(got, c.want) {
			t.Errorf("slide %d kind %v sizes = %v, want %v", c.slide+1, c.kind, got, c.want)
		}
	}
}

func TestRunSizesWinAndTheParagraphTakesTheLargest(t *testing.T) {
	d := pptxtest.New() // defaultTextStyle: 18 pt at every level
	d.AddSlide("titleOnly").Add(pptxtest.TextBox(pptxtest.Frame{X: 914400, Y: 914400, W: 4572000, H: 914400},
		pptxtest.Runs(pptxtest.Run{Text: "big", Size: 4000}, pptxtest.Run{Text: " and small", Size: 1400}), // sz 40 and 14: 40
		pptxtest.Runs(pptxtest.Run{Text: "only twenty", Size: 2000}),                                       // 20
		pptxtest.Runs(pptxtest.Run{Text: "plain "}, pptxtest.Run{Text: "bigger", Size: 3200}),              // 18 inherited and 32: 32
		pptxtest.P("plain text"), // inherited: 18
	))

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	if got, want := sizesOf(t, p.Slides[0], pptx.ShapeTextBox), []float64{40, 20, 32, 18}; !reflect.DeepEqual(got, want) {
		t.Errorf("sizes = %v, want %v", got, want)
	}
}

func TestSizeIsZeroWhenAnyTextRunHasNoResolvableSize(t *testing.T) {
	d := pptxtest.New()
	d.NoDefaultTextStyle = true // and a text box has no layout or master to inherit from
	d.AddSlide("titleOnly").Add(pptxtest.TextBox(pptxtest.Frame{X: 914400, Y: 914400, W: 4572000, H: 914400},
		pptxtest.P("no size anywhere"),
		pptxtest.Runs(pptxtest.Run{Text: "sized", Size: 2000}, pptxtest.Run{Text: " but this run is not"}),
		pptxtest.Runs(pptxtest.Run{Text: "sized", Size: 2000}, pptxtest.Run{Text: "  "}), // blank runs do not count
	))

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	if got, want := sizesOf(t, p.Slides[0], pptx.ShapeTextBox), []float64{0, 0, 20}; !reflect.DeepEqual(got, want) {
		t.Errorf("sizes = %v, want %v", got, want)
	}
}

// sizesOfAll returns the size of the first paragraph of every shape of a kind, in z-order.
func sizesOfAll(s pptx.Slide, kind pptx.ShapeKind) []float64 {
	var out []float64
	for _, sh := range s.Shapes {
		if sh.Kind == kind {
			out = append(out, sh.Paragraphs[0].Size)
		}
	}
	return out
}

func TestSlidePlaceholdersInheritFromTheLayoutPlaceholderWithTheSameIdxElseTheSameType(t *testing.T) {
	d := pptxtest.New()
	two := d.Layout("twoObj") // title, then content placeholders idx 1 and idx 2
	two.Placeholders[1].LstStyle = `<a:lvl1pPr><a:defRPr sz="3000"/></a:lvl1pPr>`
	two.Placeholders[2].LstStyle = `<a:lvl1pPr><a:defRPr sz="2000"/></a:lvl1pPr>`
	// The right-hand placeholder comes first in the slide, so neither order
	// nor type (both are "obj") can explain the sizes: only idx.
	d.AddSlide("twoObj").Add(
		pptxtest.Placeholder(pptxtest.PH{Idx: 2}, pptxtest.P("right")),
		pptxtest.Placeholder(pptxtest.PH{Idx: 1}, pptxtest.P("left")))
	// secHead has a body placeholder (idx 1, 24 pt, set in its lstStyle). This slide's
	// body says idx 9, which the layout does not have, so it falls back to the type.
	d.AddSlide("secHead").Add(pptxtest.Placeholder(pptxtest.PH{Type: "body", Idx: 9}, pptxtest.P("fallback")))

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	if got, want := sizesOfAll(p.Slides[0], pptx.ShapeObject), []float64{20, 30}; !reflect.DeepEqual(got, want) {
		t.Errorf("two-up sizes = %v, want %v", got, want)
	}
	if got, want := sizesOfAll(p.Slides[1], pptx.ShapeBody), []float64{24}; !reflect.DeepEqual(got, want) {
		t.Errorf("fallback-by-type sizes = %v, want %v", got, want)
	}
}

func TestMasterPlaceholderListStyleBeatsTheMasterTextStyles(t *testing.T) {
	d := pptxtest.New()
	// The master's bodyStyle says 28 pt (the New default); its body placeholder says 36.
	d.Master.BodyLstStyle = `<a:lvl1pPr><a:defRPr sz="3600"/></a:lvl1pPr>`
	d.AddSlide("obj").Add(pptxtest.Placeholder(pptxtest.PH{Idx: 1}, pptxtest.P("body")))

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	if got, want := sizesOf(t, p.Slides[0], pptx.ShapeObject), []float64{36}; !reflect.DeepEqual(got, want) {
		t.Errorf("sizes = %v, want %v", got, want)
	}
}

func TestTheShapesOwnListStyleBeatsTheLayoutAndMaster(t *testing.T) {
	d := pptxtest.New() // the master gives bullets and 28 pt
	d.AddSlide("obj").Add(pptxtest.PlaceholderWithStyle(pptxtest.PH{Idx: 1},
		`<a:lvl1pPr><a:buNone/><a:defRPr sz="1000"/></a:lvl1pPr>`, pptxtest.P("small, no bullet")))

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	if got, want := sizesOf(t, p.Slides[0], pptx.ShapeObject), []float64{10}; !reflect.DeepEqual(got, want) {
		t.Errorf("sizes = %v, want %v", got, want)
	}
	if got, want := listOf(t, p.Slides[0], pptx.ShapeObject), []listItem{{0, pptx.Bullet{}}}; !reflect.DeepEqual(got, want) {
		t.Errorf("list = %+v, want %+v", got, want)
	}
}

// Fixture B slide 1 ends with the date, footer and slide number placeholders
// PowerPoint adds when "Header & Footer" is switched on:
//
//	<p:ph type="dt" sz="half" idx="10"/>, <p:ph type="ftr" sz="quarter" idx="11"/>,
//	<p:ph type="sldNum" sz="quarter" idx="12"/>
func TestFixtureBFlagsFooterDateAndSlideNumberPlaceholders(t *testing.T) {
	p, err := pptx.Open("testdata/fixture-b-bullets.pptx")
	if err != nil {
		t.Fatal(err)
	}
	var kinds []pptx.ShapeKind
	var phs []pptx.Placeholder
	for _, sh := range p.Slides[0].Shapes {
		kinds = append(kinds, sh.Kind)
		if sh.Placeholder == nil {
			t.Fatalf("shape %+v is not marked as a placeholder", sh)
		}
		phs = append(phs, *sh.Placeholder)
	}

	wantKinds := []pptx.ShapeKind{pptx.ShapeTitle, pptx.ShapeObject, pptx.ShapeDate, pptx.ShapeFooter, pptx.ShapeSlideNumber}
	if !reflect.DeepEqual(kinds, wantKinds) {
		t.Errorf("kinds = %v, want %v", kinds, wantKinds)
	}
	wantPhs := []pptx.Placeholder{{Type: "title"}, {Idx: 1}, {Type: "dt", Idx: 10}, {Type: "ftr", Idx: 11}, {Type: "sldNum", Idx: 12}}
	if !reflect.DeepEqual(phs, wantPhs) {
		t.Errorf("placeholders = %+v, want %+v", phs, wantPhs)
	}
}

func approx(a, b float64) bool { return a-b < 1e-9 && b-a < 1e-9 }

func TestFramesAreSlideRelativeWhateverTheSlideSize(t *testing.T) {
	// The same text box, <a:off x="914400" y="457200"/><a:ext cx="2743200" cy="228600"/>,
	// on a 16:9 slide (12192000 x 6858000 EMU) and a 4:3 slide (9144000 x 6858000).
	box := pptxtest.Frame{X: 914400, Y: 457200, W: 2743200, H: 228600}
	for _, c := range []struct {
		name string
		opts []pptxtest.Option
		want pptx.Frame
		size pptx.Size
	}{
		{"16:9", nil, pptx.Frame{X: 0.075, Y: 1.0 / 15, Width: 0.225, Height: 1.0 / 30}, pptx.Size{Width: 960, Height: 540}},
		{"4:3", []pptxtest.Option{pptxtest.WithSlideSize(pptxtest.Width4x3, pptxtest.Height4x3)},
			pptx.Frame{X: 0.1, Y: 1.0 / 15, Width: 0.3, Height: 1.0 / 30}, pptx.Size{Width: 720, Height: 540}},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := pptxtest.New(c.opts...)
			d.AddSlide("titleOnly").Add(pptxtest.TextBox(box, pptxtest.P("x")))
			p, err := pptx.Open(d.Write(t))
			if err != nil {
				t.Fatal(err)
			}
			sh := p.Slides[0].Shapes[0]
			if !sh.HasFrame || !approx(sh.Frame.X, c.want.X) || !approx(sh.Frame.Y, c.want.Y) ||
				!approx(sh.Frame.Width, c.want.Width) || !approx(sh.Frame.Height, c.want.Height) {
				t.Errorf("frame = %+v (has %v), want %+v", sh.Frame, sh.HasFrame, c.want)
			}
			if p.SlideSize != c.size {
				t.Errorf("SlideSize = %+v, want %+v", p.SlideSize, c.size)
			}
		})
	}
}

func TestOffSlideFramesKeepTheirNegativeAndOversizeValuesAndPlaceholdersWithoutOneHaveNone(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").
		Title("inherits its frame").
		// 7 inches left of the slide and 1.5 slide heights down.
		Add(pptxtest.TextBox(pptxtest.Frame{X: -6400800, Y: 10287000, W: 1219200, H: 685800}, pptxtest.P("off")))

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	title, off := p.Slides[0].Shapes[0], p.Slides[0].Shapes[1]
	if title.HasFrame || title.Frame != (pptx.Frame{}) {
		t.Errorf("title frame = %+v (has %v), want none", title.Frame, title.HasFrame)
	}
	// -6400800 / 12192000 = -0.525, 10287000 / 6858000 = 1.5, 1219200 / 12192000 = 0.1, 685800 / 6858000 = 0.1
	if !off.HasFrame || !approx(off.Frame.X, -0.525) || !approx(off.Frame.Y, 1.5) || !approx(off.Frame.Width, 0.1) || !approx(off.Frame.Height, 0.1) {
		t.Errorf("off-slide frame = %+v (has %v), want {-0.525 1.5 0.1 0.1}", off.Frame, off.HasFrame)
	}
}

// cellTexts returns the paragraph texts of every cell of a table.
func cellTexts(tb *pptx.Table) [][][]string {
	var rows [][][]string
	for _, row := range tb.Rows {
		var cells [][]string
		for _, c := range row {
			var paras []string
			for _, p := range c.Paragraphs {
				var text string
				for _, r := range p.Runs {
					text += r.Text
				}
				paras = append(paras, text)
			}
			cells = append(cells, paras)
		}
		rows = append(rows, cells)
	}
	return rows
}

// Fixture C slide 1: a title, a 3x3 table, then a text box. The cell in the
// last row, second column holds two paragraphs, and the one after it is empty
// (a single paragraph with no runs).
func TestFixtureCTable(t *testing.T) {
	p, err := pptx.Open("testdata/fixture-c-mixed.pptx")
	if err != nil {
		t.Fatal(err)
	}
	s := p.Slides[0]
	var kinds []pptx.ShapeKind
	for _, sh := range s.Shapes {
		kinds = append(kinds, sh.Kind)
	}
	if want := []pptx.ShapeKind{pptx.ShapeTitle, pptx.ShapeTable, pptx.ShapeTextBox}; !reflect.DeepEqual(kinds, want) {
		t.Fatalf("kinds = %v, want %v", kinds, want)
	}

	tb := s.Shapes[1]
	want := [][][]string{
		{{"Region"}, {"Q2"}, {"Q3"}},
		{{"EMEA"}, {"10"}, {"12"}},
		{{"APAC | ANZ"}, {"multi", "line"}, {""}},
	}
	if got := cellTexts(tb.Table); !reflect.DeepEqual(got, want) {
		t.Errorf("cells = %q\nwant    %q", got, want)
	}
	// <p:xfrm><a:off x="838200" y="1825625"/><a:ext cx="6000000" cy="1112520"/>
	if f := tb.Frame; !tb.HasFrame || !approx(f.X, 838200.0/12192000) || !approx(f.Y, 1825625.0/6858000) ||
		!approx(f.Width, 6000000.0/12192000) || !approx(f.Height, 1112520.0/6858000) {
		t.Errorf("table frame = %+v (has %v)", f, tb.HasFrame)
	}
}

func TestMergedTableCellsArePresentButEmpty(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Add(pptxtest.Table(pptxtest.Frame{X: 914400, Y: 914400, W: 4572000, H: 1828800},
		// A header spanning two columns: the second cell is merged into the first.
		[]pptxtest.Cell{
			{Paragraphs: []pptxtest.Paragraph{pptxtest.P("Header")}, GridSpan: 2},
			{Paragraphs: []pptxtest.Paragraph{pptxtest.P("ghost 1")}, HMerge: true},
		},
		pptxtest.Row("a", "b"),
		// A cell spanning two rows: the one below it is merged into it.
		[]pptxtest.Cell{
			{Paragraphs: []pptxtest.Paragraph{pptxtest.P("x")}, RowSpan: 2},
			{Paragraphs: []pptxtest.Paragraph{pptxtest.P("y")}},
		},
		[]pptxtest.Cell{
			{Paragraphs: []pptxtest.Paragraph{pptxtest.P("ghost 2")}, VMerge: true},
			{Paragraphs: []pptxtest.Paragraph{pptxtest.P("z")}},
		},
	))

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	want := [][][]string{
		{{"Header"}, nil},
		{{"a"}, {"b"}},
		{{"x"}, {"y"}},
		{nil, {"z"}},
	}
	if got := cellTexts(p.Slides[0].Shapes[0].Table); !reflect.DeepEqual(got, want) {
		t.Errorf("cells = %q\nwant    %q", got, want)
	}
}

func TestGraphicFramesThatAreNotTablesAreSkippedWithAReason(t *testing.T) {
	f := pptxtest.Frame{X: 914400, Y: 914400, W: 6096000, H: 3429000} // half the slide each way
	d := pptxtest.New()
	d.AddSlide("titleOnly").
		Title("Mixed").
		Add(pptxtest.GraphicFrame(f, pptxtest.ChartURI),
			pptxtest.TextBox(f, pptxtest.P("between")),
			pptxtest.GraphicFrame(f, pptxtest.DiagramURI),
			pptxtest.GraphicFrame(f, pptxtest.OLEURI),
			pptxtest.GraphicFrame(f, "http://example.com/some/other/graphic"))

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	var got []string
	for _, sh := range p.Slides[0].Shapes {
		if sh.Kind == pptx.ShapeSkipped {
			got = append(got, sh.SkipReason)
			if !sh.HasFrame || !approx(sh.Frame.Width, 0.5) || !approx(sh.Frame.Height, 0.5) {
				t.Errorf("%s frame = %+v, want half the slide each way", sh.SkipReason, sh.Frame)
			}
		}
	}
	if want := []string{"chart", "SmartArt", "OLE object", "graphic frame"}; !reflect.DeepEqual(got, want) {
		t.Errorf("skipped = %q, want %q", got, want)
	}
	if n := len(p.Slides[0].Shapes); n != 6 {
		t.Fatalf("slide has %d shapes, want 6 (title, 4 skipped, text box) in z-order", n)
	}
	if k := p.Slides[0].Shapes[2].Kind; k != pptx.ShapeTextBox {
		t.Errorf("third shape is %v, want the text box between the chart and the SmartArt", k)
	}
}

// emuFrame converts a shape's frame back to EMU on the 16:9 slide, to compare
// with numbers worked out by hand from the group transforms in the XML.
func emuFrame(sh pptx.Shape) [4]float64 {
	return [4]float64{sh.Frame.X * 12192000, sh.Frame.Y * 6858000, sh.Frame.Width * 12192000, sh.Frame.Height * 6858000}
}

func sameEMU(a, b [4]float64) bool {
	for i := range a {
		if a[i]-b[i] > 0.5 || b[i]-a[i] > 0.5 {
			return false
		}
	}
	return true
}

func textOfShape(sh pptx.Shape) string {
	var text string
	for _, p := range sh.Paragraphs {
		for _, r := range p.Runs {
			text += r.Text
		}
	}
	return text
}

func TestGroupsAreFlattenedInPlaceWithChildFramesInSlideCoordinates(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Add(
		pptxtest.TextBox(pptxtest.Frame{X: 0, Y: 0, W: 100000, H: 100000}, pptxtest.P("before")),
		// The group shows a 4000000 x 2000000 EMU child space at 1000000,1000000
		// as 2000000 x 1000000: every child is halved.
		pptxtest.Group(
			pptxtest.Frame{X: 1000000, Y: 1000000, W: 2000000, H: 1000000},
			pptxtest.Frame{X: 0, Y: 0, W: 4000000, H: 2000000},
			pptxtest.TextBox(pptxtest.Frame{X: 2000000, Y: 1000000, W: 1000000, H: 500000}, pptxtest.P("in1")),
			pptxtest.TextBox(pptxtest.Frame{X: 0, Y: 0, W: 400000, H: 200000}, pptxtest.P("in2"))),
		pptxtest.TextBox(pptxtest.Frame{X: 0, Y: 0, W: 100000, H: 100000}, pptxtest.P("after")))

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	var order []string
	for _, sh := range p.Slides[0].Shapes {
		order = append(order, textOfShape(sh))
	}
	if want := []string{"before", "in1", "in2", "after"}; !reflect.DeepEqual(order, want) {
		t.Fatalf("shape order = %q, want %q", order, want)
	}
	// in1: x = 1000000 + (2000000-0)*0.5, y = 1000000 + 1000000*0.5, size halved
	if got, want := emuFrame(p.Slides[0].Shapes[1]), [4]float64{2000000, 1500000, 500000, 250000}; !sameEMU(got, want) {
		t.Errorf("in1 frame (EMU) = %v, want %v", got, want)
	}
	if got, want := emuFrame(p.Slides[0].Shapes[2]), [4]float64{1000000, 1000000, 200000, 100000}; !sameEMU(got, want) {
		t.Errorf("in2 frame (EMU) = %v, want %v", got, want)
	}
}

func TestNestedGroupTransformsCompose(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Add(
		// Outer: child space 1000000 square shown as 2000000 square at the slide origin (x2).
		pptxtest.Group(
			pptxtest.Frame{X: 0, Y: 0, W: 2000000, H: 2000000},
			pptxtest.Frame{X: 0, Y: 0, W: 1000000, H: 1000000},
			// Inner, in outer child coordinates: child space 50000..150000 shown as
			// 100000..300000 (x2 again, so x4 overall).
			pptxtest.Group(
				pptxtest.Frame{X: 100000, Y: 100000, W: 200000, H: 200000},
				pptxtest.Frame{X: 50000, Y: 50000, W: 100000, H: 100000},
				pptxtest.TextBox(pptxtest.Frame{X: 60000, Y: 60000, W: 10000, H: 10000}, pptxtest.P("deep")))))

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	// inner child space -> outer child space: 100000 + (60000-50000)*2 = 120000, size 20000;
	// outer child space -> slide: 120000*2 = 240000, size 40000.
	if got, want := emuFrame(p.Slides[0].Shapes[0]), [4]float64{240000, 240000, 40000, 40000}; !sameEMU(got, want) {
		t.Errorf("frame (EMU) = %v, want %v", got, want)
	}
}

func TestAGroupWhoseChildSpaceHasNoExtentIsNotScaled(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Add(pptxtest.Group(
		pptxtest.Frame{X: 1000000, Y: 1000000, W: 2000000, H: 1000000},
		pptxtest.Frame{X: 0, Y: 0, W: 0, H: 0},
		pptxtest.TextBox(pptxtest.Frame{X: 500000, Y: 0, W: 300000, H: 100000}, pptxtest.P("x"))))

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	// Scale 1 (not a division by zero): the child just moves with the group's offset.
	if got, want := emuFrame(p.Slides[0].Shapes[0]), [4]float64{1500000, 1000000, 300000, 100000}; !sameEMU(got, want) {
		t.Errorf("frame (EMU) = %v, want %v", got, want)
	}
}

// Fixture C slide 4 (slide1.xml): a text box first in z-order, an empty title,
// a content placeholder, then a group holding two text boxes and a picture (with
// an identity transform: a:off equals a:chOff and a:ext equals a:chExt).
func TestFixtureCGroupIsFlattenedInPlaceAndTheEmptyTitleIsKept(t *testing.T) {
	p, err := pptx.Open("testdata/fixture-c-mixed.pptx")
	if err != nil {
		t.Fatal(err)
	}
	s := p.Slides[3]

	var kinds []pptx.ShapeKind
	var texts []string
	for _, sh := range s.Shapes {
		kinds = append(kinds, sh.Kind)
		texts = append(texts, textOfShape(sh))
	}
	wantKinds := []pptx.ShapeKind{pptx.ShapeTextBox, pptx.ShapeTitle, pptx.ShapeObject, pptx.ShapeTextBox, pptx.ShapeTextBox, pptx.ShapePicture}
	if !reflect.DeepEqual(kinds, wantKinds) {
		t.Errorf("kinds = %v, want %v", kinds, wantKinds)
	}
	wantTexts := []string{"Footnote before body in z-order", "", "Orphaned content", "Grouped one", "Grouped two", ""}
	if !reflect.DeepEqual(texts, wantTexts) {
		t.Errorf("texts = %q, want %q", texts, wantTexts)
	}
	icon := s.Shapes[5]
	if icon.Picture.Alt != "Grouped icon" {
		t.Errorf("icon alt = %q, want %q", icon.Picture.Alt, "Grouped icon")
	}
	// <a:off x="6200000" y="4300000"/><a:ext cx="600000" cy="600000"/>
	if got, want := emuFrame(icon), [4]float64{6200000, 4300000, 600000, 600000}; !sameEMU(got, want) {
		t.Errorf("icon frame (EMU) = %v, want %v", got, want)
	}
}

// Fixture C slide 5: a text box (not a placeholder) with three paragraphs: plain,
// with an explicit bullet, and a nested one with an explicit bullet. No layout
// or master applies; the 18 pt comes from the presentation's defaultTextStyle.
// That style only defines lvl1pPr (PowerPoint writes all nine levels), so the
// nested paragraph has nothing to inherit its size from: 0, "could not be resolved".
func TestFixtureCTextBoxBulletsAndDefaultSize(t *testing.T) {
	p, err := pptx.Open("testdata/fixture-c-mixed.pptx")
	if err != nil {
		t.Fatal(err)
	}
	char := pptx.Bullet{Kind: pptx.BulletChar}
	if got, want := listOf(t, p.Slides[4], pptx.ShapeTextBox), []listItem{{0, pptx.Bullet{}}, {0, char}, {1, char}}; !reflect.DeepEqual(got, want) {
		t.Errorf("list = %+v, want %+v", got, want)
	}
	if got, want := sizesOf(t, p.Slides[4], pptx.ShapeTextBox), []float64{18, 18, 0}; !reflect.DeepEqual(got, want) {
		t.Errorf("sizes = %v, want %v", got, want)
	}
}

func TestSlideLayoutKindComesFromTheLayoutsTypeAttribute(t *testing.T) {
	d := pptxtest.New()
	d.Layout("twoTxTwoObj").Type = "comparison" // not what PowerPoint writes, but accepted
	var want []pptx.LayoutKind
	for _, c := range []struct {
		layout string
		kind   pptx.LayoutKind
	}{
		{"title", pptx.LayoutTitle},
		{"secHead", pptx.LayoutSectionHeader},
		{"twoObj", pptx.LayoutTwoObject},
		{"comparison", pptx.LayoutComparison},
		{"obj", pptx.LayoutOther},
		{"titleOnly", pptx.LayoutOther},
	} {
		d.AddSlide(c.layout).Title("x")
		want = append(want, c.kind)
	}

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	var got []pptx.LayoutKind
	for _, s := range p.Slides {
		got = append(got, s.Layout)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("layout kinds = %v, want %v", got, want)
	}
}

// What PowerPoint writes for its Comparison layout is type="twoTxTwoObj", and
// fixture B's third slide uses type="twoObj"; fixture A has "title" and "secHead".
func TestFixtureLayoutKinds(t *testing.T) {
	b, err := pptx.Open("testdata/fixture-b-bullets.pptx")
	if err != nil {
		t.Fatal(err)
	}
	if got := b.Slides[2].Layout; got != pptx.LayoutTwoObject {
		t.Errorf("fixture B slide 3 layout = %v, want LayoutTwoObject", got)
	}
	a, err := pptx.Open("testdata/fixture-a-title.pptx")
	if err != nil {
		t.Fatal(err)
	}
	if a.Slides[0].Layout != pptx.LayoutTitle || a.Slides[1].Layout != pptx.LayoutSectionHeader {
		t.Errorf("fixture A layouts = %v, %v; want LayoutTitle, LayoutSectionHeader", a.Slides[0].Layout, a.Slides[1].Layout)
	}

	d := pptxtest.New()
	d.AddSlide("twoTxTwoObj").Title("x") // the builder's Comparison layout, as PowerPoint writes it
	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}
	if got := p.Slides[0].Layout; got != pptx.LayoutComparison {
		t.Errorf("twoTxTwoObj layout = %v, want LayoutComparison", got)
	}
}

func TestListLevelsAreKeptAndClampedToZeroThroughEight(t *testing.T) {
	level := func(n int, text string) pptxtest.Paragraph {
		p := pptxtest.P(text)
		p.Level = n
		return p
	}
	d := pptxtest.New()
	d.AddSlide("obj").Placeholder(pptxtest.PH{Idx: 1},
		level(0, "zero"), level(3, "three"), level(8, "eight"),
		level(9, "nine is not a level"), level(-1, "minus one is not either"))

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	var got []int
	for _, item := range listOf(t, p.Slides[0], pptx.ShapeObject) {
		got = append(got, item.level)
	}
	if want := []int{0, 3, 8, 8, 0}; !reflect.DeepEqual(got, want) {
		t.Errorf("levels = %v, want %v", got, want)
	}
}

func TestShapesWithoutATextBodyAreNotInTheModel(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").
		Title("Only the title").
		Add(
			// a filled rectangle with no text body, and a connector
			pptxtest.Raw(`<p:sp><p:nvSpPr><p:cNvPr id="40" name="Rectangle 39"/><p:cNvSpPr/><p:nvPr/></p:nvSpPr>`+
				`<p:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="914400" cy="914400"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom>`+
				`<a:solidFill><a:srgbClr val="FF0000"/></a:solidFill></p:spPr></p:sp>`),
			pptxtest.Raw(`<p:cxnSp><p:nvCxnSpPr><p:cNvPr id="41" name="Straight Connector 40"/><p:cNvCxnSpPr/><p:nvPr/></p:nvCxnSpPr>`+
				`<p:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="914400" cy="0"/></a:xfrm><a:prstGeom prst="line"><a:avLst/></a:prstGeom></p:spPr></p:cxnSp>`))

	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}

	if n := len(p.Slides[0].Shapes); n != 1 || p.Slides[0].Shapes[0].Kind != pptx.ShapeTitle {
		t.Errorf("shapes = %+v, want only the title", p.Slides[0].Shapes)
	}
}
