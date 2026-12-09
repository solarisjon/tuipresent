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
	// Level is the lvl attribute of a:pPr (0 to 8); 0 writes none. It is
	// written as given, so a test can write an invalid one.
	Level int
	// PPr is the inner XML of a:pPr: the paragraph's own bullet and so on,
	// such as BuNone or BuAutoNum("arabicPeriod", 5).
	PPr  string
	Runs []Run
}

// Bullet settings for Paragraph.PPr.
const (
	// BuNone is <a:buNone/>: no bullet.
	BuNone = `<a:buNone/>`
)

// BuChar is a bullet character, <a:buChar char="..."/>.
func BuChar(char string) string {
	return `<a:buFont typeface="Arial"/><a:buChar char="` + esc(char) + `"/>`
}

// BuAutoNum is an automatic number, <a:buAutoNum type="..." startAt="..."/>:
// typ is "arabicPeriod", "alphaLcParenR", "romanUcPeriod" and so on. A
// startAt of 0 omits the attribute.
func BuAutoNum(typ string, startAt int) string {
	start := ""
	if startAt != 0 {
		start = fmt.Sprintf(` startAt="%d"`, startAt)
	}
	return `<a:buFont typeface="+mj-lt"/><a:buAutoNum type="` + typ + `"` + start + `/>`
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
	if p.Level != 0 || p.PPr != "" {
		lvl := ""
		if p.Level != 0 {
			lvl = fmt.Sprintf(` lvl="%d"`, p.Level)
		}
		b.WriteString("<a:pPr" + lvl + ">" + p.PPr + "</a:pPr>")
	}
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

type picture struct {
	ph       *PH
	frame    *Frame
	alt      string
	media    *Media
	svgMedia *Media
}

func (p picture) xml(c *slideCtx) string {
	id := c.nextID()
	descr := ""
	if p.alt != "" {
		descr = ` descr="` + esc(p.alt) + `"`
	}
	nvPr, lock := `<p:nvPr/>`, `<a:picLocks noChangeAspect="1"/>`
	if p.ph != nil {
		nvPr, lock = `<p:nvPr><p:ph`+p.ph.attrs()+`/></p:nvPr>`, `<a:picLocks noGrp="1" noChangeAspect="1"/>`
	}
	spPr := `<p:spPr/>`
	if p.frame != nil {
		spPr = fmt.Sprintf(`<p:spPr><a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></p:spPr>`,
			p.frame.X, p.frame.Y, p.frame.W, p.frame.H)
	}
	blip := `<a:blip r:embed="rId404"/>` // no such relationship
	if p.media != nil {
		blip = fmt.Sprintf(`<a:blip r:embed="%s"/>`, c.rel("image", "../media/"+p.media.name, false))
	}
	if p.svgMedia != nil {
		embed := "" // an SVG-only blip has no r:embed of its own
		if p.media != nil {
			embed = fmt.Sprintf(` r:embed="%s"`, c.rel("image", "../media/"+p.media.name, false))
		}
		blip = fmt.Sprintf(`<a:blip%s><a:extLst><a:ext uri="{96DAC541-7B7A-43D3-8B79-37D633B846F1}">`+
			`<asvg:svgBlip xmlns:asvg="http://schemas.microsoft.com/office/drawing/2016/SVG/main" r:embed="%s"/></a:ext></a:extLst></a:blip>`,
			embed, c.rel("image", "../media/"+p.svgMedia.name, false))
	}
	return fmt.Sprintf(`<p:pic><p:nvPicPr><p:cNvPr id="%d" name="Picture %d"%s/><p:cNvPicPr>%s</p:cNvPicPr>%s</p:nvPicPr>`+
		`<p:blipFill>%s<a:stretch><a:fillRect/></a:stretch></p:blipFill>%s</p:pic>`,
		id, id, descr, lock, nvPr, blip, spPr)
}

// Picture returns a p:pic at the given frame showing m, with alt text alt
// (the descr attribute; empty writes none).
func Picture(frame Frame, alt string, m *Media) Shape {
	return picture{frame: &frame, alt: alt, media: m}
}

// PicturePlaceholder returns a p:pic that is itself a placeholder (a picture
// dropped into a content placeholder). Like a placeholder it has an empty p:spPr.
func PicturePlaceholder(ph PH, alt string, m *Media) Shape {
	return picture{ph: &ph, alt: alt, media: m}
}

// PictureMissingImage returns a p:pic whose a:blip embeds a relationship id
// the slide does not have, as in a damaged file.
func PictureMissingImage(frame Frame, alt string) Shape {
	return picture{frame: &frame, alt: alt}
}

// PictureWithSVG returns a picture the way PowerPoint 2016 writes an inserted
// SVG: a:blip embeds the PNG fallback png, and an asvg:svgBlip extension
// inside it embeds the SVG itself. A nil png writes an SVG-only blip with no
// r:embed of its own, which is how PowerPoint stores some icons.
func PictureWithSVG(frame Frame, alt string, png, svg *Media) Shape {
	return picture{frame: &frame, alt: alt, media: png, svgMedia: svg}
}

// Cell is one table cell.
type Cell struct {
	Paragraphs []Paragraph
	// GridSpan and RowSpan (gridSpan, rowSpan) mark the cell that starts a
	// merged area; zero omits the attribute.
	GridSpan, RowSpan int
	// HMerge and VMerge (hMerge, vMerge) mark a cell that was merged into the
	// one to its left or above it. PowerPoint leaves those empty; a test may
	// give them text to check that a reader ignores it.
	HMerge, VMerge bool
}

// Row returns one table row of plain single-paragraph cells.
func Row(texts ...string) []Cell {
	cells := make([]Cell, len(texts))
	for i, t := range texts {
		cells[i] = Cell{Paragraphs: []Paragraph{P(t)}}
	}
	return cells
}

type table struct {
	frame Frame
	rows  [][]Cell
}

func (t table) xml(c *slideCtx) string {
	id := c.nextID()
	cols := 0
	for _, r := range t.rows {
		cols = max(cols, len(r))
	}
	var grid, trs strings.Builder
	for i := 0; i < cols; i++ {
		fmt.Fprintf(&grid, `<a:gridCol w="%d"/>`, t.frame.W/int64(max(cols, 1)))
	}
	for _, r := range t.rows {
		trs.WriteString(`<a:tr h="370840">`)
		for _, cell := range r {
			attrs := ""
			if cell.GridSpan != 0 {
				attrs += fmt.Sprintf(` gridSpan="%d"`, cell.GridSpan)
			}
			if cell.RowSpan != 0 {
				attrs += fmt.Sprintf(` rowSpan="%d"`, cell.RowSpan)
			}
			if cell.HMerge {
				attrs += ` hMerge="1"`
			}
			if cell.VMerge {
				attrs += ` vMerge="1"`
			}
			fmt.Fprintf(&trs, `<a:tc%s><a:txBody><a:bodyPr/><a:lstStyle/>%s</a:txBody><a:tcPr/></a:tc>`, attrs, paras(c, cell.Paragraphs))
		}
		trs.WriteString(`</a:tr>`)
	}
	return fmt.Sprintf(`<p:graphicFrame><p:nvGraphicFramePr><p:cNvPr id="%d" name="Table %d"/><p:cNvGraphicFramePr><a:graphicFrameLocks noGrp="1"/></p:cNvGraphicFramePr><p:nvPr/></p:nvGraphicFramePr>`+
		`<p:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></p:xfrm><a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/table">`+
		`<a:tbl><a:tblPr firstRow="1" bandRow="1"/><a:tblGrid>%s</a:tblGrid>%s</a:tbl></a:graphicData></a:graphic></p:graphicFrame>`,
		id, id, t.frame.X, t.frame.Y, t.frame.W, t.frame.H, grid.String(), trs.String())
}

// Table returns a table in a graphic frame at the given frame. Rows may be
// built with Row or from Cells directly.
func Table(frame Frame, rows ...[]Cell) Shape { return table{frame: frame, rows: rows} }

type graphicFrame struct {
	frame Frame
	uri   string
}

func (g graphicFrame) xml(c *slideCtx) string {
	id := c.nextID()
	return fmt.Sprintf(`<p:graphicFrame><p:nvGraphicFramePr><p:cNvPr id="%d" name="Content %d"/><p:cNvGraphicFramePr/><p:nvPr/></p:nvGraphicFramePr>`+
		`<p:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></p:xfrm><a:graphic><a:graphicData uri="%s"/></a:graphic></p:graphicFrame>`,
		id, id, g.frame.X, g.frame.Y, g.frame.W, g.frame.H, esc(g.uri))
}

// Graphic data URIs of the graphic frames a deck can hold besides tables.
const (
	ChartURI   = "http://schemas.openxmlformats.org/drawingml/2006/chart"
	DiagramURI = "http://schemas.openxmlformats.org/drawingml/2006/diagram" // SmartArt
	OLEURI     = "http://schemas.openxmlformats.org/presentationml/2006/ole"
)

// GraphicFrame returns a graphic frame whose a:graphicData has the given uri
// (ChartURI, DiagramURI, OLEURI, or anything) and no content.
func GraphicFrame(frame Frame, uri string) Shape { return graphicFrame{frame: frame, uri: uri} }

type group struct {
	frame, childSpace Frame
	children          []Shape
}

func (g group) xml(c *slideCtx) string {
	id := c.nextID()
	var kids strings.Builder
	for _, k := range g.children {
		kids.WriteString(k.xml(c))
	}
	return fmt.Sprintf(`<p:grpSp><p:nvGrpSpPr><p:cNvPr id="%d" name="Group %d"/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr><a:xfrm>`+
		`<a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/><a:chOff x="%d" y="%d"/><a:chExt cx="%d" cy="%d"/></a:xfrm></p:grpSpPr>%s</p:grpSp>`,
		id, id, g.frame.X, g.frame.Y, g.frame.W, g.frame.H,
		g.childSpace.X, g.childSpace.Y, g.childSpace.W, g.childSpace.H, kids.String())
}

// Group returns a p:grpSp. frame is where the group sits on its parent
// (a:off and a:ext) and childSpace is the coordinate space its children are
// written in (a:chOff and a:chExt). A child at childSpace's origin lands at
// frame's origin, and childSpace's size is stretched to frame's size.
func Group(frame, childSpace Frame, children ...Shape) Shape {
	return group{frame: frame, childSpace: childSpace, children: children}
}

type rawShape string

func (r rawShape) xml(*slideCtx) string { return string(r) }

// Raw returns a shape that is exactly this XML, which must be a complete
// element valid in a p:spTree (p:sp, p:cxnSp, ...). The p: a: r: mc: and p14:
// prefixes are declared on the slide.
func Raw(xml string) Shape { return rawShape(xml) }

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

// Rect returns a rectangle with no text at the given frame, filled with a
// solid color or, when filled is false, with no fill.
func Rect(frame Frame, filled bool) Shape { return rect{frame: frame, filled: filled} }

type rect struct {
	frame  Frame
	filled bool
}

func (r rect) xml(c *slideCtx) string {
	id := c.nextID()
	fill := `<a:noFill/>`
	if r.filled {
		fill = `<a:solidFill><a:srgbClr val="1F2937"/></a:solidFill>`
	}
	return fmt.Sprintf(`<p:sp><p:nvSpPr><p:cNvPr id="%d" name="Rectangle %d"/><p:cNvSpPr/><p:nvPr/></p:nvSpPr>`+
		`<p:spPr><a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom>%s</p:spPr></p:sp>`,
		id, id, r.frame.X, r.frame.Y, r.frame.W, r.frame.H, fill)
}

// Connector returns a straight connector (p:cxnSp, a line) at the given frame.
func Connector(frame Frame) Shape { return connector{frame: frame} }

type connector struct{ frame Frame }

func (n connector) xml(c *slideCtx) string {
	id := c.nextID()
	return fmt.Sprintf(`<p:cxnSp><p:nvCxnSpPr><p:cNvPr id="%d" name="Connector %d"/><p:cNvCxnSpPr/><p:nvPr/></p:nvCxnSpPr>`+
		`<p:spPr><a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="line"><a:avLst/></a:prstGeom></p:spPr></p:cxnSp>`,
		id, id, n.frame.X, n.frame.Y, n.frame.W, n.frame.H)
}
