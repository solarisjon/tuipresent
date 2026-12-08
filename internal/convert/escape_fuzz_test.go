package convert

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	"github.com/solarisjon/tuipresent/internal/deck"
	"github.com/solarisjon/tuipresent/internal/render"
	"github.com/solarisjon/tuipresent/internal/report"
)

// The escaper's oracle (spec section 8): whatever text goes in, a deck that
// holds its escaped form in each place the converter writes text must parse
// into exactly the slides written, with no directive acting, and the -dump
// rendering must show the input and nothing else, up to whitespace.
//
// The text is wrapped in neighbouring paragraphs (BEFORE, AFTER), because
// some constructs only act next to other text, such as a definition list
// that needs a paragraph to define.

const (
	oracleW = 200 // wide, so inputs of up to oracleMaxRunes never wrap
	oracleH = 40

	// 40 rather than 60: content is at most 110 cells wide, and the two-cell
	// row halves that, so a 58-character word wraps in its column.
	oracleMaxRunes = 40
)

// oracleContext is one place that escaped text is written, as one slide.
type oracleContext struct {
	name string
	// slide is the slide's markdown for input in.
	slide func(in string) string
	// block is what the slide's single Markdown block must contain, as the
	// parser reads it; empty when the slide has no body block to compare.
	block func(in string) string
	// title and subtitle give the slide fields the context legitimately
	// sets (nil: none); notes says whether it sets a speaker note.
	title, subtitle func(in string) string
	notes           bool
	// rows are the visible body rows the frame must show, given the
	// normalised input; the title block rows are checked separately.
	rows func(want string) []string
}

