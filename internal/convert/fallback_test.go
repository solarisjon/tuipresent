package convert_test

import (
	"math"
	"strings"
	"testing"

	"github.com/solarisjon/tuipresent/internal/convert"
	"github.com/solarisjon/tuipresent/internal/pptx/pptxtest"
)

// The fallback layer: slides with no text placeholders, whose structure is
// guessed from font size and position (spec 5.3). Every test builds slides with
// pptxtest in points (the sample geometry is written in points), converts them
// through convert.Deck and compares the Markdown with an exact string.

// emu is a length in points as EMU, the unit of the OOXML.
func emu(points float64) int64 { return int64(math.Round(points * 12700)) }

// frame is a frame given in points.
func frame(x, y, w, h float64) pptxtest.Frame {
	return pptxtest.Frame{X: emu(x), Y: emu(y), W: emu(w), H: emu(h)}
}

// sized is a one-run paragraph with a font size in points.
func sized(text string, size float64) pptxtest.Paragraph {
	return pptxtest.Runs(pptxtest.Run{Text: text, Size: int(math.Round(size * 100))})
}

// text is a free text box of one paragraph at a font size, positions in points.
func text(x, y, w, h, size float64, s string) pptxtest.Shape {
	return pptxtest.TextBox(frame(x, y, w, h), sized(s, size))
}

// bare is a free text box whose runs state no size.
func bare(x, y, w, h float64, s string) pptxtest.Shape {
	return pptxtest.TextBox(frame(x, y, w, h), pptxtest.P(s))
}

func TestSlideWhoseFontSizesCannotBeResolvedIsPlainParagraphsInReadingOrder(t *testing.T) {
	logo := pngBytes(1)
	d := pptxtest.New() // 960 x 540 pt
	d.NoDefaultTextStyle = true
	m := d.Media("logo.png", logo)
	// Added in z-order, which is not reading order.
	d.AddSlide("titleOnly").Add(
		bare(100, 400, 300, 40, "Bottom"),
		pptxtest.Table(frame(100, 300, 600, 60), pptxtest.Row("H1", "H2"), pptxtest.Row("a", "b")),
		pptxtest.Picture(frame(100, 150, 96, 96), "Logo", m),
		bare(600, 50, 200, 40, "Top right"),
		bare(100, 50, 200, 40, "Top left"),
	).Notes(pptxtest.P("Say hello."))

	res := convertDeck(t, d, convert.Options{AssetsDir: "a_assets"})

	want := `Top left

Top right

![image:width:10%](a_assets/image01.png)

| H1 | H2 |
|---|---|
| a | b |

Bottom

<!-- speaker_note:
Say hello.
-->
`
	if res.Markdown != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", res.Markdown, want)
	}
	if len(res.Warnings) != 1 || !strings.HasPrefix(res.Warnings[0], "slide 1: ") || !strings.Contains(res.Warnings[0], "font size") {
		t.Errorf("warnings = %q, want exactly one 'slide 1: ... font size ...'", res.Warnings)
	}
}

func TestABlankParagraphWithoutASizeDoesNotStopTheGuess(t *testing.T) {
	d := pptxtest.New()
	d.NoDefaultTextStyle = true
	d.AddSlide("titleOnly").Add(pptxtest.TextBox(frame(100, 50, 400, 80),
		sized("Sized text", 40), pptxtest.P("   ")))

	res := convertDeck(t, d, convert.Options{})

	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none: the only paragraph without a size has no text", res.Warnings)
	}
}
