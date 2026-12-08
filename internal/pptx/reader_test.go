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
