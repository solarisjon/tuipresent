package convert

import (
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
)

// placed is a shape of the slide, with its position in points and, for a text
// box, its text and font size.
type placed struct {
	shape                    pptx.Shape
	left, top, width, height float64
	text                     string  // the paragraphs of a text box, joined by a space
	size                     float64 // the largest font size of a text box
	role                     role
}

func (p *placed) isText() bool { return p.shape.Kind == pptx.ShapeTextBox }

// fallbackChunk is the markdown of a slide without text placeholders, ending in
// a newline, and whether it carries speaker notes.
func (c *converter) fallbackChunk(s pptx.Slide, n int) (string, bool) {
	size := c.p.SlideSize
	var shapes []*placed
	for _, sh := range s.Shapes {
		switch sh.Kind {
		case pptx.ShapeTextBox, pptx.ShapePicture, pptx.ShapeTable, pptx.ShapeSkipped:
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
	if sizesUnresolved(shapes) {
		c.warn(n, "font sizes cannot be resolved, so the structure is not guessed; written as plain paragraphs in reading order")
	} else {
		classify(shapes, size)
		if centred(shapes, size) {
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
	}
	for _, p := range shapes {
		switch p.shape.Kind {
		case pptx.ShapeTextBox:
			switch p.role {
			case roleParagraph, roleAfterQuote:
				w.body(textBlocks(p.shape.Paragraphs)...)
			case roleQuote:
				w.body(quoteBlocks(p.shape.Paragraphs)...)
			case roleAttribution:
				w.body(boldBlocks(p.shape.Paragraphs)...)
			}
		case pptx.ShapePicture:
			if line := c.pictureBlock(p.shape, n); line != "" {
				w.body(line)
			}
		case pptx.ShapeTable:
			if p.shape.Table != nil && len(p.shape.Table.Rows) > 0 {
				w.body(tableBlock(p.shape.Table))
			}
		case pptx.ShapeSkipped:
			c.warn(n, "%s skipped; tuipresent cannot show it", p.shape.SkipReason)
		}
	}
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

// classify decides which text boxes are the title and the eyebrow. shapes are in
// reading order.
func classify(shapes []*placed, slide pptx.Size) {
	claimQuote(shapes, slide)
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
