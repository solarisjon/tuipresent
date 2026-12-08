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
	// Hidden is set for a slide marked hidden (show="0"). Hidden slides are
	// still in Presentation.Slides; skipping them is the caller's decision.
	Hidden bool
	// Shapes are the slide's shapes in z-order (spTree order).
	Shapes []Shape
	// Notes are the paragraphs of the slide's speaker notes: the body
	// placeholder of its notes slide and nothing else (not the slide image,
	// not the slide number). Nil if the slide has no notes slide.
	Notes []Paragraph
}

// ShapeKind says what a Shape is.
type ShapeKind int

const (
	// ShapeTitle is a title placeholder.
	ShapeTitle ShapeKind = iota
	// ShapeObject is a generic content placeholder: a p:ph with no type, or
	// type="obj". It usually holds the bulleted body text of a slide.
	ShapeObject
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

// Run is a piece of text inside a paragraph. A paragraph's runs are in
// document order, and are not merged: two adjacent bold runs stay two runs.
type Run struct {
	// Text is the run's text exactly as stored: leading and trailing spaces
	// are significant, and XML entities are already decoded. Empty for a Break.
	Text string
	// Bold, Italic and Strike are the run's own b, i and strike settings.
	// Inheritance of character formatting is not resolved.
	Bold, Italic, Strike bool
	// Link is the external URL (http, https, mailto, ...) the run links to.
	// It is empty for a run that is not a link and for an internal link (to
	// another slide or a PowerPoint action).
	Link string
	// Break marks an a:br, a line break inside the paragraph; it has no text.
	Break bool
}
