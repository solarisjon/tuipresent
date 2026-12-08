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

// Run is one piece of text in a paragraph.
type Run struct {
	Text string
}

// Paragraph is an a:p. Build one with P or Runs.
type Paragraph struct {
	Runs []Run
}

// P returns a paragraph holding one plain run.
func P(text string) Paragraph { return Paragraph{Runs: []Run{{Text: text}}} }

func (r Run) xml() string {
	return `<a:r><a:rPr lang="en-US"/><a:t>` + esc(r.Text) + `</a:t></a:r>`
}

func (p Paragraph) xml() string {
	var b strings.Builder
	b.WriteString("<a:p>")
	for _, r := range p.Runs {
		b.WriteString(r.xml())
	}
	b.WriteString("</a:p>")
	return b.String()
}

func paras(ps []Paragraph) string {
	if len(ps) == 0 {
		return `<a:p><a:endParaRPr lang="en-US"/></a:p>`
	}
	var b strings.Builder
	for _, p := range ps {
		b.WriteString(p.xml())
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
// slide XML is written: relationship ids, and later, media.
type slideCtx struct {
	id int // last shape id handed out; 1 is the spTree root group
}

func (c *slideCtx) nextID() int {
	c.id++
	return c.id
}

type placeholderShape struct {
	ph    PH
	paras []Paragraph
}

func (s placeholderShape) xml(c *slideCtx) string {
	id := c.nextID()
	return fmt.Sprintf(`<p:sp><p:nvSpPr><p:cNvPr id="%d" name="Placeholder %d"/><p:cNvSpPr><a:spLocks noGrp="1"/></p:cNvSpPr>`+
		`<p:nvPr><p:ph%s/></p:nvPr></p:nvSpPr><p:spPr/><p:txBody><a:bodyPr/><a:lstStyle/>%s</p:txBody></p:sp>`,
		id, id, s.ph.attrs(), paras(s.paras))
}

// Placeholder adds a placeholder shape with the given paragraphs. Like a shape
// PowerPoint writes for a placeholder it has an empty p:spPr: no frame, no font
// size, everything inherited from the layout and master.
func (s *Slide) Placeholder(ph PH, ps ...Paragraph) *Slide {
	s.shapes = append(s.shapes, placeholderShape{ph: ph, paras: ps})
	return s
}

// Title adds a title placeholder holding text.
func (s *Slide) Title(text string) *Slide {
	return s.Placeholder(PH{Type: "title"}, P(text))
}
