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
	path      string  // file the presentation was opened from, for Image
	budget    *budget // bytes read so far, shared with Image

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
	// Layout is the kind of slide layout the slide uses, from the layout's
	// type attribute.
	Layout LayoutKind
	// Shapes are the slide's shapes in z-order (spTree order).
	Shapes []Shape
	// Notes are the paragraphs of the slide's speaker notes: the body
	// placeholder of its notes slide and nothing else (not the slide image,
	// not the slide number). Nil if the slide has no notes slide. Their runs
	// and Level are read as usual, but Bullet and Size are not resolved
	// through the notes master: only a bullet or size the paragraph states
	// itself is reported, else Bullet is none and Size 0.
	Notes []Paragraph
}

// LayoutKind is the kind of a slide layout, as far as a converter cares.
type LayoutKind int

const (
	// LayoutOther is every layout not listed below, and a slide whose layout
	// could not be found.
	LayoutOther LayoutKind = iota
	// LayoutTitle is a title slide layout (type="title").
	LayoutTitle
	// LayoutSectionHeader is a section header layout (type="secHead").
	LayoutSectionHeader
	// LayoutTwoObject is a two content layout (type="twoObj").
	LayoutTwoObject
	// LayoutComparison is a comparison layout: two headings, each with its
	// content (type="twoTxTwoObj", which is what PowerPoint writes for its
	// Comparison layout; the literal "comparison" is accepted too).
	LayoutComparison
)

// ShapeKind says what a Shape is. The zero value is ShapeTitle, so do not
// rely on the zero Shape meaning "nothing".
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
	// ShapeDate, ShapeFooter and ShapeSlideNumber are the date, footer and
	// slide number placeholders (dt, ftr, sldNum). Their text is boilerplate:
	// a converter skips them.
	ShapeDate
	ShapeFooter
	ShapeSlideNumber
	// ShapePicture is a picture: a p:pic, which may itself be a placeholder.
	ShapePicture
	// ShapeSkipped is a graphic frame that is not a table (a chart, SmartArt,
	// an OLE object, ...): its content is not read. SkipReason says what it is.
	ShapeSkipped
	// ShapeTable is a table (a graphicFrame holding a:tbl).
	ShapeTable
	// ShapeObject is a generic content placeholder: a p:ph with no type, or
	// type="obj". It usually holds the bulleted body text of a slide.
	ShapeObject
	// ShapeDecoration is a shape that is not a placeholder and has no text
	// body: the filled rectangle behind a card, the small square beside a
	// bullet line. Only its Frame, Geometry and Filled are read.
	ShapeDecoration
	// ShapeConnector is a connector or line (p:cxnSp). Only its Frame and
	// Geometry are read.
	ShapeConnector
)

// Shape is one object on a slide. The model holds text placeholders and text
// boxes, pictures, tables, the graphic frames that were skipped, and the shapes
// that carry no text: decorations (a filled rectangle behind a card, a small
// square beside a bullet) and connectors, for which only the frame, geometry and
// fill are read. Freeforms, groups' own outlines and other drawing detail are not.
type Shape struct {
	Kind ShapeKind
	// Placeholder is set when the shape is a placeholder, whatever its Kind.
	Placeholder *Placeholder
	// Frame is the shape's position and size on the slide, in slide-relative
	// units, and HasFrame says whether the slide gave one. A placeholder
	// whose p:spPr is empty inherits its frame from the layout; that is not
	// read, so HasFrame is false and Frame is the zero value.
	Frame    Frame
	HasFrame bool
	// Paragraphs are the shape's text, in order. Empty for a picture or a
	// table (whose text is in Table).
	Paragraphs []Paragraph
	// Picture is set for a ShapePicture. Its frame is the shape's Frame.
	Picture *Picture
	// Table is set for a ShapeTable.
	Table *Table
	// Geometry is the preset geometry (a:prstGeom prst, such as "rect" or
	// "line") of a ShapeDecoration or ShapeConnector; empty if it has none.
	Geometry string
	// Filled is set for a ShapeDecoration with a solid, gradient, pattern or
	// picture fill. A shape with no fill element, or noFill, is not filled.
	Filled bool
	// SkipReason is set for a ShapeSkipped: "chart", "SmartArt", "OLE object"
	// or "graphic frame" for anything else.
	SkipReason string
}

// Table is the content of a table: rows of cells, in order. Row 0 is the first
// row; whether it is a header row is not decided here.
type Table struct {
	Rows [][]Cell
}

// Cell is one table cell.
type Cell struct {
	// Paragraphs are the cell's text. A cell that was merged into a neighbour
	// (hMerge or vMerge) is present but has none; the cell it was merged into
	// keeps its text and its position, and the spans are not recorded.
	Paragraphs []Paragraph
}

// ImageRef names an image part inside the package. Two pictures that show the
// same part have equal refs, so a converter can write each image once. The
// zero value means the picture's image could not be found. Pass a ref to
// Presentation.Image to get the bytes.
type ImageRef string

// Picture is the picture of a ShapePicture.
type Picture struct {
	// Alt is the alternative text (the descr attribute); often empty.
	Alt string
	// Ref is the image to show. For an inserted SVG it is the PNG fallback in
	// a:blip, not the SVG.
	Ref ImageRef
}

// Frame is a rectangle in slide-relative units: X and Width are fractions of
// the slide width, Y and Height fractions of the slide height. A shape that
// lies partly or wholly off the slide has values below 0 or above 1.
type Frame struct{ X, Y, Width, Height float64 }

// Placeholder says which placeholder a shape is: the p:ph element's type and idx.
type Placeholder struct {
	// Type is the type attribute as written: "title", "body", "dt", ...
	// It is empty when the attribute is absent, which means a generic
	// content placeholder.
	Type string
	// Idx is the idx attribute, 0 when absent.
	Idx int
}

// Paragraph is one paragraph of text.
type Paragraph struct {
	// Level is the list level, 0 to 8 (the lvl attribute of a:pPr, clamped).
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
