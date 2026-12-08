package convert

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/solarisjon/tuipresent/internal/pptx"
)

// Thresholds of the fallback layer. They are relative to the slide width W,
// the slide height H or the title's font size T, so a deck rescaled or in
// another aspect ratio is classified the same way. The starting values come
// from the prototype in the validation report R1 and are fitted to one deck:
// they are named so that they can be refitted.
const (
	// glyphMin: a quotation mark this big (a share of H) opens a pull-quote.
	glyphMin = 0.10
	// rowDY: groups are in one row when their tops are within this share of
	// their font size.
	rowDY = 0.25
	// cardMaxArea: a filled rectangle behind text is a card only if it covers at
	// most this share of the slide (a background panel is not a card).
	cardMaxArea = 0.35
	// markerMax: a bullet marker is a filled shape at most this share of H on a side.
	markerMax = 0.045
	// markerGap: a marker is at most this share of W from the line it marks.
	markerGap = 0.03
	// maxColumns is the most column groups tuipresent lays out in one row; more
	// is refused (they would not fit, 15 cells each at 80 columns, and the
	// reading order is anyone's guess).
	maxColumns = 4
	// eyebrowMaxRatio: an eyebrow is at most this share of T.
	eyebrowMaxRatio = 0.5
	// eyebrowGap: an eyebrow's top is less than this many T above the title's
	// top. Top to top, not box to box: a box taller than its text must not matter.
	eyebrowGap = 1.5
	// sameSize: font sizes within this share of the larger one are equal.
	sameSize = 0.05
	// xTol: two text boxes are in one column when their left edges, or their
	// centres, are within this share of W.
	xTol = 0.01
	// subMaxRatio: a subtitle is at most this share of T.
	subMaxRatio = 0.75
	// subGap: a subtitle's top is at most this many T below the title's top: the
	// title's line (about 1.2 T) and the spec's 0.6 T. Top to top, like eyebrowGap.
	subGap = 1.8
	// eyebrowDX: an eyebrow's left edge is within this share of W of the title's.
	eyebrowDX = 0.10
	// centredTop: a slide whose first text starts this far down (a share of H)
	// is centred. Top-anchored slides start near 0.09 H.
	centredTop = 0.20
)

// The fallback layer converts a slide that has no text placeholders (a deck
// made of free text boxes, as PptxGenJS, Canva or Google write them). With no
// placeholder to say what is the title, it guesses structure from font size and
// position (spec 5.3), and where it cannot guess it says so.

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

// role is what the fallback layer decided a text box is.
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

// placed is a shape of the slide, with its position in points and, for a text
// box, its text and font size.
type placed struct {
	shape                    pptx.Shape
	left, top, width, height float64
	text                     string  // the paragraphs of a text box, joined by a space
	size                     float64 // the largest font size of a text box
	role                     role
	row                      *columnRow // the row of columns the text box is in, if any
}

func (p *placed) isText() bool { return p.shape.Kind == pptx.ShapeTextBox }

