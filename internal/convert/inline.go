package convert

import (
	"strings"
	"unicode"

	"github.com/solarisjon/tuipresent/internal/pptx"
)

// The formatting of a paragraph is written with these private-use runes while
// the paragraph is escaped, and turned into markdown markers afterwards. That
// lets the whole paragraph go through one escape call, so text split over
// several runs is escaped as the text it is. The runes are not used by any
// escaper rule; any in the source text are dropped first.
const (
	markBold      = '\ue100'
	markItalic    = '\ue101'
	markStrike    = '\ue102'
	markLinkOpen  = '\ue103'
	markLinkClose = '\ue104' // stands for "](destination)"
)

var markers = strings.NewReplacer(
	string(markBold), "**",
	string(markItalic), "*",
	string(markStrike), "~~",
	string(markLinkOpen), "[",
)

// inlineMarkdown writes a paragraph's runs as one line of markdown: bold,
// italic and strikethrough markers sit against the text they wrap, with any
// whitespace at the edges of a formatted stretch left outside them, and a line
// break is a space (tuipresent has no hard line breaks). With links false a
// link is written as its text only: glamour turns a link in a table cell into a
// footnote row.
func inlineMarkdown(para pptx.Paragraph, escape func(string) string, links bool) string {
	var b strings.Builder
	var dests []string
	for _, g := range linkGroups(para.Runs) {
		var inner strings.Builder
		for _, seg := range segments(g.runs) {
			core := strings.TrimFunc(seg.text, unicode.IsSpace)
			if core == "" || !seg.formatted() {
				inner.WriteString(seg.text)
				continue
			}
			lead := seg.text[:strings.Index(seg.text, core)]
			inner.WriteString(lead)
			seg.open(&inner)
			inner.WriteString(core)
			seg.close(&inner)
			inner.WriteString(seg.text[len(lead)+len(core):])
		}
		text := inner.String()
		core := strings.TrimFunc(text, unicode.IsSpace)
		if g.link == "" || core == "" || !links {
			b.WriteString(text)
			continue
		}
		lead := text[:strings.Index(text, core)]
		b.WriteString(lead)
		b.WriteRune(markLinkOpen)
		b.WriteString(core)
		b.WriteRune(markLinkClose)
		b.WriteString(text[len(lead)+len(core):])
		dests = append(dests, g.link)
	}
	out := markers.Replace(escape(b.String()))
	for _, dest := range dests {
		out = strings.Replace(out, string(markLinkClose), "]("+EscapeLinkDest(dest)+")", 1)
	}
	return strings.TrimRightFunc(out, unicode.IsSpace)
}

// linkGroup is consecutive runs that share a link ("" for text that is not one).
type linkGroup struct {
	link string
	runs []pptx.Run
}

func linkGroups(runs []pptx.Run) []linkGroup {
	var out []linkGroup
	for _, r := range runs {
		if n := len(out); n > 0 && out[n-1].link == r.Link {
			out[n-1].runs = append(out[n-1].runs, r)
			continue
		}
		out = append(out, linkGroup{link: r.Link, runs: []pptx.Run{r}})
	}
	return out
}

// segment is a stretch of text with one formatting.
type segment struct {
	text                 string
	bold, italic, strike bool
}

func (s segment) formatted() bool { return s.bold || s.italic || s.strike }

func (s segment) open(b *strings.Builder) {
	if s.strike {
		b.WriteRune(markStrike)
	}
	if s.bold {
		b.WriteRune(markBold)
	}
	if s.italic {
		b.WriteRune(markItalic)
	}
}

func (s segment) close(b *strings.Builder) {
	if s.italic {
		b.WriteRune(markItalic)
	}
	if s.bold {
		b.WriteRune(markBold)
	}
	if s.strike {
		b.WriteRune(markStrike)
	}
}

// segments merges adjacent runs that share a formatting.
func segments(runs []pptx.Run) []segment {
	var out []segment
	for _, r := range runs {
		seg := segment{text: r.Text, bold: r.Bold, italic: r.Italic, strike: r.Strike}
		if r.Break {
			seg = segment{text: " "}
		}
		seg.text = strings.Map(func(c rune) rune {
			if c >= markBold && c <= markLinkClose {
				return -1
			}
			return c
		}, seg.text)
		if n := len(out); n > 0 && out[n-1].bold == seg.bold && out[n-1].italic == seg.italic && out[n-1].strike == seg.strike {
			out[n-1].text += seg.text
			continue
		}
		out = append(out, seg)
	}
	return out
}
