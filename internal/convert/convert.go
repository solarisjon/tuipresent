package convert

import (
	"fmt"
	"math"
	"path"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"gopkg.in/yaml.v3"

	"github.com/solarisjon/tuipresent/internal/pptx"
)

// maxLineCells is the widest title or subtitle written on one line. Titles
// never wrap in a tuipresent slide, and this fits an 80-column terminal.
const maxLineCells = 72

// Options are the settings of a conversion.
type Options struct {
	// Theme is written into the front matter when it is not empty.
	Theme string
	// AssetsDir is the directory part of every image reference, relative to
	// the deck, for example "deck_assets".
	AssetsDir string
}

// Asset is an image the deck refers to.
type Asset struct {
	Name string // file name, such as image01.png
	Data []byte
}

// Result is a converted deck.
type Result struct {
	Markdown string
	Assets   []Asset
	Warnings []string // "slide N: ..." lines, N the slide's position in the .pptx
	Slides   int      // slides in Markdown
	Notes    int      // slides in Markdown that carry speaker notes
	// Sources[i] is the position in the .pptx (1-based, hidden slides counted) of
	// slide i+1 of Markdown.
	Sources []int
}

// Deck converts a presentation into a tuipresent deck.
func Deck(p *pptx.Presentation, opt Options) (Result, error) {
	var res Result
	var chunks []string
	c := &converter{res: &res, p: p, opt: opt, assets: map[pptx.ImageRef]string{}}
	for i, s := range p.Slides {
		if s.Hidden {
			c.warn(i+1, "hidden slide skipped")
			continue
		}
		chunk, notes := c.slideChunk(s, i+1)
		chunks = append(chunks, chunk)
		res.Slides++
		res.Sources = append(res.Sources, i+1)
		if notes {
			res.Notes++
		}
	}
	res.Markdown = frontMatter(opt.Theme) + strings.Join(chunks, "\n<!-- end_slide -->\n\n")
	return res, nil
}

// frontMatter is the deck's front matter: only the theme, and nothing at all
// without one. The YAML encoder quotes a theme file path that needs it.
func frontMatter(theme string) string {
	if theme == "" {
		return ""
	}
	y, err := yaml.Marshal(map[string]string{"theme": theme})
	if err != nil { // a string map cannot fail to encode
		return ""
	}
	return "---\n" + string(y) + "---\n\n"
}

// converter carries what a conversion collects as it goes.
type converter struct {
	res    *Result
	p      *pptx.Presentation
	opt    Options
	assets map[pptx.ImageRef]string // image part -> file name, once it is written
}

// drawable are the image formats tuipresent can show.
var drawable = map[string]bool{"png": true, "jpg": true, "gif": true}

// pictureBlock is the image line for a picture, or "" if it has no image to
// show. Each image part becomes one asset, numbered in order of first use. The
// width comes from the picture's frame on the slide, as a share of the slide's
// width, so a small icon stays small; a picture that inherits its frame from the
// layout has none, and is drawn as large as the slide allows.
func (c *converter) pictureBlock(sh pptx.Shape, n int) string {
	if sh.Picture == nil || sh.Picture.Ref == "" {
		c.warn(n, "picture skipped; its image is missing from the file")
		return ""
	}
	name, ok := c.assets[sh.Picture.Ref]
	if !ok {
		data, ext, err := c.p.Image(sh.Picture.Ref)
		if err != nil {
			c.warn(n, "picture skipped; its image could not be read: %v", err)
			return ""
		}
		if ext == "other" {
			ext = "bin"
		}
		name = fmt.Sprintf("image%02d.%s", len(c.res.Assets)+1, ext)
		c.assets[sh.Picture.Ref] = name
		c.res.Assets = append(c.res.Assets, Asset{Name: name, Data: data})
		if !drawable[ext] {
			c.warn(n, "%s is not a PNG, JPEG or GIF; tuipresent shows it as a labelled box", name)
		}
	}
	alt := ""
	if sh.HasFrame {
		pct := min(max(int(math.Round(sh.Frame.Width*100)), 10), 100)
		alt = fmt.Sprintf("image:width:%d%%", pct)
	}
	return "![" + alt + "](" + path.Join(c.opt.AssetsDir, name) + ")"
}

