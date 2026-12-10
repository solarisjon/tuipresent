package convert

import (
	"math"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/solarisjon/tuipresent/internal/pptx"
)

// The fallback layer converts a slide that has no text placeholders (a deck
// made of free text boxes, as PptxGenJS, Canva or Google write them). With no
// placeholder to say what is the title, it guesses structure from font size and
// position (spec 5.3), and where it cannot guess it says so: the slide is
// refused, written as plain paragraphs in reading order, with one warning.

// Thresholds of the fallback layer. They are relative to the slide width W,
// the slide height H or the title's font size T, so a deck rescaled or in
// another aspect ratio is classified the same way. The starting values come
// from the prototype in the validation report R1 and are fitted to one deck:
// they are named so that they can be refitted.
const (
	// sameSize: font sizes within this share of the larger one are equal.
	sameSize = 0.05
	// xTol: two text boxes are in one column when their left edges, or their
	// centres, are within this share of W.
	xTol = 0.01
	// rowDY: boxes and groups are in one row when their tops are within this
	// share of their font size.
	rowDY = 0.25

	// glyphMin: a quotation mark this big (a share of H) opens a pull-quote.
	glyphMin = 0.10

	// eyebrowMaxRatio: an eyebrow is at most this share of T.
	eyebrowMaxRatio = 0.5
	// eyebrowGap: an eyebrow's top is less than this many T above the title's
	// top. Top to top, not box to box: a box taller than its text must not matter.
	eyebrowGap = 1.5
	// eyebrowDX: an eyebrow's left edge is within this share of W of the title's.
	eyebrowDX = 0.10
	// subMaxRatio: a subtitle is at most this share of T.
	subMaxRatio = 0.75
	// subGap: a subtitle's top is at most this many T below the title's top: the
	// title's line (about 1.2 T) and the spec's 0.6 T. Top to top, like eyebrowGap.
	subGap = 1.8

	// cardMaxArea: a filled rectangle behind text is a card only if it covers at
	// most this share of the slide (a background panel is not a card).
	cardMaxArea = 0.35
	// maxColumns is the most columns of groups tuipresent lays out in one layout
	// (they would not fit: 15 cells each at 80 columns); more groups are written
	// one after another.
	maxColumns = 4

	// markerMax: a bullet marker is a filled shape at most this share of H on a side.
	markerMax = 0.045
	// markerGap: a marker is at most this share of W from the line it marks.
	markerGap = 0.03

	// centredTop: a slide whose first text starts this far down (a share of H)
	// is centred. Top-anchored slides start near 0.09 H.
	centredTop = 0.20

	// overlapMin: two text boxes overlap when the part they share covers at
	// least this share of the smaller one. Boxes are often a little taller than
	// their text, so the lines of a stack touch by a few points; that is not it.
	overlapMin = 0.5

	// lineHeight: a line of text is this many times its font size tall.
	lineHeight = 1.2
	// glyphWidth: a character is this many times its font size wide, on
	// average. With lineHeight it estimates where each paragraph of a text box
	// starts: the box's frame says where its text begins, not where each of its
	// paragraphs does.
	glyphWidth = 0.5
)

// usesFallback reports whether a slide goes to the fallback layer: it has no
// text placeholder (the footer, date and slide number ones do not count) and
// it has text.
func usesFallback(s pptx.Slide) bool {
	hasTextBox := false
	for _, sh := range s.Shapes {
		switch sh.Kind {
		case pptx.ShapeTitle, pptx.ShapeCtrTitle, pptx.ShapeSubTitle, pptx.ShapeBody, pptx.ShapeObject:
			return false
		case pptx.ShapeTextBox:
			hasTextBox = hasTextBox || hasText(sh)
		}
	}
	return hasTextBox
}

// role is what the fallback layer decided an item is.
type role int