// fallbackChunk is the markdown of a slide without text placeholders, ending in
// a newline, and whether it carries speaker notes.
func (c *converter) fallbackChunk(s pptx.Slide, n int) (string, bool) {
	size := c.p.SlideSize
	var shapes []*placed
	for _, sh := range s.Shapes {
		switch sh.Kind {
		case pptx.ShapeTextBox, pptx.ShapePicture, pptx.ShapeTable, pptx.ShapeSkipped, pptx.ShapeDecoration:
			p := &placed{shape: sh, left: sh.Frame.X * size.Width, top: sh.Frame.Y * size.Height,
				width: sh.Frame.Width * size.Width, height: sh.Frame.Height * size.Height}
			if p.isText() {
				p.text, p.size = textAndSize(sh)
				if p.text == "" {
					continue
				}
			}
			shapes = append(shapes, p)
		}
	}
	sort.SliceStable(shapes, func(i, j int) bool {
		if shapes[i].top != shapes[j].top {
			return shapes[i].top < shapes[j].top
		}
		return shapes[i].left < shapes[j].left
	})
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
			w.add(c.titleBlock(p.shape, n)...)
		}
	}
	for _, p := range shapes {
		if p.role == roleEyebrow || p.role == roleSubtitle {
			w.add(subtitleBlocks(p.shape.Paragraphs)...)
		}
	}
	var list listWriter
	emit := func(bs ...string) { // a list ends where another block starts
		w.body(append(list.finish(), bs...)...)
	}
	for _, p := range shapes {
		switch p.shape.Kind {
		case pptx.ShapeTextBox:
			if p.row != nil {
				if !p.row.written { // at its first text box in reading order
					p.row.written = true
					emit()
					if w.resetPending { // a row right after a row: a spacer keeps them aligned
						w.body("&#8203;")
					}
					w.body(columnLayout(p.row.blocks())...)
					w.resetPending = true
				}
				continue
			}
			switch p.role {
			case roleParagraph, roleAfterQuote:
				emit(textBlocks(p.shape.Paragraphs)...)
			case roleQuote:
				emit(quoteBlocks(p.shape.Paragraphs)...)
			case roleAttribution:
				emit(boldBlocks(p.shape.Paragraphs)...)
			case roleBullet:
				for _, para := range p.shape.Paragraphs {
					if text := inlineMarkdown(para, EscapeBody, true); text != "" {
						list.item(0, pptx.Bullet{Kind: pptx.BulletChar}, text)
					}
				}
			}
		case pptx.ShapePicture:
			if line := c.pictureBlock(p.shape, n); line != "" {
				emit(line)
			}
		case pptx.ShapeTable:
			if p.shape.Table != nil && len(p.shape.Table.Rows) > 0 {
				emit(tableBlock(p.shape.Table))
			}
		case pptx.ShapeSkipped:
			c.warn(n, "%s skipped; tuipresent cannot show it", p.shape.SkipReason)
		}
	}
	emit()
	return w.chunk(s)
}

// textAndSize is the text of a text box (its non-blank paragraphs joined by a
// space) and its font size, the largest of its paragraphs.
func textAndSize(sh pptx.Shape) (string, float64) {
	var parts []string
	size := 0.0
	for _, para := range sh.Paragraphs {
		if t := strings.TrimSpace(paragraphText(para)); t != "" {
			parts = append(parts, t)
			size = max(size, para.Size)
		}
	}
	return strings.Join(parts, " "), size
}

// classify decides what the text boxes are, in reading order, and says why it
// cannot if the slide is one to refuse. It sets the roles and rows of shapes.
func classify(shapes []*placed, slide pptx.Size) (refusal string) {
	if sizesUnresolved(shapes) {
		return "a font size cannot be resolved"
	}
	claimQuote(shapes, slide)
	claimHeading(shapes, slide)
	if refusal := claimColumns(shapes, slide); refusal != "" {
		return refusal
	}
	claimBullets(shapes, slide)
	return ""
}

// claimHeading finds the title, and the eyebrow or subtitle above or under it.
func claimHeading(shapes []*placed, slide pptx.Size) {
	var title *placed
	for _, p := range shapes {
		if p.isText() && p.role == roleParagraph && letterCount(p.text) >= 2 && !isNumeric(p.text) && (title == nil || p.size > title.size) {
			title = p
		}
	}
	if title == nil {
		return
	}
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
		return // the eyebrow has the subtitle slot; the sentence under the title is a paragraph
	}
	for _, p := range shapes { // reading order: the first text under the title
		if p.isText() && p.role == roleParagraph && p.top > title.top {
			if p.top-title.top <= subGap*title.size && p.size <= subMaxRatio*title.size && !inStack(p, shapes, slide) {
				p.role = roleSubtitle
			}
			break
		}
	}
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

// group is text boxes that belong together in one column: a stack of boxes
// that share a column edge or centre.
type group struct {
	items     []*placed // in reading order
	left, top float64   // where the group starts
	size      float64   // its largest font size
}

// columnRow is a row of two to four groups, written as a column layout.
type columnRow struct {
	groups  []group // left to right
	written bool
}

