package pptxtest_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/solarisjon/tuipresent/internal/pptx"
	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
)

// A deck is described in a few lines and written as a real .pptx. In a test,
// d.Write(t) does the writing and returns the path; this example uses WriteFile
// because an example has no *testing.T.
func Example() {
	d := pptxtest.New() // 16:9; pptxtest.New(pptxtest.WithSlideSize(pptxtest.Width4x3, pptxtest.Height4x3)) for 4:3

	// Slides are listed in presentation order. File(n) decides the part name
	// (ppt/slides/slide<n>.xml), here deliberately backwards.
	d.AddSlide("title").File(2).
		Placeholder(pptxtest.PH{Type: "ctrTitle"}, pptxtest.P("Quarterly Review")).
		Notes(pptxtest.P("Welcome everyone."))
	d.AddSlide("obj").File(1).
		Title("Agenda").
		Placeholder(pptxtest.PH{Idx: 1}, // the layout's content placeholder: empty p:spPr, everything inherited
			pptxtest.P("Results"),
													pptxtest.Runs(pptxtest.Run{Text: "Next steps: "}, pptxtest.Run{Text: "hiring", Bold: true})).
		Add(pptxtest.TextBox(pptxtest.Frame{X: 914400, Y: 5486400, W: 4572000, H: 457200}, // EMU
			pptxtest.Runs(pptxtest.Run{Text: "Source: finance", Size: 1200}))) // hundredths of a point

	path := filepath.Join(os.TempDir(), "pptxtest-example.pptx")
	defer os.Remove(path)
	if err := d.WriteFile(path); err != nil {
		panic(err)
	}

	p, err := pptx.Open(path)
	if err != nil {
		panic(err)
	}
	for i, s := range p.Slides {
		fmt.Printf("slide %d: %d shapes, %d notes paragraphs\n", i+1, len(s.Shapes), len(s.Notes))
	}
	body := p.Slides[1].Shapes[1]
	fmt.Printf("bullet: %v, size: %g pt\n", body.Paragraphs[0].Bullet.Kind == pptx.BulletChar, body.Paragraphs[0].Size)
	// Output:
	// slide 1: 1 shapes, 1 notes paragraphs
	// slide 2: 3 shapes, 0 notes paragraphs
	// bullet: true, size: 28 pt
}