const (
	roleParagraph role = iota // not claimed: written in reading order
	roleTitle
	roleEyebrow
	roleSubtitle
	roleGlyph       // the big opening quotation mark: dropped
	roleQuote       // the text after it: an italic pull-quote
	roleAttribution // the first line after the quote: bold
	roleAfterQuote  // every other line after the quote: a paragraph
	roleBullet      // a line with a marker beside it: a list item
)

// textBox is a text box of the slide, in points. The paragraphs of a box are
// its items.
type textBox struct{ left, top, width, height float64 }

// placed is a shape of the slide, or an item: one non-blank paragraph of a text
// box. Positions are in points.
type placed struct {
	shape pptx.Shape
	// A shape's frame. An item has its box's left edge and width, and a top
	// estimated from the paragraphs before it in the box (see textItems).
	left, top, width, height float64
	box                      *textBox       // the text box of an item; nil for any other shape
	para                     pptx.Paragraph // the paragraph of an item
	text                     string         // the text of an item
	size                     float64        // the font size of an item
	role                     role
	row                      *columnRow // the row of columns the item is in, if any
}

func (p *placed) isText() bool { return p.box != nil }

// textItems are the items of a text box: one per non-blank paragraph (a typed
// bullet already read, see typedBullet), each with its own font size, in order. An item starts where the paragraphs before it end,
// each taking as many lines as its estimated width needs at the box's width.
func textItems(sh pptx.Shape, box *textBox) []*placed {
	var items []*placed
	top := box.top
	for _, para := range sh.Paragraphs {
		para = typedBullet(para)
		text := strings.TrimSpace(paragraphText(para))
		if text == "" {
			continue
		}
		items = append(items, &placed{shape: sh, box: box, para: para, text: text, size: para.Size,
			left: box.left, width: box.width, top: top})
		lines := math.Max(1, math.Ceil(float64(utf8.RuneCountInString(text))*glyphWidth*para.Size/box.width))
		top += para.Size * lineHeight * lines
	}
	return items
}

