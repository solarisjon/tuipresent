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
	for _, sh := range s.Shapes {
		switch sh.Kind {
		case pptx.ShapeSubTitle:
			if len(sh.Paragraphs) == 1 && ansi.StringWidth(paragraphText(sh.Paragraphs[0])) <= maxLineCells {
				blocks = append(blocks, "<!-- subtitle: "+EscapeTitle(paragraphText(sh.Paragraphs[0]))+" -->")
				break
			}
			for _, para := range sh.Paragraphs {
				blocks = append(blocks, EscapeBody(paragraphText(para)))
			}
		case pptx.ShapeBody, pptx.ShapeObject:
			blocks = append(blocks, textBlocks(sh.Paragraphs)...)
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
	var blocks, list []string
	flush := func() {
		if len(list) > 0 {
			blocks = append(blocks, strings.Join(list, "\n"))
			list = nil
		}
	}
	for _, para := range paras {
		text := EscapeBody(paragraphText(para))
		switch {
		case text == "":
		case para.Bullet.Kind != pptx.BulletNone:
			list = append(list, "* "+text)
		default:
			flush()
			blocks = append(blocks, text)
		}
	}
	flush()
	return blocks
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