func oracleContexts() []oracleContext {
	return []oracleContext{
		{
			name:  "paragraph",
			slide: func(in string) string { return "BEFORE\n\n" + EscapeBody(in) + "\n\nAFTER" },
			block: func(in string) string { return "BEFORE\n\n" + EscapeBody(in) + "\n\nAFTER" },
			rows:  func(want string) []string { return []string{"BEFORE", want, "AFTER"} },
		},
		{
			name:  "list item",
			slide: func(in string) string { return "* BEFORE\n* " + EscapeBody(in) + "\n* AFTER" },
			block: func(in string) string { return "* BEFORE\n* " + EscapeBody(in) + "\n* AFTER" },
			rows:  func(want string) []string { return []string{"• BEFORE", "• " + want, "• AFTER"} },
		},
		{
			name:  "nested list item",
			slide: func(in string) string { return "* BEFORE\n  * " + EscapeBody(in) + "\n* AFTER" },
			block: func(in string) string { return "* BEFORE\n  * " + EscapeBody(in) + "\n* AFTER" },
			rows:  func(want string) []string { return []string{"• BEFORE", "• " + want, "• AFTER"} },
		},
		{
			name:  "numbered item",
			slide: func(in string) string { return "1. BEFORE\n2. " + EscapeBody(in) + "\n3. AFTER" },
			block: func(in string) string { return "1. BEFORE\n2. " + EscapeBody(in) + "\n3. AFTER" },
			rows:  func(want string) []string { return []string{"1. BEFORE", "2. " + want, "3. AFTER"} },
		},
		{
			name:  "bold paragraph",
			slide: func(in string) string { return "BEFORE\n\n**" + EscapeBody(strings.TrimSpace(in)) + "**\n\nAFTER" },
			block: func(in string) string { return "BEFORE\n\n**" + EscapeBody(strings.TrimSpace(in)) + "**\n\nAFTER" },
			rows:  func(want string) []string { return []string{"BEFORE", want, "AFTER"} },
		},
		{
			name:  "link text",
			slide: func(in string) string { return "BEFORE\n\n[" + EscapeBody(in) + "](https://example.com/x)\n\nAFTER" },
			block: func(in string) string { return "BEFORE\n\n[" + EscapeBody(in) + "](https://example.com/x)\n\nAFTER" },
			rows:  func(want string) []string { return []string{"BEFORE", want + " https://example.com/x", "AFTER"} },
		},
		{
			name: "table cell",
			slide: func(in string) string {
				return "BEFORE\n\n| H |\n|---|\n| " + EscapeCell(in) + " |\n\nAFTER"
			},
			block: func(in string) string {
				return "BEFORE\n\n| H |\n|---|\n| " + EscapeCell(in) + " |\n\nAFTER"
			},
			rows: func(want string) []string { return []string{"BEFORE", "H", ruleRow, want, "AFTER"} },
		},
		{
			name: "two table cells",
			slide: func(in string) string {
				c := EscapeCell(in)
				return "BEFORE\n\n| H | H |\n|---|---|\n| " + c + " | " + c + " |\n\nAFTER"
			},
			block: func(in string) string {
				c := EscapeCell(in)
				return "BEFORE\n\n| H | H |\n|---|---|\n| " + c + " | " + c + " |\n\nAFTER"
			},
			rows: func(want string) []string {
				return []string{"BEFORE", "H │ H", ruleRow, want + " │ " + want, "AFTER"}
			},
		},
		{
			name:  "title",
			slide: func(in string) string { return EscapeTitle(in) + "\n===\n\nBEFORE" },
			title: func(in string) string { return strings.TrimSpace(EscapeTitle(in)) },
			block: func(string) string { return "BEFORE" },
			rows:  func(want string) []string { return []string{want, ruleRow, "BEFORE"} },
		},
		{
			name:     "subtitle",
			slide:    func(in string) string { return "T\n===\n\n<!-- subtitle: " + EscapeTitle(in) + " -->\n\nBEFORE" },
			title:    func(string) string { return "T" },
			subtitle: func(in string) string { return strings.TrimSpace(EscapeTitle(in)) },
			block:    func(string) string { return "BEFORE" },
			rows:     func(want string) []string { return []string{"T", want, ruleRow, "BEFORE"} },
		},
		{
			name:  "speaker note",
			slide: func(in string) string { return "BEFORE\n\n<!-- speaker_note:\n" + EscapeNote(in) + "\n-->\n\nAFTER" },
			notes: true,
			block: func(string) string { return "BEFORE\n\n\nAFTER" },
			rows:  func(string) []string { return []string{"BEFORE", "AFTER"} },
		},
	}
}

// ruleRow stands for a horizontal rule (under a title or a table header),
// whatever its width: rowsMatch accepts any row of rule characters.
const ruleRow = "\x00rule"

// normalize collapses whitespace runs to one space and trims, the comparison
// the spec allows between input and rendering.
func normalize(s string) string { return strings.Join(strings.Fields(s), " ") }

// oracleInputOK reports whether in is inside the oracle's domain. The
// exclusions are properties of the renderer, not of the escaper:
//   - invalid UTF-8 and control characters are not text a slide can hold
//     (XML 1.0 forbids them), and markdown replaces NUL;
//   - U+E000..U+E00D are the private-use runes the renderer swaps in for its
//     ==, ++ and {.class} marks, so they cannot be told from a mark;
//   - text that starts with a combining mark or other zero-width character
//     has nothing to attach to, and the renderer's column arithmetic (the
//     list-item hanging indent cuts the line at a cell offset) drops it;
//   - inputs wider than oracleMaxRunes cells (tabs count four, wide
//     characters two) could wrap and move text between rows.
func oracleInputOK(in string) bool {
	if !utf8.ValidString(in) || utf8.RuneCountInString(in) > oracleMaxRunes {
		return false
	}
	// Tabs expand to four cells and wide characters take two.
	if ansi.StringWidth(strings.ReplaceAll(in, "\t", "    ")) > oracleMaxRunes {
		return false
	}
	for _, r := range in {
		switch {
		case r == '\n' || r == '\r' || r == '\t':
		case unicode.IsControl(r), r >= 0xE000 && r <= 0xE00D, r == 0xFFFD:
			return false
		}
	}
	first, _ := utf8.DecodeRuneInString(normalize(in))
	return normalize(in) != "" && !unicode.In(first, unicode.M, unicode.Cf)
}

