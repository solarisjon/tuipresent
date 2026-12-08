package convert

import (
	"sort"
	"strings"

	"github.com/solarisjon/tuipresent/internal/pptx"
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

// placed is a shape of the slide with its position in points.
type placed struct {
	shape     pptx.Shape
	top, left float64
}

// fallbackChunk is the markdown of a slide without text placeholders, ending in
// a newline, and whether it carries speaker notes.
func (c *converter) fallbackChunk(s pptx.Slide, n int) (string, bool) {
	size := c.p.SlideSize
	var shapes []placed
	for _, sh := range s.Shapes {
		switch sh.Kind {
		case pptx.ShapeTextBox, pptx.ShapePicture, pptx.ShapeTable, pptx.ShapeSkipped:
			shapes = append(shapes, placed{shape: sh, top: sh.Frame.Y * size.Height, left: sh.Frame.X * size.Width})
		}
	}
	var w slideBlocks
	if sizesUnresolved(shapes) {
		c.warn(n, "font sizes cannot be resolved, so the structure is not guessed; written as plain paragraphs in reading order")
	}
	sort.SliceStable(shapes, func(i, j int) bool {
		if shapes[i].top != shapes[j].top {
			return shapes[i].top < shapes[j].top
		}
		return shapes[i].left < shapes[j].left
	})
	for _, p := range shapes {
		switch p.shape.Kind {
		case pptx.ShapeTextBox:
			w.body(textBlocks(p.shape.Paragraphs)...)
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

// sizesUnresolved reports whether a text box has text whose font size could not
// be resolved (Paragraph.Size is 0).
func sizesUnresolved(shapes []placed) bool {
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