// fallbackChunk is the markdown of a slide without text placeholders, ending in
// a newline, and whether it carries speaker notes.
func (c *converter) fallbackChunk(s pptx.Slide, n int) (string, bool) {
	size := c.p.SlideSize
	var shapes []*placed
	for _, sh := range s.Shapes {
		switch sh.Kind {
		case pptx.ShapeTextBox, pptx.ShapePicture, pptx.ShapeTable, pptx.ShapeSkipped, pptx.ShapeDecoration, pptx.ShapeConnector:
			p := &placed{shape: sh, left: sh.Frame.X * size.Width, top: sh.Frame.Y * size.Height,
				width: sh.Frame.Width * size.Width, height: sh.Frame.Height * size.Height}
			if sh.Kind == pptx.ShapeTextBox {
				box := &textBox{left: p.left, top: p.top, width: p.width, height: p.height}
				if !offSlide(box, size) && !c.isChrome(sh) {
					shapes = append(shapes, textItems(sh, box)...)
				}
				continue
			}
			shapes = append(shapes, p)
		}
	}
	shapes = readingOrder(shapes)
	var w slideBlocks
	if reason := classify(shapes, size); reason != "" {
		c.warn(n, "%s, so the structure is not guessed; written as plain paragraphs in reading order", reason)
		for _, p := range shapes {
			p.role, p.row = roleParagraph, nil
		}
	} else if centred(shapes, size) {
		w.add("<!-- jump_to_middle -->")
	}
	for _, p := range shapes {
		if p.role == roleTitle {
			w.add(c.titleBlock(pptx.Shape{Paragraphs: []pptx.Paragraph{p.para}}, n)...)
		}
	}
	for _, p := range shapes {
		if p.role == roleEyebrow || p.role == roleSubtitle {
			w.add(subtitleBlocks([]pptx.Paragraph{p.para})...)
		}
	}
	var list listWriter
	var listBox *textBox         // the text box whose items the list being written holds
	emit := func(bs ...string) { // a list ends where another block starts
		w.body(append(list.finish(), bs...)...)
	}
	quoteWritten := false
	for _, p := range shapes {
		switch {
		case p.isText():
			if p.row != nil {
				if !p.row.written { // at its first item in reading order
					p.row.written = true
					emit()
					if p.row.plain {
						w.body(p.row.blocks()[0]...)
						continue
					}
					if w.resetPending { // a row right after a row: a spacer keeps them aligned
						w.body("&#8203;")
					}
					w.body(columnLayout(p.row.blocks())...)
					w.resetPending = true
				}
				continue
			}
			text := inlineMarkdown(p.para, EscapeBody, true)
			if strings.TrimSpace(text) == "" {
				continue
			}
			switch p.role {
			case roleParagraph, roleAfterQuote:
				if p.para.Bullet.Kind == pptx.BulletNone {
					emit(text)
					break
				}
				if p.box != listBox { // the lists of two text boxes stay apart
					emit()
				}
				list.item(p.para.Level, p.para.Bullet, text)
				listBox = p.box
			case roleQuote: // all of it, at its first item
				if !quoteWritten {
					quoteWritten = true
					var paras []pptx.Paragraph
					for _, q := range shapes {
						if q.role == roleQuote {
							paras = append(paras, q.para)
						}
					}
					emit(quoteBlocks(paras)...)
				}
			case roleAttribution:
				emit(boldBlocks([]pptx.Paragraph{p.para})...)
			case roleBullet:
				list.item(0, pptx.Bullet{Kind: pptx.BulletChar}, text)
			}
		case p.shape.Kind == pptx.ShapePicture:
			if line := c.pictureBlock(p.shape, n); line != "" {
				emit(line)
			}
		case p.shape.Kind == pptx.ShapeTable:
			if p.shape.Table != nil && len(p.shape.Table.Rows) > 0 {
				emit(tableBlock(p.shape.Table))
			}
		case p.shape.Kind == pptx.ShapeSkipped:
			c.warn(n, "%s skipped; tuipresent cannot show it", p.shape.SkipReason)
		}
	}
	emit()
	return w.chunk(s)
}

// offSlide reports whether the centre of a text box is off the slide. Such a box
// is not seen in the slide show; it is ignored.
func offSlide(b *textBox, slide pptx.Size) bool {
	cx, cy := b.left+b.width/2, b.top+b.height/2
	return cx < 0 || cx > slide.Width || cy < 0 || cy > slide.Height
}

// readingOrder sorts shapes top to bottom and, within a row, left to right. The
// items of one text box stay together, in order, wherever the box goes: they
// move as one unit placed by the box's frame. A row is the units whose tops are
// within rowDY of the font size of the topmost, so a box a point or two higher
// than its neighbour does not jump ahead of it.
func readingOrder(shapes []*placed) []*placed {
	var units [][]*placed
	unitOf := map[*textBox]int{}
	for _, p := range shapes {
		if p.box != nil {
			if i, ok := unitOf[p.box]; ok {
				units[i] = append(units[i], p)
				continue
			}
			unitOf[p.box] = len(units)
		}
		units = append(units, []*placed{p})
	}
	sort.SliceStable(units, func(i, j int) bool { return units[i][0].top < units[j][0].top })
	var out []*placed
	for start := 0; start < len(units); {
		end, size := start+1, 0.0
		for _, p := range units[start] {
			size = max(size, p.size)
		}
		for end < len(units) && units[end][0].top-units[start][0].top <= rowDY*size {
			end++
		}
		row := units[start:end]
		sort.SliceStable(row, func(i, j int) bool { return row[i][0].left < row[j][0].left })
		for _, u := range row {
			out = append(out, u...)
		}
		start = end
	}
	return out
}

