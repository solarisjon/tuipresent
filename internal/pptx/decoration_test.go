package pptx_test

import (
	"testing"

	"github.com/solarisjon/tuipresent/internal/pptx"
	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
)

// The fallback layer reads the structure of a deck with no placeholders from
// shapes that carry no text: the filled rectangle behind a card, the small
// square beside a bullet line, a connector. The reader exposes them, with
// their frame, geometry and whether they are filled.
func TestDecorationShapesAreExposed(t *testing.T) {
	d := pptxtest.New()
	d.AddSlide("titleOnly").Add(
		pptxtest.Rect(pptxtest.Frame{X: 1219200, Y: 685800, W: 6096000, H: 3429000}, true),
		pptxtest.Rect(pptxtest.Frame{X: 914400, Y: 914400, W: 457200, H: 457200}, false),
		pptxtest.TextBox(pptxtest.Frame{X: 1219200, Y: 685800, W: 3048000, H: 457200}, pptxtest.P("label")),
		pptxtest.Connector(pptxtest.Frame{X: 914400, Y: 5486400, W: 4572000, H: 0}),
	)
	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}
	var shapes []pptx.Shape
	for _, s := range p.Slides[0].Shapes {
		if s.Kind != pptx.ShapeTitle {
			shapes = append(shapes, s)
		}
	}
	if len(shapes) != 4 {
		t.Fatalf("got %d non-title shapes, want 4: %+v", len(shapes), shapes)
	}
	wantKinds := []pptx.ShapeKind{pptx.ShapeDecoration, pptx.ShapeDecoration, pptx.ShapeTextBox, pptx.ShapeConnector}
	for i, k := range wantKinds {
		if shapes[i].Kind != k {
			t.Errorf("shape %d: kind %v, want %v", i, shapes[i].Kind, k)
		}
	}

	card := shapes[0]
	if !card.Filled || card.Geometry != "rect" || !card.HasFrame ||
		!approx(card.Frame.X, 0.1) || !approx(card.Frame.Y, 0.1) || !approx(card.Frame.Width, 0.5) || !approx(card.Frame.Height, 0.5) {
		t.Errorf("filled rectangle: %+v, want filled rect at 0.1,0.1 size 0.5x0.5", card)
	}
	if outline := shapes[1]; outline.Filled || outline.Geometry != "rect" {
		t.Errorf("unfilled rectangle: %+v, want Filled=false, Geometry=rect", outline)
	}
	if line := shapes[3]; line.Geometry != "line" || !line.HasFrame || !approx(line.Frame.Width, 0.375) || line.Frame.Height != 0 {
		t.Errorf("connector: %+v, want Geometry=line, width 0.375, height 0", line)
	}
}

// python-pptx, and PowerPoint itself, give every autoshape a text body even when
// it holds no text. A panel is still a panel.
func TestAShapeWithAnEmptyTextBodyIsADecoration(t *testing.T) {
	panel := func(fill string) string {
		return `<p:sp><p:nvSpPr><p:cNvPr id="40" name="Rectangle 39"/><p:cNvSpPr/><p:nvPr/></p:nvSpPr>` +
			`<p:spPr><a:xfrm><a:off x="1219200" y="685800"/><a:ext cx="6096000" cy="3429000"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom>` + fill + `</p:spPr>` +
			`<p:txBody><a:bodyPr rtlCol="0" anchor="ctr"/><a:lstStyle/><a:p><a:pPr algn="ctr"/><a:endParaRPr/></a:p></p:txBody></p:sp>`
	}
	d := pptxtest.New()
	d.AddSlide("titleOnly").Add(
		pptxtest.Raw(panel(`<a:solidFill><a:srgbClr val="E8ECF0"/></a:solidFill>`)),
		pptxtest.Raw(panel(`<a:noFill/>`)),
		pptxtest.TextBox(pptxtest.Frame{X: 914400, Y: 5000000, W: 4572000, H: 304800}, pptxtest.P("")), // an empty text box
		pptxtest.TextBox(pptxtest.Frame{X: 914400, Y: 5400000, W: 4572000, H: 304800}, pptxtest.P("real text")))
	p, err := pptx.Open(d.Write(t))
	if err != nil {
		t.Fatal(err)
	}
	var shapes []pptx.Shape
	for _, s := range p.Slides[0].Shapes {
		if s.Kind != pptx.ShapeTitle {
			shapes = append(shapes, s)
		}
	}
	if len(shapes) != 4 {
		t.Fatalf("got %d non-title shapes, want 4: %+v", len(shapes), shapes)
	}
	wantKinds := []pptx.ShapeKind{pptx.ShapeDecoration, pptx.ShapeDecoration, pptx.ShapeDecoration, pptx.ShapeTextBox}
	for i, k := range wantKinds {
		if shapes[i].Kind != k {
			t.Errorf("shape %d: kind %v, want %v", i, shapes[i].Kind, k)
		}
	}
	if !shapes[0].Filled || shapes[0].Geometry != "rect" || !approx(shapes[0].Frame.Width, 0.5) {
		t.Errorf("filled panel: %+v, want Filled, rect, width 0.5", shapes[0])
	}
	if shapes[1].Filled {
		t.Errorf("unfilled panel: %+v, want Filled=false", shapes[1])
	}
}