// warn records a warning for the slide at position n in the .pptx.
func (c *converter) warn(n int, format string, args ...any) {
	c.res.Warnings = append(c.res.Warnings, fmt.Sprintf("slide %d: ", n)+fmt.Sprintf(format, args...))
}

// slideChunk is the markdown of the slide at position n in the .pptx, ending
// in a newline, and whether it carries speaker notes.
func (c *converter) slideChunk(s pptx.Slide, n int) (string, bool) {
	if usesFallback(s) {
		return c.fallbackChunk(s, n)
	}
	var w slideBlocks
	if s.Layout == pptx.LayoutTitle || s.Layout == pptx.LayoutSectionHeader {
		w.add("<!-- jump_to_middle -->")
	}
	for _, sh := range s.Shapes {
		if sh.Kind == pptx.ShapeTitle || sh.Kind == pptx.ShapeCtrTitle {
			w.add(c.titleBlock(sh, n)...)
		}
	}
	cols := columnGroups(s)
	body := w.body
	for i, sh := range s.Shapes {
		switch sh.Kind {
		case pptx.ShapeSubTitle:
			body(subtitleBlocks(sh.Paragraphs)...)
		case pptx.ShapePicture:
			if line := c.pictureBlock(sh, n); line != "" {
				body(line)
			}
		case pptx.ShapeTable:
			if sh.Table != nil && len(sh.Table.Rows) > 0 {
				body(tableBlock(sh.Table))
			}
		case pptx.ShapeSkipped:
			c.warn(n, "%s skipped; tuipresent cannot show it", sh.SkipReason)
		case pptx.ShapeBody, pptx.ShapeObject, pptx.ShapeTextBox:
			if first, inColumns := cols.at(i); inColumns {
				if first {
					body(cols.blocks(s)...)
					w.resetPending = true
				}
				break
			}
			body(textBlocks(sh.Paragraphs)...)
		}
	}
	return w.chunk(s)
}

// slideBlocks collects the markdown blocks of one slide, in order.
type slideBlocks struct {
	blocks []string
	// resetPending is set once a column layout is written: the next body block
	// is preceded by a reset_layout, and the slide's end is not.
	resetPending bool
}

// add appends blocks that are not body content (the jump_to_middle directive,
// the title).
func (w *slideBlocks) add(bs ...string) { w.blocks = append(w.blocks, bs...) }

// body appends body blocks. A column layout still open is reset first, but only
// when there is something to follow it.
func (w *slideBlocks) body(bs ...string) {
	if len(bs) > 0 && w.resetPending {
		w.blocks = append(w.blocks, "<!-- reset_layout -->")
		w.resetPending = false
	}
	w.blocks = append(w.blocks, bs...)
}

// chunk finishes the slide with its speaker note, if it has one: the markdown,
// ending in a newline, and whether the slide carries notes.
func (w *slideBlocks) chunk(s pptx.Slide) (string, bool) {
	var notes []string
	for _, para := range s.Notes {
		notes = append(notes, paragraphText(para))
	}
	if note := EscapeNote(strings.Join(notes, "\n\n")); note != "" {
		w.add("<!-- speaker_note:\n" + note + "\n-->")
	}
	return strings.Join(w.blocks, "\n\n") + "\n", len(s.Notes) > 0
}

// subtitleBlocks writes a subtitle's paragraphs: the subtitle directive for one
// paragraph that fits on a line, else a paragraph each.
func subtitleBlocks(paras []pptx.Paragraph) []string {
	if len(paras) == 1 && ansi.StringWidth(paragraphText(paras[0])) <= maxLineCells {
		return []string{"<!-- subtitle: " + EscapeTitle(paragraphText(paras[0])) + " -->"}
	}
	var blocks []string
	for _, para := range paras {
		blocks = append(blocks, EscapeBody(paragraphText(para)))
	}
	return blocks
}

// titleBlock is the setext title of a slide, or nothing for an empty title, or
// a bold paragraph for a title too wide to stay on one line (titles never wrap).
func (c *converter) titleBlock(sh pptx.Shape, n int) []string {
	var parts []string
	for _, para := range sh.Paragraphs {
		parts = append(parts, paragraphText(para))
	}
	text := strings.TrimSpace(strings.Join(parts, " "))
	switch {
	case text == "":
		c.warn(n, "empty title; the slide has no title")
		return nil
	case ansi.StringWidth(text) > maxLineCells:
		c.warn(n, "title is wider than %d cells and a title never wraps; written as a bold paragraph", maxLineCells)
		return []string{"**" + EscapeBody(text) + "**"}
	}
	return []string{EscapeTitle(text) + "\n==="}
}