// classify decides what the text boxes are, in reading order, and says why it
// cannot if the slide is one to refuse. It sets the roles and rows of shapes.
func classify(shapes []*placed, slide pptx.Size) (refusal string) {
	if sizesUnresolved(shapes) {
		return "a font size cannot be resolved"
	}
	for _, p := range shapes {
		if p.shape.Kind == pptx.ShapeConnector {
			return "the slide has connectors, so it is a diagram"
		}
	}
	claimQuote(shapes, slide)
	if overlapping(shapes) {
		return "text boxes overlap"
	}
	if refusal := claimHeading(shapes, slide); refusal != "" {
		return refusal
	}
	claimColumns(shapes, slide)
	claimBullets(shapes, slide)
	return ""
}

// overlapping reports whether two text boxes lie over each other. A box that
// holds only the dropped quotation mark of a quote is not counted.
func overlapping(shapes []*placed) bool {
	var boxes []*textBox
	dropped := map[*textBox]bool{} // boxes whose every item is the quotation mark
	for _, p := range shapes {
		if !p.isText() {
			continue
		}
		if _, seen := dropped[p.box]; !seen {
			boxes = append(boxes, p.box)
			dropped[p.box] = true
		}
		dropped[p.box] = dropped[p.box] && p.role == roleGlyph
	}
	for i, a := range boxes {
		for _, b := range boxes[i+1:] {
			if dropped[a] || dropped[b] {
				continue
			}
			w := min(a.left+a.width, b.left+b.width) - max(a.left, b.left)
			h := min(a.top+a.height, b.top+b.height) - max(a.top, b.top)
			smaller := min(a.width*a.height, b.width*b.height)
			if w > 0 && h > 0 && smaller > 0 && w*h >= overlapMin*smaller {
				return true
			}
		}
	}
	return false
}

// claimHeading finds the title, and the eyebrow or subtitle above or under it.
// Two texts of the title's size in different columns are a tie it will not break:
// it refuses the slide. Equal texts in one column are a stack and no title.
func claimHeading(shapes []*placed, slide pptx.Size) (refusal string) {
	var candidates []*placed
	largest := 0.0
	for _, p := range shapes {
		if p.isText() && p.role == roleParagraph && letterCount(p.text) >= 2 && !isNumeric(p.text) {
			candidates = append(candidates, p)
			largest = max(largest, p.size)
		}
	}
	var tied []*placed // the candidates of the largest size
	for _, p := range candidates {
		if equalSize(p.size, largest) {
			tied = append(tied, p)
		}
	}
	if len(tied) == 0 {
		return ""
	}
	for _, p := range tied[1:] {
		if !sameColumn(tied[0], p, slide) {
			return "two texts tie for the title"
		}
	}
	if len(tied) > 1 {
		return "" // a stack of equal lines: none of them is the title
	}
	title := tied[0]
	title.role = roleTitle
	var eyebrow *placed // the nearest eligible text above the title
	for _, p := range shapes {
		if p.isText() && p.role == roleParagraph && isCaps(p.text) && p.size <= eyebrowMaxRatio*title.size && p.top < title.top &&
			title.top-p.top < eyebrowGap*title.size && math.Abs(p.left-title.left) <= eyebrowDX*slide.Width &&
			(eyebrow == nil || p.top > eyebrow.top) {
			eyebrow = p
		}
	}
	if eyebrow != nil {
		eyebrow.role = roleEyebrow
		return "" // the eyebrow has the subtitle slot; the sentence under the title is a paragraph
	}
	for _, p := range shapes { // reading order: the first text under the title
		if p.isText() && p.role == roleParagraph && p.top-title.top > rowDY*title.size { // below the title's row
			if p.top-title.top <= subGap*title.size && p.size <= subMaxRatio*title.size && !isNumeric(p.text) && !inStack(p, shapes, slide) {
				p.role = roleSubtitle
			}
			break
		}
	}
	return ""
}