// checkOracle fails t if in, written in every context, does not survive.
func checkOracle(t testing.TB, in string) {
	t.Helper()
	if !oracleInputOK(in) {
		return
	}
	ctxs := oracleContexts()
	want := normalize(in)
	slides := make([]string, len(ctxs))
	for i, c := range ctxs {
		slides[i] = c.slide(in)
	}
	src := strings.Join(slides, "\n\n<!-- end_slide -->\n\n")

	d, err := deck.Parse(src)
	if err != nil {
		t.Fatalf("input %q: deck does not parse: %v\n--- deck ---\n%s", in, err, src)
	}
	if len(d.Slides) != len(ctxs) {
		t.Fatalf("input %q: parsed %d slides, want %d\n--- deck ---\n%s", in, len(d.Slides), len(ctxs), src)
	}
	if len(d.Warnings) > 0 {
		t.Fatalf("input %q: parser warnings %q\n--- deck ---\n%s", in, d.Warnings, src)
	}
	r := render.New(d)
	frames := dumpFrames(d, r)
	for i, c := range ctxs {
		s := d.Slides[i]
		fail := func(format string, args ...any) {
			t.Helper()
			t.Fatalf("input %q, context %q: %s\n--- slide ---\n%s", in, c.name, fmt.Sprintf(format, args...), slides[i])
		}
		wantTitle, wantSubtitle := "", ""
		if c.title != nil {
			wantTitle = c.title(in)
		}
		if c.subtitle != nil {
			wantSubtitle = c.subtitle(in)
		}
		if s.Title != wantTitle || s.Subtitle != wantSubtitle {
			fail("title %q subtitle %q, want %q %q", s.Title, s.Subtitle, wantTitle, wantSubtitle)
		}
		if (len(s.Notes) > 0) != c.notes || len(s.Notes) > 1 {
			fail("notes %q, want notes=%v", s.Notes, c.notes)
		}
		if c.notes {
			// The notes view renders the notes as markdown.
			var lines []string
			for _, l := range r.Markdown(strings.Join(s.Notes, "\n\n"), 100) {
				lines = append(lines, ansi.Strip(l))
			}
			if got := normalize(strings.Join(lines, " ")); got != want {
				fail("note shows %q, want %q", got, want)
			}
		}
		if s.Steps != 1 || s.Centered || s.Transition != "" || s.Fade != "" || s.TitleStyle != "" || s.TitleSize != "" {
			fail("a directive acted: steps=%d centered=%v transition=%q fade=%q title_style=%q title_size=%q",
				s.Steps, s.Centered, s.Transition, s.Fade, s.TitleStyle, s.TitleSize)
		}
		if c.block != nil {
			if len(s.Blocks) != 1 || s.Blocks[0].Kind != deck.Markdown || strings.TrimSpace(s.Blocks[0].Text) != c.block(in) {
				fail("blocks %+v, want one Markdown block %q", s.Blocks, c.block(in))
			}
		}
		if wantRows := c.rows(want); !rowsMatch(frames[i], wantRows) {
			fail("rendered rows %q, want %q", frames[i], wantRows)
		}
	}
}

// dumpFrames renders d through report.Dump, as -dump does, and returns for
// each slide its visible body rows: ANSI stripped, trimmed, blank rows and
// the two footer rows dropped.
func dumpFrames(d *deck.Deck, r *render.Renderer) [][]string {
	var out bytes.Buffer
	report.Dump(&out, d, r, oracleW, oracleH)
	var frames [][]string
	var cur []string
	for _, line := range strings.Split(out.String(), "\n") {
		if strings.HasPrefix(line, "=== slide ") {
			if cur != nil {
				frames = append(frames, bodyRows(cur))
			}
			cur = []string{}
			continue
		}
		cur = append(cur, line)
	}
	return append(frames, bodyRows(cur))
}

