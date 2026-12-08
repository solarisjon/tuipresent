package convert

import (
	"fmt"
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
}

// Deck converts a presentation into a tuipresent deck.
func Deck(p *pptx.Presentation, opt Options) (Result, error) {
	var res Result
	var chunks []string
	c := &converter{res: &res}
	for i, s := range p.Slides {
		chunk, notes := c.slideChunk(s, i+1)
		chunks = append(chunks, chunk)
		res.Slides++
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
type converter struct{ res *Result }

// warn records a warning for the slide at position n in the .pptx.
func (c *converter) warn(n int, format string, args ...any) {
	c.res.Warnings = append(c.res.Warnings, fmt.Sprintf("slide %d: ", n)+fmt.Sprintf(format, args...))
}

// slideChunk is the markdown of the slide at position n in the .pptx, ending
// in a newline, and whether it carries speaker notes.
func (c *converter) slideChunk(s pptx.Slide, n int) (string, bool) {
	var blocks []string
	if s.Layout == pptx.LayoutTitle || s.Layout == pptx.LayoutSectionHeader {
		blocks = append(blocks, "<!-- jump_to_middle -->")
	}
	for _, sh := range s.Shapes {
		if sh.Kind == pptx.ShapeTitle || sh.Kind == pptx.ShapeCtrTitle {
			blocks = append(blocks, c.titleBlock(sh, n)...)
		}
	}
	cols := columnGroups(s)
	resetPending := false
	body := func(bs ...string) {
		if len(bs) > 0 && resetPending {
			blocks = append(blocks, "<!-- reset_layout -->")
			resetPending = false
		}
		blocks = append(blocks, bs...)
	}
	for i, sh := range s.Shapes {
		switch sh.Kind {
		case pptx.ShapeSubTitle:
			if len(sh.Paragraphs) == 1 && ansi.StringWidth(paragraphText(sh.Paragraphs[0])) <= maxLineCells {
				body("<!-- subtitle: " + EscapeTitle(paragraphText(sh.Paragraphs[0])) + " -->")
				break
			}
			for _, para := range sh.Paragraphs {
				body(EscapeBody(paragraphText(para)))
			}
		case pptx.ShapeBody, pptx.ShapeObject, pptx.ShapeTextBox:
			if first, inColumns := cols.at(i); inColumns {
				if first {
					body(cols.blocks(s)...)
					resetPending = true
				}
				break
			}
			body(textBlocks(sh.Paragraphs)...)
		}
	}
	var notes []string
	for _, para := range s.Notes {
		notes = append(notes, paragraphText(para))
	}
	if note := EscapeNote(strings.Join(notes, "\n\n")); note != "" {
		blocks = append(blocks, "<!-- speaker_note:\n"+note+"\n-->")
	}
	return strings.Join(blocks, "\n\n") + "\n", len(s.Notes) > 0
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
		text := inlineMarkdown(para, EscapeBody)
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
	widths := strings.TrimSuffix(strings.Repeat("1, ", len(c)), ", ")
	out := []string{"<!-- column_layout: [" + widths + "] -->"}
	for n, col := range c {
		out = append(out, fmt.Sprintf("<!-- column: %d -->", n))
		for _, j := range col {
			out = append(out, textBlocks(s.Shapes[j].Paragraphs)...)
		}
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