// claimBullets finds a list drawn with markers: small filled shapes (a dot, a
// square) right beside two or more lines of one font size. Those lines are list
// items; the markers themselves are never written.
func claimBullets(shapes []*placed, slide pptx.Size) {
	var markers []*placed
	for _, p := range shapes {
		if p.shape.Kind == pptx.ShapeDecoration && p.shape.HasFrame && p.shape.Filled &&
			p.width <= markerMax*slide.Height && p.height <= markerMax*slide.Height {
			markers = append(markers, p)
		}
	}
	var lines []*placed
	for _, p := range shapes {
		if !p.isText() || p.role != roleParagraph || p.row != nil {
			continue
		}
		for _, m := range markers {
			// To the left of the line, close to it, and level with the middle
			// of its first line: from half a line above to a line below the marker.
			gap, mid := p.left-(m.left+m.width), p.top+0.5*p.size
			if gap >= 0 && gap <= markerGap*slide.Width && mid >= m.top-0.5*p.size && mid <= m.top+m.height+p.size {
				lines = append(lines, p)
				break
			}
		}
	}
	if len(lines) < 2 {
		return
	}
	for _, l := range lines[1:] {
		if !equalSize(l.size, lines[0].size) {
			return
		}
	}
	for _, l := range lines {
		l.role = roleBullet
	}
}

// group is text that belongs together in one column: a card, or a stack of
// boxes that share a column edge or centre.
type group struct {
	items       []*placed // in reading order
	left, width float64   // where the group is
	top, bottom float64   // where it starts and ends
	size        float64   // its largest font size
}

// alignedWith reports whether two groups share a left edge or a centre, within
// xTol of the slide's width.
func (g group) alignedWith(h group, slide pptx.Size) bool {
	return aligned(g.left, g.width, h.left, h.width, slide)
}

// columnRow is a column layout: each column holds groups, from top to bottom.
// A row of a regular grid has one group per column. A plain one has a single
// column that is not laid out: its groups are just written one after another.
type columnRow struct {
	columns [][]group // left to right
	plain   bool
	written bool
}

// blocks are the blocks of each column of the row: the items of its groups in
// reading order by bands.
func (r *columnRow) blocks() [][]string {
	cells := make([][]string, len(r.columns))
	for i, col := range r.columns {
		for _, g := range col {
			cells[i] = append(cells[i], itemBlocks(inBands(g.items))...)
		}
	}
	return cells
}

// itemBlocks writes items as markdown blocks: consecutive list items of one text
// box form one list, every other item is a block of its own.
func itemBlocks(items []*placed) []string {
	var blocks []string
	var list listWriter
	var box *textBox
	for _, p := range items {
		text := inlineMarkdown(p.para, EscapeBody, true)
		switch {
		case strings.TrimSpace(text) == "":
		case p.para.Bullet.Kind != pptx.BulletNone:
			if p.box != box {
				blocks = append(blocks, list.finish()...)
			}
			list.item(p.para.Level, p.para.Bullet, text)
			box = p.box
		default:
			blocks = append(blocks, list.finish()...)
			blocks = append(blocks, text)
		}
	}
	return append(blocks, list.finish()...)
}

