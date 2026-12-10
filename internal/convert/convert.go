package convert

import (
	"errors"
	"fmt"
	"math"
	"path"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/solarisjon/tuipresent/internal/pptx"
)

// maxLineCells is the widest title or subtitle written on one line. Titles
// never wrap in a tuipresent slide, and this fits an 80-column terminal.
const maxLineCells = 72

// Options are the settings of a conversion.
type Options struct {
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
	c.findChrome()
	for i, s := range p.Slides {
		if s.Hidden {
			c.warn(i+1, "hidden slide skipped")
			continue
		}
		chunk, notes := c.slideChunk(s, i+1)
		c.warnUndrawn(i + 1)
		chunks = append(chunks, chunk)
		res.Slides++
		res.Sources = append(res.Sources, i+1)
		if notes {
			res.Notes++
		}
	}
	if res.Slides == 0 {
		return Result{}, errors.New("no slides to convert")
	}
	res.Markdown = strings.Join(chunks, "\n<!-- end_slide -->\n\n")
	return res, nil
}

// converter carries what a conversion collects as it goes.
type converter struct {
	res    *Result
	p      *pptx.Presentation
	opt    Options
	assets map[pptx.ImageRef]string // image part -> file name, once it is written
	// undrawn are the pictures of the slide being converted that tuipresent
	// cannot draw, for one warning per format when the slide is done.
	undrawn []undrawnPicture
	// chrome are the texts repeated at the top or bottom of several slides, by
	// chromeKey, which the slides that guess their structure leave out.
	chrome map[string]bool
}

// undrawnPicture is a picture in a format tuipresent cannot draw.
type undrawnPicture struct {
	name   string // the asset's file name
	placed bool   // false for a small one, saved but left out of the deck
}

// iconMax is the largest share of the slide's width and height a picture can
// take and still be an icon. An icon tuipresent cannot draw is saved but not
// placed: a labelled box for each would bury the slide.
const iconMax = 0.12

// drawable are the image formats tuipresent can show.
var drawable = map[string]bool{"png": true, "jpg": true, "gif": true}

// warnUndrawn gives the slide at position n one warning for each format of
// picture that tuipresent cannot draw, and starts the next slide's list.
func (c *converter) warnUndrawn(n int) {
	var formats []string // by first use
	byFormat := map[string][]undrawnPicture{}
	seen := map[string]bool{}
	for _, u := range c.undrawn {
		if seen[u.name] {
			continue
		}
		seen[u.name] = true
		ext := strings.TrimPrefix(path.Ext(u.name), ".")
		if _, ok := byFormat[ext]; !ok {
			formats = append(formats, ext)
		}
		byFormat[ext] = append(byFormat[ext], u)
	}
	c.undrawn = nil
	for _, ext := range formats {
		c.warn(n, "%s", undrawnWarning(ext, byFormat[ext]))
	}
}

// undrawnWarning says which pictures of one format tuipresent cannot draw, and
// what became of them.
func undrawnWarning(ext string, pics []undrawnPicture) string {
	format := strings.ToUpper(ext) + " format"
	if ext == "bin" {
		format = "an unrecognised format"
	}
	var names []string
	small := 0
	for i, u := range pics {
		if i < 3 {
			names = append(names, u.name)
		}
		if !u.placed {
			small++
		}
	}
	list := strings.Join(names, ", ")
	if len(pics) > 3 {
		list += fmt.Sprintf(" and %d more", len(pics)-3)
	}
	if len(pics) == 1 {
		if small == 1 {
			return fmt.Sprintf("%s is in %s, which tuipresent cannot draw; it is small, so it is saved but not placed in the deck", list, format)
		}
		return fmt.Sprintf("%s is in %s, which tuipresent cannot draw; it is shown as a labelled box", list, format)
	}
	var fate []string
	if small > 0 {
		fate = append(fate, fmt.Sprintf("%d small ones are saved but not placed in the deck", small))
	}
	if placed := len(pics) - small; placed == 1 {
		fate = append(fate, "1 is shown as a labelled box")
	} else if placed > 1 {
		fate = append(fate, fmt.Sprintf("%d are shown as labelled boxes", placed))
	}
	return fmt.Sprintf("%d images are in %s, which tuipresent cannot draw (%s); %s", len(pics), format, list, strings.Join(fate, ", "))
}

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
	}
	if ext := strings.TrimPrefix(path.Ext(name), "."); !drawable[ext] {
		icon := sh.HasFrame && sh.Frame.Width <= iconMax && sh.Frame.Height <= iconMax
		c.undrawn = append(c.undrawn, undrawnPicture{name: name, placed: !icon})
		if icon {
			return ""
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
	note := EscapeNote(strings.Join(notes, "\n\n"))
	if note != "" {
		w.add("<!-- speaker_note:\n" + note + "\n-->")
	}
	return strings.Join(w.blocks, "\n\n") + "\n", note != ""
}

// subtitleBlocks writes a subtitle's paragraphs: the subtitle directive for one
// paragraph that fits on a line, else a paragraph each with its formatting and
// links. An empty subtitle (PowerPoint's title layout always has the placeholder)
// writes nothing.
func subtitleBlocks(paras []pptx.Paragraph) []string {
	var texts []pptx.Paragraph
	for _, para := range paras {
		if strings.TrimSpace(paragraphText(para)) != "" {
			texts = append(texts, para)
		}
	}
	if len(texts) == 1 && ansi.StringWidth(paragraphText(texts[0])) <= maxLineCells {
		return []string{"<!-- subtitle: " + EscapeTitle(paragraphText(texts[0])) + " -->"}
	}
	var blocks []string
	for _, para := range texts {
		blocks = append(blocks, inlineMarkdown(para, EscapeBody, true))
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
		para = typedBullet(para)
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
