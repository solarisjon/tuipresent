package pptxtest

import (
	"encoding/xml"
	"fmt"
	"strings"
)

// Frame is a position and size in EMU.
type Frame struct{ X, Y, W, H int64 }

// PH identifies a placeholder, the way p:ph does.
type PH struct {
	// Type is the p:ph type attribute: "title", "ctrTitle", "subTitle",
	// "body", "dt", "ftr", "sldNum", ... The empty string omits the attribute,
	// which means a generic content ("obj") placeholder.
	Type string
	// Idx is the p:ph idx attribute. Zero omits it (the schema default is 0).
	Idx int
	// Sz is the p:ph sz attribute ("half", "quarter"); empty omits it.
	Sz string
}

func (p PH) attrs() string {
	var b strings.Builder
	if p.Type != "" {
		fmt.Fprintf(&b, ` type="%s"`, p.Type)
	}
	if p.Sz != "" {
		fmt.Fprintf(&b, ` sz="%s"`, p.Sz)
	}
	if p.Idx != 0 {
		fmt.Fprintf(&b, ` idx="%d"`, p.Idx)
	}
	return b.String()
}

// Run is one piece of text in a paragraph: an a:r, or an a:br when Break is set.
type Run struct {
	Text   string
	Bold   bool // b="1"
	Italic bool // i="1"
	Strike bool // strike="sngStrike"
	// Size is the font size in hundredths of a point (sz="1800" is 18 pt); 0
	// writes no sz, so the size is inherited.
	Size int
	// Break makes the run an a:br (a line break inside the paragraph); Text is ignored.
	Break bool
	// Field makes the run an a:fld of that type ("slidenum", "datetime1", ...);
	// Text is the field's cached text.
	Field string
	// Link makes the run an external hyperlink to this URL.
	Link string
	// LinkSlide makes the run an internal link (ppaction://hlinksldjump) to
	// the slide stored as ppt/slides/slide<LinkSlide>.xml.
	LinkSlide int
}

// Paragraph is an a:p. Build one with P or Runs.
type Paragraph struct {
	Runs []Run
}

// P returns a paragraph holding one plain run.
func P(text string) Paragraph { return Paragraph{Runs: []Run{{Text: text}}} }

// Runs returns a paragraph made of the given runs, in order.
func Runs(runs ...Run) Paragraph { return Paragraph{Runs: runs} }

func (r Run) rPr(c *slideCtx, tag string) string {
	attrs := ` lang="en-US"`
	if r.Bold {
		attrs += ` b="1"`
	}
	if r.Italic {
		attrs += ` i="1"`
	}
	if r.Strike {
		attrs += ` strike="sngStrike"`
	}
	if r.Size != 0 {
		attrs += fmt.Sprintf(` sz="%d"`, r.Size)
	}
	link := ""
	switch {
	case r.Link != "":
		link = fmt.Sprintf(`<a:hlinkClick r:id="%s"/>`, c.rel("hyperlink", r.Link, true))
	case r.LinkSlide != 0:
		link = fmt.Sprintf(`<a:hlinkClick r:id="%s" action="ppaction://hlinksldjump"/>`,
			c.rel("slide", fmt.Sprintf("slide%d.xml", r.LinkSlide), false))
	}
	if link == "" {
		return "<a:" + tag + attrs + "/>"
	}
	return "<a:" + tag + attrs + ">" + link + "</a:" + tag + ">"
}

func (r Run) xml(c *slideCtx) string {
	if r.Break {
		return `<a:br>` + r.rPr(c, "rPr") + `</a:br>`
	}
	if r.Field != "" {
		return `<a:fld id="{B6F15528-21DE-4FAA-801E-634DDDAF4B2B}" type="` + r.Field + `">` + r.rPr(c, "rPr") + `<a:t>` + esc(r.Text) + `</a:t></a:fld>`
	}
	return `<a:r>` + r.rPr(c, "rPr") + `<a:t>` + esc(r.Text) + `</a:t></a:r>`
}

func (p Paragraph) xml(c *slideCtx) string {
	var b strings.Builder
	b.WriteString("<a:p>")
	for _, r := range p.Runs {
		b.WriteString(r.xml(c))
	}
	b.WriteString("</a:p>")
	return b.String()
}

func paras(c *slideCtx, ps []Paragraph) string {
	if len(ps) == 0 {
		return `<a:p><a:endParaRPr lang="en-US"/></a:p>`
	}
	var b strings.Builder
	for _, p := range ps {
		b.WriteString(p.xml(c))
	}
	return b.String()
}

func esc(s string) string {
	var b strings.Builder
	if err := xml.EscapeText(&b, []byte(s)); err != nil {
		panic(err)
	}
	return b.String()
}