// claimColumns finds the groups of text (cards, or stacks of text boxes) that sit
// side by side and lays them out as columns, in this order. A grid with the same
// number of groups, two to four, in every row, aligned from row to row, is one
// column layout per row. Other groups whose left edges fall into at most
// maxColumns columns that are level with each other for part of their height and
// do not reach over each other are one column layout, each column holding its
// groups from top to bottom. Anything else (a stack of cards, a row of five, a
// staggered grid) is not laid out: the groups are written one after another in
// reading order by bands.
func claimColumns(shapes []*placed, slide pptx.Size) {
	var rest []*placed
	for _, p := range shapes {
		if p.isText() && p.role == roleParagraph {
			rest = append(rest, p)
		}
	}
	groups := cards(shapes, rest, slide)
	if len(groups) < 2 {
		groups = stacks(rest, slide)
	}
	if len(groups) < 2 {
		return
	}
	rows := rowsOf(groups)
	var layouts []*columnRow
	switch cols := columnsOf(groups, slide); {
	case isRegular(rows, slide):
		for _, row := range rows {
			r := &columnRow{}
			for _, g := range row {
				r.columns = append(r.columns, []group{g})
			}
			layouts = append(layouts, r)
		}
	case len(cols) <= maxColumns && sideBySide(cols) && apart(cols):
		layouts = append(layouts, &columnRow{columns: cols})
	default:
		layouts = append(layouts, &columnRow{columns: [][]group{inBandOrder(groups)}, plain: true})
	}
	for _, r := range layouts {
		for _, col := range r.columns {
			for _, g := range col {
				for _, p := range g.items {
					p.row = r
				}
			}
		}
	}
}

// isRegular reports whether rows of groups are a regular grid: every row has the
// same number of groups, from two to maxColumns, and the groups of each column
// line up from row to row.
func isRegular(rows [][]group, slide pptx.Size) bool {
	n := len(rows[0])
	if n < 2 || n > maxColumns {
		return false
	}
	for _, row := range rows[1:] {
		if len(row) != n {
			return false
		}
		for k, g := range row {
			if !g.alignedWith(rows[0][k], slide) {
				return false
			}
		}
	}
	return true
}

// inBandOrder puts groups in reading order by bands, as inBands does boxes.
func inBandOrder(groups []group) []group {
	ext := make([]extent, len(groups))
	for i, g := range groups {
		ext[i] = extent{top: g.top, bottom: g.bottom, left: g.left}
	}
	var out []group
	for _, i := range bandOrder(ext) {
		out = append(out, groups[i])
	}
	return out
}

// apart reports whether no group reaches over a group of another column: columns
// of groups that overlap across (a wide card over two narrow ones, a grid whose
// rows are shifted) are not aligned in columns.
func apart(cols [][]group) bool {
	for i, a := range cols {
		for _, b := range cols[i+1:] {
			for _, g := range a {
				for _, h := range b {
					if g.left < h.left+h.width && h.left < g.left+g.width {
						return false
					}
				}
			}
		}
	}
	return true
}

// sideBySide reports whether two groups in different columns are level with each
// other for part of their height. Columns whose groups never are, one starting
// below where the other ends, are a staircase, not columns.
func sideBySide(cols [][]group) bool {
	for i, a := range cols {
		for _, b := range cols[i+1:] {
			for _, g := range a {
				for _, h := range b {
					if g.top < h.bottom && h.top < g.bottom {
						return true
					}
				}
			}
		}
	}
	return false
}

// columnsOf clusters groups by left edge or centre (within xTol of the slide's
// width), the columns from left to right, each from top to bottom.
func columnsOf(groups []group, slide pptx.Size) [][]group {
	byLeft := slices.Clone(groups)
	sort.SliceStable(byLeft, func(i, j int) bool { return byLeft[i].left < byLeft[j].left })
	var cols [][]group
next:
	for _, g := range byLeft {
		for i := range cols {
			if g.alignedWith(cols[i][0], slide) {
				cols[i] = append(cols[i], g)
				continue next
			}
		}
		cols = append(cols, []group{g})
	}
	for _, col := range cols {
		sort.SliceStable(col, func(i, j int) bool { return col[i].top < col[j].top })
	}
	return cols
}