// textBlocks writes paragraphs as markdown blocks: consecutive paragraphs
// with a bullet form one list, every other paragraph is a block of its own.
func textBlocks(paras []pptx.Paragraph) []string {
	var blocks []string
	var list listWriter
	for _, para := range paras {
		text := inlineMarkdown(para, EscapeBody, true)
		switch {
		case strings.TrimSpace(text) == "":
		case para.Bullet.Kind != pptx.BulletNone:
			list.item(para.Level, para.Bullet, text)
		default:
			blocks = append(blocks, list.finish()...)
			blocks = append(blocks, text)
		}
	}
	return append(blocks, list.finish()...)
}

// paragraphText is the text of a paragraph's runs, a line break being a space.
func paragraphText(para pptx.Paragraph) string {
	var b strings.Builder
	for _, r := range para.Runs {
		if r.Break {
			b.WriteByte(' ')
			continue
		}
		b.WriteString(r.Text)
	}
	return b.String()
}

// columns are the body placeholders of a slide that become columns: each
// column holds the shapes at the listed positions in Slide.Shapes.
type columns [][]int

// columnGroups finds the columns of a two-content or comparison layout: two
// body placeholders with text become two columns, and the four of a comparison
// layout (a heading and its content on each side) become two columns of two.
// Anything else is not laid out in columns.
func columnGroups(s pptx.Slide) columns {
	if s.Layout != pptx.LayoutTwoObject && s.Layout != pptx.LayoutComparison {
		return nil
	}
	var at []int
	for i, sh := range s.Shapes {
		if (sh.Kind == pptx.ShapeBody || sh.Kind == pptx.ShapeObject) && hasText(sh) {
			at = append(at, i)
		}
	}
	switch {
	case len(at) == 2:
		return columns{{at[0]}, {at[1]}}
	case len(at) == 4 && s.Layout == pptx.LayoutComparison:
		return columns{{at[0], at[1]}, {at[2], at[3]}}
	}
	return nil
}

// at reports whether the shape at position i is in a column, and whether it is
// the first one (where the whole column layout is written).
func (c columns) at(i int) (first, in bool) {
	for n, col := range c {
		for _, j := range col {
			if j == i {
				return n == 0 && col[0] == i, true
			}
		}
	}
	return false, false
}

// blocks writes the column layout.
func (c columns) blocks(s pptx.Slide) []string {
	cells := make([][]string, len(c))
	for n, col := range c {
		for _, j := range col {
			cells[n] = append(cells[n], textBlocks(s.Shapes[j].Paragraphs)...)
		}
	}
	return columnLayout(cells)
}

// columnLayout writes a row of columns of equal width, the blocks of cell n
// being column n.
func columnLayout(cells [][]string) []string {
	widths := strings.TrimSuffix(strings.Repeat("1, ", len(cells)), ", ")
	out := []string{"<!-- column_layout: [" + widths + "] -->"}
	for n, cell := range cells {
		out = append(out, fmt.Sprintf("<!-- column: %d -->", n))
		out = append(out, cell...)
	}
	return out
}

func hasText(sh pptx.Shape) bool {
	for _, para := range sh.Paragraphs {
		if strings.TrimSpace(paragraphText(para)) != "" {
			return true
		}
	}
	return false
}

// tableBlock writes a table as a pipe table whose first row is the header. The
// paragraphs of a cell are joined by a space, and a cell merged into another is
// empty.
func tableBlock(t *pptx.Table) string {
	width := 0
	for _, row := range t.Rows {
		width = max(width, len(row))
	}
	var lines []string
	for r, row := range t.Rows {
		cells := make([]string, width)
		for i, cell := range row {
			var parts []string
			for _, para := range cell.Paragraphs {
				if text := inlineMarkdown(para, EscapeCell, false); text != "" {
					parts = append(parts, text)
				}
			}
			cells[i] = strings.Join(parts, " ")
		}
		lines = append(lines, "| "+strings.Join(cells, " | ")+" |")
		if r == 0 {
			lines = append(lines, "|"+strings.Repeat("---|", width))
		}
	}
	return strings.Join(lines, "\n")
}