// slideCtx collects what a slide's shapes need from the package while the
// slide XML is written: shape ids and relationship ids.
type slideCtx struct {
	id   int // last shape id handed out; 1 is the spTree root group
	rels []rel
}

// rel returns the id of a slide relationship with this type and target,
// adding it the first time. rId1 is the slide layout.
func (c *slideCtx) rel(typ, target string, external bool) string {
	for _, r := range c.rels {
		if r.typ == typ && r.target == target && r.external == external {
			return r.id
		}
	}
	id := fmt.Sprintf("rId%d", len(c.rels)+2)
	c.rels = append(c.rels, rel{id, typ, target, external})
	return id
}

func (c *slideCtx) nextID() int {
	c.id++
	return c.id
}

// Shape is something that goes in a slide's shape tree. Build one with
// Placeholder, AlternateContent or Raw and add it with Slide.Add.
type Shape interface {
	xml(c *slideCtx) string
}

type placeholderShape struct {
	ph       PH
	lstStyle string
	paras    []Paragraph
}

func (s placeholderShape) xml(c *slideCtx) string {
	id := c.nextID()
	return fmt.Sprintf(`<p:sp><p:nvSpPr><p:cNvPr id="%d" name="Placeholder %d"/><p:cNvSpPr><a:spLocks noGrp="1"/></p:cNvSpPr>`+
		`<p:nvPr><p:ph%s/></p:nvPr></p:nvSpPr><p:spPr/><p:txBody><a:bodyPr/><a:lstStyle>%s</a:lstStyle>%s</p:txBody></p:sp>`,
		id, id, s.ph.attrs(), s.lstStyle, paras(c, s.paras))
}

// Placeholder returns a placeholder shape with the given paragraphs. Like a
// shape PowerPoint writes for a placeholder it has an empty p:spPr: no frame,
// no font size, everything inherited from the layout and master.
func Placeholder(ph PH, ps ...Paragraph) Shape {
	return placeholderShape{ph: ph, paras: ps}
}

type textBox struct {
	frame Frame
	paras []Paragraph
}

func (b textBox) xml(c *slideCtx) string {
	id := c.nextID()
	return fmt.Sprintf(`<p:sp><p:nvSpPr><p:cNvPr id="%d" name="TextBox %d"/><p:cNvSpPr txBox="1"/><p:nvPr/></p:nvSpPr>`+
		`<p:spPr><a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom><a:noFill/></p:spPr>`+
		`<p:txBody><a:bodyPr wrap="square" rtlCol="0"/><a:lstStyle/>%s</p:txBody></p:sp>`,
		id, id, b.frame.X, b.frame.Y, b.frame.W, b.frame.H, paras(c, b.paras))
}

// TextBox returns a free text box (not a placeholder) at the given frame.
func TextBox(frame Frame, ps ...Paragraph) Shape { return textBox{frame: frame, paras: ps} }

// PlaceholderWithStyle is Placeholder with an a:lstStyle of its own: lstStyle
// is the inner XML (a:lvl1pPr ... a:lvl9pPr), the shape's own list style that
// overrides the layout and master.
func PlaceholderWithStyle(ph PH, lstStyle string, ps ...Paragraph) Shape {
	return placeholderShape{ph: ph, lstStyle: lstStyle, paras: ps}
}

type alternateContent struct{ choice, fallback Shape }

func (a alternateContent) xml(c *slideCtx) string {
	var b strings.Builder
	b.WriteString(`<mc:AlternateContent>`)
	if a.choice != nil {
		b.WriteString(`<mc:Choice Requires="p14">` + a.choice.xml(c) + `</mc:Choice>`)
	}
	if a.fallback != nil {
		b.WriteString(`<mc:Fallback>` + a.fallback.xml(c) + `</mc:Fallback>`)
	}
	b.WriteString(`</mc:AlternateContent>`)
	return b.String()
}

// AlternateContent wraps shapes the way PowerPoint wraps content newer than
// the base schema: an mc:Choice holding choice (Requires="p14") and an
// mc:Fallback holding fallback. Either may be nil to omit that branch.
func AlternateContent(choice, fallback Shape) Shape {
	return alternateContent{choice: choice, fallback: fallback}
}

// Add appends shapes to the slide's shape tree, in z-order.
func (s *Slide) Add(shapes ...Shape) *Slide {
	s.shapes = append(s.shapes, shapes...)
	return s
}

// Placeholder adds a placeholder shape; see the function Placeholder.
func (s *Slide) Placeholder(ph PH, ps ...Paragraph) *Slide {
	return s.Add(Placeholder(ph, ps...))
}

// Title adds a title placeholder holding text.
func (s *Slide) Title(text string) *Slide {
	return s.Placeholder(PH{Type: "title"}, P(text))
}