// cards groups text by the filled rectangle around it. A text box is in the
// smallest rectangle that holds its centre, and a rectangle with two or more
// paragraphs (of one text box or of several) is a card.
func cards(shapes, items []*placed, slide pptx.Size) []group {
	var panels []*placed
	for _, p := range shapes {
		sh := p.shape
		if sh.Kind == pptx.ShapeDecoration && sh.HasFrame && sh.Filled && (sh.Geometry == "rect" || sh.Geometry == "roundRect") &&
			p.width*p.height <= cardMaxArea*slide.Width*slide.Height {
			panels = append(panels, p)
		}
	}
	inside := map[*placed][]*placed{}
	for _, t := range items {
		cx, cy := t.box.left+t.box.width/2, t.box.top+t.box.height/2
		var best *placed
		for _, r := range panels {
			if cx >= r.left && cx <= r.left+r.width && cy >= r.top && cy <= r.top+r.height &&
				(best == nil || r.width*r.height < best.width*best.height) {
				best = r
			}
		}
		if best != nil {
			inside[best] = append(inside[best], t)
		}
	}
	var groups []group
	for _, r := range panels { // reading order
		if len(inside[r]) < 2 {
			continue
		}
		g := group{items: inside[r], left: r.left, width: r.width, top: r.top, bottom: r.top + r.height}
		for _, t := range g.items {
			g.size = max(g.size, t.size)
		}
		groups = append(groups, g)
	}
	return groups
}

// stacks groups items (in reading order) that are in one column, and keeps the
// groups of two or more: a lone item is a line of its own, not a column.
func stacks(items []*placed, slide pptx.Size) []group {
	var cols [][]*placed
next:
	for _, p := range items {
		for i := range cols {
			if sameColumn(cols[i][0], p, slide) {
				cols[i] = append(cols[i], p)
				continue next
			}
		}
		cols = append(cols, []*placed{p})
	}
	var groups []group
	for _, col := range cols {
		if len(col) < 2 {
			continue
		}
		g := group{items: col, left: col[0].left, width: col[0].width, top: col[0].top}
		for _, p := range col {
			g.size = max(g.size, p.size)
			g.bottom = max(g.bottom, p.box.top+p.box.height)
		}
		groups = append(groups, g)
	}
	return groups
}

// rowsOf puts groups whose tops are within rowDY of their font size into rows,
// each row from left to right. groups are in reading order.
func rowsOf(groups []group) [][]group {
	var rows [][]group
	for _, g := range groups {
		if n := len(rows); n > 0 && g.top-rows[n-1][0].top <= rowDY*rows[n-1][0].size {
			rows[n-1] = append(rows[n-1], g)
			continue
		}
		rows = append(rows, []group{g})
	}
	for _, row := range rows {
		sort.SliceStable(row, func(i, j int) bool { return row[i].left < row[j].left })
	}
	return rows
}

// claimQuote finds a pull-quote: an item whose whole text is one opening
// quotation mark, at least glyphMin of the slide's height tall. The mark is
// dropped, the next item with letters is the quote (with the items after it in
// its text box), and every text after that is claimed too, so that none of it can
// be taken for a title. The first text box after the quote is the attribution.
func claimQuote(shapes []*placed, slide pptx.Size) {
	for i, g := range shapes {
		if !g.isText() || !isOpeningQuote(g.text) || g.size < glyphMin*slide.Height {
			continue
		}
		for j := i + 1; j < len(shapes); j++ {
			if !shapes[j].isText() || letterCount(shapes[j].text) == 0 {
				continue
			}
			g.role = roleGlyph
			k := j
			for ; k < len(shapes) && shapes[k].box == shapes[j].box; k++ {
				shapes[k].role = roleQuote
			}
			var attribution *textBox
			for _, p := range shapes[k:] {
				if !p.isText() {
					continue
				}
				if attribution == nil {
					attribution = p.box
				}
				p.role = roleAfterQuote
				if p.box == attribution {
					p.role = roleAttribution
				}
			}
			return
		}
	}
}

// isOpeningQuote reports whether s is one opening quotation mark.
func isOpeningQuote(s string) bool {
	return s == "\"" || s == "“" || s == "‘" || s == "„" || s == "«"
}

