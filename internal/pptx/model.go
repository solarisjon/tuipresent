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
	// ShapeCtrTitle is a centered title placeholder (type="ctrTitle"), the
	// title of a title slide.
	ShapeCtrTitle
	// ShapeSubTitle is a subtitle placeholder (type="subTitle").
	ShapeSubTitle
	// ShapeBody is a body text placeholder (type="body").
	ShapeBody
	// ShapeTextBox is a free text box or any other shape that is not a
	// placeholder but has a text body.
	ShapeTextBox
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
	// Level is the list level, from 0 (the lvl attribute of a:pPr).
	Level int
	// Bullet is the paragraph's bullet, resolved through the slide, its
	// layout and master (see Bullet).
	Bullet Bullet
	// Size is the paragraph's font size in points: the largest size of its
	// text runs, each taken from the run itself or else inherited through the
	// shape's list style, the layout placeholder, the master and the
	// presentation's default text style. It is 0 when a size could not be
	// resolved.
	Size float64
	// Runs are the paragraph's runs in document order.
	Runs []Run
}

// BulletKind says whether a paragraph has a bullet, and what kind.
type BulletKind int

const (
	// BulletNone: no bullet. This is also the result when no bullet is set
	// anywhere in the inheritance chain.
	BulletNone BulletKind = iota
	// BulletChar: a bullet character (buChar). Which character is not kept.
	BulletChar
	// BulletAutoNum: an automatic number (buAutoNum). Its style (arabic,
	// alphabetic, roman) is not kept.
	BulletAutoNum
)

// Bullet is a resolved bullet: the first bullet setting found on the
// paragraph itself, the shape's own list style, the layout placeholder (by
// idx, else type), the master, then the presentation's default text style.
type Bullet struct {
	Kind BulletKind
	// StartAt is the first number of an auto-numbered list (startAt, default
	// 1). It is 0 for any other kind.
	StartAt int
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
