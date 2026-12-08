package convert

import (
	"strings"

	"github.com/solarisjon/tuipresent/internal/pptx"
)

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
	for _, s := range p.Slides {
		chunk, notes := slideChunk(s)
		chunks = append(chunks, chunk)
		res.Slides++
		if notes {
			res.Notes++
		}
	}
	res.Markdown = strings.Join(chunks, "\n<!-- end_slide -->\n\n")
	return res, nil
}

// slideChunk is the markdown of one slide, ending in a newline, and whether
// it carries speaker notes.
func slideChunk(s pptx.Slide) (string, bool) {
	var blocks []string
	for _, sh := range s.Shapes {
		if sh.Kind == pptx.ShapeTitle || sh.Kind == pptx.ShapeCtrTitle {
			blocks = append(blocks, EscapeTitle(paragraphText(sh.Paragraphs[0]))+"\n===")
		}
	}
	for _, sh := range s.Shapes {
		switch sh.Kind {
		case pptx.ShapeBody, pptx.ShapeObject:
			var items []string
			for _, para := range sh.Paragraphs {
				items = append(items, "* "+EscapeBody(paragraphText(para)))
			}
			blocks = append(blocks, strings.Join(items, "\n"))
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