// quoteBlocks writes a pull-quote: its text in curly quotes, as one italic span.
func quoteBlocks(paras []pptx.Paragraph) []string {
	var nonBlank []pptx.Paragraph
	for _, para := range paras {
		if strings.TrimSpace(paragraphText(para)) != "" {
			nonBlank = append(nonBlank, para)
		}
	}
	var blocks []string
	for i, para := range nonBlank {
		runs := make([]pptx.Run, 0, len(para.Runs)+2)
		if i == 0 {
			runs = append(runs, pptx.Run{Text: "“", Italic: true})
		}
		for _, r := range para.Runs {
			r.Italic = true
			runs = append(runs, r)
		}
		if i == len(nonBlank)-1 {
			runs = append(runs, pptx.Run{Text: "”", Italic: true})
		}
		blocks = append(blocks, inlineMarkdown(pptx.Paragraph{Runs: runs}, EscapeBody, true))
	}
	return blocks
}

// boldBlocks writes each non-blank paragraph in bold.
func boldBlocks(paras []pptx.Paragraph) []string {
	var blocks []string
	for _, para := range paras {
		if strings.TrimSpace(paragraphText(para)) == "" {
			continue
		}
		runs := make([]pptx.Run, len(para.Runs))
		for i, r := range para.Runs {
			r.Bold = true
			runs[i] = r
		}
		blocks = append(blocks, inlineMarkdown(pptx.Paragraph{Runs: runs}, EscapeBody, true))
	}
	return blocks
}

// inStack reports whether another item has the font size of p and is in its
// column: p is one line of a stack, not a line of its own.
func inStack(p *placed, shapes []*placed, slide pptx.Size) bool {
	for _, q := range shapes {
		if q != p && q.isText() && equalSize(p.size, q.size) && sameColumn(p, q, slide) {
			return true
		}
	}
	return false
}

// equalSize reports whether two font sizes are equal within sameSize.
func equalSize(a, b float64) bool { return math.Abs(a-b) <= sameSize*max(a, b) }

// sameColumn reports whether two text boxes share a left edge or a centre,
// within xTol of the slide's width.
func sameColumn(a, b *placed, slide pptx.Size) bool {
	return aligned(a.left, a.width, b.left, b.width, slide)
}

// aligned reports whether two things, given by left edge and width, share a left
// edge or a centre, within xTol of the slide's width.
func aligned(aLeft, aWidth, bLeft, bWidth float64, slide pptx.Size) bool {
	tol := xTol * slide.Width
	return math.Abs(aLeft-bLeft) <= tol || math.Abs(aLeft+aWidth/2-bLeft-bWidth/2) <= tol
}

// centred reports whether the topmost text on the slide starts at centredTop of
// its height or lower.
func centred(shapes []*placed, slide pptx.Size) bool {
	top, found := 0.0, false
	for _, p := range shapes {
		if p.isText() && (!found || p.top < top) {
			top, found = p.top, true
		}
	}
	return found && top >= centredTop*slide.Height
}

// numeric matches a number with an optional sign, currency, unit or plus: "01",
// "72%", "6.5 hrs", "$3k", "10+".
var numeric = regexp.MustCompile(`(?i)^[\s$€£+\-–~≈]*\d[\d.,]*\s*(%|x|×|k|m|b|hrs?|h|min|days?|weeks?)?\s*\+?$`)

func isNumeric(s string) bool { return numeric.MatchString(s) }

func letterCount(s string) int {
	n := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			n++
		}
	}
	return n
}

// isCaps reports whether s has at least three letters and no lower case one.
func isCaps(s string) bool {
	n := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			if !unicode.IsUpper(r) {
				return false
			}
			n++
		}
	}
	return n >= 3
}

// sizesUnresolved reports whether an item has a font size that could not be
// resolved (Paragraph.Size is 0).
func sizesUnresolved(shapes []*placed) bool {
	for _, p := range shapes {
		if p.isText() && p.size == 0 {
			return true
		}
	}
	return false
}
