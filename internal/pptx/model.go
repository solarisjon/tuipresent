// Package pptx reads a PowerPoint .pptx file into a small, neutral model.
//
// Open hides everything about the file format: the zip package, the XML,
// relationships, layout and master inheritance, mc:AlternateContent and Strict
// detection. What comes back is what a converter needs to turn slides into
// text: slides in presentation order, and on each slide its shapes in z-order
// with placeholder kinds, resolved paragraphs and runs.
package pptx

// Presentation is an opened .pptx file.
type Presentation struct {
	// SlideSize is the size of every slide, in points (1/72 inch).
	SlideSize Size
	// Slides are the slides in presentation order (the order of
	// p:sldIdLst, never the order of file names), hidden slides included.
	Slides []Slide
}

// Size is a width and height in points.
type Size struct{ Width, Height float64 }

// Slide is one slide.
type Slide struct {
	// Shapes are the slide's shapes in z-order (spTree order).
	Shapes []Shape
}

// ShapeKind says what a Shape is.
type ShapeKind int

const (
	// ShapeTitle is a title placeholder.
	ShapeTitle ShapeKind = iota
)

// Shape is one object on a slide.
type Shape struct {
	Kind       ShapeKind
	Paragraphs []Paragraph
}

// Paragraph is one paragraph of text.
type Paragraph struct {
	Runs []Run
}

// Run is a piece of text inside a paragraph.
type Run struct {
	Text string
}