// blocks are the blocks of each column of the row: its text boxes in reading
// order, each as paragraphs of its own.
func (r *columnRow) blocks() [][]string {
	cells := make([][]string, len(r.groups))
	for i, g := range r.groups {
		for _, p := range g.items {
			cells[i] = append(cells[i], textBlocks(p.shape.Paragraphs)...)
		}
	}
	return cells
}

// claimColumns finds the stacks of text boxes that sit side by side and puts
// each row of two to four of them in a columnRow. A slide whose stacks do not
// share one pattern of font sizes, or with a row of more than maxColumns, is
// refused.
func claimColumns(shapes []*placed, slide pptx.Size) (refusal string) {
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
		return ""
	}
	for _, g := range groups[1:] {
		if !sameTemplate(groups[0], g) {
			return "the column groups do not share one pattern of font sizes"
		}
	}
	for _, row := range rowsOf(groups) {
		if len(row) > maxColumns {
			return fmt.Sprintf("there are more than %d column groups in a row", maxColumns)
		}
		if len(row) < 2 {
			continue
		}
		r := &columnRow{groups: row}
		for _, g := range row {
			for _, p := range g.items {
				p.row = r
			}
		}
	}
	return ""
}

// cards groups text boxes by the filled rectangle around them. A text box is in
// the smallest rectangle that holds its centre, and a rectangle with two or more
// text boxes is a card.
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
		cx, cy := t.left+t.width/2, t.top+t.height/2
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
		g := group{items: inside[r], left: r.left, top: r.top}
		for _, t := range g.items {
			g.size = max(g.size, t.size)
		}
		groups = append(groups, g)
	}
	return groups
}

// stacks groups text boxes (in reading order) that are in one column, and keeps
// the groups of two or more: a lone box is a line of its own, not a column.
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
		g := group{items: col, left: col[0].left, top: col[0].top}
		for _, p := range col {
			g.size = max(g.size, p.size)
		}
		groups = append(groups, g)
	}
	return groups
}

// sameTemplate reports whether two groups have the same font sizes, box by box.
func sameTemplate(a, b group) bool {
	if len(a.items) != len(b.items) {
		return false
	}
	for i := range a.items {
		if !equalSize(a.items[i].size, b.items[i].size) {
			return false
		}
	}
	return true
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

// claimQuote finds a pull-quote: a text box whose whole text is one opening
// quotation mark, at least glyphMin of the slide's height tall. The mark is
// dropped, the next text with letters is the quote, and every text after that
// is claimed too, so that none of it can be taken for a title.
func claimQuote(shapes []*placed, slide pptx.Size) {
	for i, g := range shapes {
		if !g.isText() || !isOpeningQuote(g.text) || g.size < glyphMin*slide.Height {
			continue
		}
		for j := i + 1; j < len(shapes); j++ {
			if !shapes[j].isText() || letterCount(shapes[j].text) == 0 {
				continue
			}
			g.role, shapes[j].role = roleGlyph, roleQuote
			first := true
			for _, p := range shapes[j+1:] {
				if !p.isText() {
					continue
				}
				p.role = roleAfterQuote
				if first {
					p.role, first = roleAttribution, false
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

// inStack reports whether another text box has the font size of p and
// is in its column: p is one line of a stack, not a line of its own.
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
	tol := xTol * slide.Width
	return math.Abs(a.left-b.left) <= tol || math.Abs(a.left+a.width/2-b.left-b.width/2) <= tol
}

// centred reports whether the first text on the slide starts at centredTop of
// its height or lower.
func centred(shapes []*placed, slide pptx.Size) bool {
	for _, p := range shapes { // reading order: the first text box is the highest
		if p.isText() {
			return p.top >= centredTop*slide.Height
		}
	}
	return false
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

// sizesUnresolved reports whether a text box has text whose font size could not
// be resolved (Paragraph.Size is 0).
func sizesUnresolved(shapes []*placed) bool {
	for _, p := range shapes {
		if p.shape.Kind != pptx.ShapeTextBox {
			continue
		}
		for _, para := range p.shape.Paragraphs {
			if strings.TrimSpace(paragraphText(para)) != "" && para.Size == 0 {
				return true
			}
		}
	}
	return false
}
