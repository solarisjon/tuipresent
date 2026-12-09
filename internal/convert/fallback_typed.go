package convert

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/solarisjon/tuipresent/internal/pptx"
)

// bulletGlyphs are the Unicode characters typed as a bullet.
const bulletGlyphs = "•●▪■◦‣∙"

// typedBullet reads a bullet that was typed as text. A paragraph with no real
// bullet whose text starts with a bullet glyph (one of bulletGlyphs, or an ASCII
// "-" or "*") and then whitespace is a list item: the glyph and the whitespace
// are dropped, the rest kept with its formatting, and the paragraph gets a
// bullet at level 0. A glyph that is the whole text is a bullet with nothing
// after it, so the paragraph ends up blank. Any other paragraph is returned as
// it is ("•no space" and "-5 degrees" are text). Both paths use it: the
// placeholder one and the fallback.
func typedBullet(para pptx.Paragraph) pptx.Paragraph {
	if para.Bullet.Kind != pptx.BulletNone {
		return para
	}
	text := paragraphText(para)
	glyph, size := utf8.DecodeRuneInString(text)
	next, _ := utf8.DecodeRuneInString(text[size:])
	switch {
	case strings.ContainsRune(bulletGlyphs, glyph):
		if text[size:] != "" && !unicode.IsSpace(next) {
			return para
		}
	case glyph == '-' || glyph == '*':
		if !unicode.IsSpace(next) {
			return para
		}
	default:
		return para
	}
	para.Runs = dropGlyph(para.Runs)
	para.Level = 0
	para.Bullet = pptx.Bullet{Kind: pptx.BulletChar}
	return para
}

// dropGlyph drops the first character of runs. The whitespace after it is
// leading whitespace now, which a paragraph's text never keeps.
func dropGlyph(runs []pptx.Run) []pptx.Run {
	out := slices.Clone(runs)
	for i := range out {
		if out[i].Text != "" { // a run can be empty
			_, size := utf8.DecodeRuneInString(out[i].Text)
			out[i].Text = out[i].Text[size:]
			break
		}
	}
	return out
}
