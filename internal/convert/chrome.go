package convert

import (
	"strings"

	"github.com/solarisjon/tuipresent/internal/pptx"
)

// Slide chrome: a script-made deck has no footer placeholders, so a tagline or a
// source line repeated at the foot of every slide is a plain text box. Text that
// repeats on several slides in the top or bottom tenth of the slide is chrome,
// not content, and is left out of the slides that guess their structure.
const (
	chromeMinSlides = 3    // slides that must repeat the text
	chromeBand      = 0.10 // the share of the slide's height, at the top and at the bottom, where chrome sits
)

// chromeText is a text that repeats in one band of several slides.
type chromeText struct {
	band   string // "top" or "bottom"
	text   string // as written on the first slide, spaces collapsed
	slides []int  // positions in the .pptx
}

// chromeKey is what identifies a text box as chrome: the band it lies in and its
// text with case and spacing ignored. ok is false for a box that is not in a
// band or holds no text.
func chromeKey(sh pptx.Shape) (key string, band, text string, ok bool) {
	if sh.Kind != pptx.ShapeTextBox || !sh.HasFrame {
		return "", "", "", false
	}
	switch {
	case sh.Frame.Y >= 1-chromeBand:
		band = "bottom"
	case sh.Frame.Y+sh.Frame.Height <= chromeBand:
		band = "top"
	default:
		return "", "", "", false
	}
	var parts []string
	for _, para := range sh.Paragraphs {
		parts = append(parts, paragraphText(para))
	}
	text = strings.Join(strings.Fields(strings.Join(parts, " ")), " ")
	if text == "" {
		return "", "", "", false
	}
	return band + "\x00" + strings.ToLower(text), band, text, true
}

// findChrome looks across the slides that guess their structure for text that
// repeats, and warns once for each. The result is consulted as the slides are
// written.
func (c *converter) findChrome() {
	found := map[string]*chromeText{}
	var order []string
	for i, s := range c.p.Slides {
		if s.Hidden || !usesFallback(s) {
			continue
		}
		seen := map[string]bool{}
		for _, sh := range s.Shapes {
			key, band, text, ok := chromeKey(sh)
			if !ok || seen[key] {
				continue
			}
			seen[key] = true
			ct, known := found[key]
			if !known {
				ct = &chromeText{band: band, text: text}
				found[key] = ct
				order = append(order, key)
			}
			ct.slides = append(ct.slides, i+1)
		}
	}
	c.chrome = map[string]bool{}
	for _, key := range order {
		ct := found[key]
		if len(ct.slides) < chromeMinSlides {
			continue
		}
		c.chrome[key] = true
		c.warn(ct.slides[0], "%q is repeated at the %s of %d slides and left out", ct.text, ct.band, len(ct.slides))
	}
}

// isChrome reports whether the text box is repeated chrome to leave out.
func (c *converter) isChrome(sh pptx.Shape) bool {
	key, _, _, ok := chromeKey(sh)
	return ok && c.chrome[key]
}