// bodyRows keeps the non-blank rows of a frame's lines except its footer.
func bodyRows(lines []string) []string {
	if len(lines) > oracleH {
		lines = lines[:oracleH] // the newline Dump ends each frame with
	}
	lines = lines[:max(len(lines)-2, 0)]
	var rows []string
	for _, l := range lines {
		if l = normalize(ansi.Strip(l)); l != "" {
			rows = append(rows, l)
		}
	}
	return rows
}

func rowsMatch(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if want[i] == ruleRow {
			if strings.Trim(got[i], "─━┼") != "" {
				return false
			}
		} else if got[i] != want[i] {
			return false
		}
	}
	return true
}

// FuzzEscapeBody is the oracle for EscapeBody and EscapeCell. Its seeds run
// on every `go test`; `go test -fuzz=FuzzEscape ./internal/convert` explores.
func FuzzEscapeBody(f *testing.F) {
	for _, s := range seedInputs {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, in string) { checkOracle(t, in) })
}

// seedInputs holds every hazard R2 section 2 measured, so each is checked on
// every run: constructs that act at the start of a line, in the middle of
// text, or by swallowing the rest of the deck.
var seedInputs = []string{
	"plain words",
	"a & b < c > d",
	// fences: a raw one swallows every later end_slide
	"```", "```go", "````", "~~~", "~~~ text", "   ```", "`code` and ``double``",
	// comments and directives
	"-->", "a --> b", "<!-- pause -->", "<!-- speaker_note: hidden -->", "<!-- end_slide -->",
	"<!-- speaker_note:", "<!-- subtitle: x -->", "text <!-- x --> text", "<b>bold</b>", "x<y>z",
	// links, images, definitions
	"[x]: http://example.com", "![a](b)", "![image:width:50%](x.png)", "[link](http://x.y)",
	"[x]{.faint}", "[x]{.underline} and [y]{.curly}",
	// emphasis and marks
	"2*3*4", "*italic* and **bold**", "~~strike~~ ~x~", "_under_ __dunder__ snake_case",
	"==x==", "++x++", "a ==b== c ++d++", "i++;j++", "C++ and a == b",
	// line-start block constructs
	"---", "- - -", "***", "___", "===", "# heading", "## h", "#hashtag", "> quote", ">>",
	"- item", "-5", "+ item", "+1", "* item", "1. one", "1) one", "2024. year", "3.14",
	": definition", ":colon", "|a|b|", "| a | b |", "--|--", "a | b",
	// indentation
	"    four spaces", "\tTabbed", "  two spaces", "   - indented bullet", "    ```",
	// backslashes and entities
	`C:\dir\file`, `\*`, `\`, `a\`, `\n`, "&amp;", "&lt;b&gt;", "&#42;", "&copy; &nbsp;", "AT&T", "Q&A",
	// bare URLs and mixed text
	"http://example.com/a_b", "www.example.com", "see https://x.y/z.", "name@example.com",
	// whitespace and newlines
	"line one\nline two", "a\n\nb", "a\r\nb", "  lead and trail  ", "tab\tinside",
	// title, subtitle and note dialects: their own delimiters and what ends a comment
	"**", "***bold italic***", "`", "a`b`c", "~~~~", "a~~b~~c", "=", "====x", "a ==b", "<!--", "<!---->",
	"a<!-- b", "!", "![", `\>`, `--\>`, `\!`, "x -- y --> z -->", "--->", "<!-- speaker_note",
	"first\n\nsecond", "# one\n\n- two\n\n1. three",
	// non-ASCII
	"“quotes” — dash · ellipsis…", "日本語 🚀 größe",
}
