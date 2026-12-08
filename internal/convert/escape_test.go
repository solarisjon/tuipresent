package convert

import "testing"

func TestEscapeBodyEscapesAmpersandAndAngleBrackets(t *testing.T) {
	got := EscapeBody("a & b < c > d")
	want := "a &amp; b &lt; c &gt; d"
	if got != want {
		t.Errorf("EscapeBody() = %q, want %q", got, want)
	}
}

// Characters that carry markdown meaning become numeric entities, which
// glamour decodes to the literal character (spec 5.7). Backslash escapes do
// not work for ~ and = and leak the {.faint} mark, so entities are used.
func TestEscapeBodyAsteriskBecomesEntity(t *testing.T) {
	got := EscapeBody("2*3*4")
	want := "2&#42;3&#42;4"
	if got != want {
		t.Errorf("EscapeBody() = %q, want %q", got, want)
	}
}

func TestEscapeBodyOtherMarkupCharactersBecomeEntities(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"backtick", "run `ls` now", "run &#96;ls&#96; now"},
		{"tilde", "~~gone~~", "&#126;&#126;gone&#126;&#126;"},
		{"brackets", "[x]: y", "&#91;x&#93;: y"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeBody(tt.in); got != tt.want {
				t.Errorf("EscapeBody(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// An underscore between two letters or digits cannot start emphasis, so it
// stays readable; anywhere else it becomes an entity.
func TestEscapeBodyUnderscoreOnlyEscapedOutsideWords(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"between letters", "snake_case", "snake_case"},
		{"between digits", "1_000", "1_000"},
		{"letter and digit", "x_1", "x_1"},
		{"emphasis", "_stress_", "&#95;stress&#95;"},
		{"after a word", "a_ b", "a&#95; b"},
		{"before a word", "a _b", "a &#95;b"},
		{"doubled", "a__b", "a&#95;&#95;b"},
		{"between non-ASCII letters", "größe_é", "größe_é"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeBody(tt.in); got != tt.want {
				t.Errorf("EscapeBody(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// tuipresent's ==highlight== and ++underline++ marks need a pair of doubled
// delimiters, so a lone "C++" stays readable and a pair is neutralised.
func TestEscapeBodyDoubledMarkDelimitersAreEscapedInPairs(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"highlight", "==x==", "&#61;&#61;x&#61;&#61;"},
		{"underline", "++x++", "&#43;&#43;x&#43;&#43;"},
		{"two C++ words", "C++ or C++", "C&#43;&#43; or C&#43;&#43;"},
		{"pair without a letter inside", "i++;j++", "i&#43;&#43;;j&#43;&#43;"},
		{"longer runs", "===x===", "&#61;&#61;&#61;x&#61;&#61;&#61;"},
		{"a lone C++", "C++", "C++"},
		{"a lone comparison", "a == b", "a == b"},
		{"single signs", "a=b and 1+1", "a=b and 1+1"},
		{"different delimiters do not pair", "== and ++", "== and ++"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeBody(tt.in); got != tt.want {
				t.Errorf("EscapeBody(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// A bullet, heading or list marker only has meaning at the start of a line
// and when a space follows, so "#1", "-5" and "+20%" stay readable.
func TestEscapeBodyEscapesLineStartMarkers(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"heading", "# Heading", "&#35; Heading"},
		{"deep heading", "### Heading", "&#35;## Heading"},
		{"bullet dash", "- item", "&#45; item"},
		{"bullet plus", "+ item", "&#43; item"},
		{"quote", "> quote", "&gt; quote"},
		{"callout", "> [!NOTE]", "&gt; &#91;!NOTE&#93;"},
		{"lone dash", "-", "&#45;"},
		{"lone hash", "#", "&#35;"},
		{"hashtag", "#1 priority", "#1 priority"},
		{"negative number", "-5 degrees", "-5 degrees"},
		{"growth", "+20% growth", "+20% growth"},
		{"dash inside", "a - b + c # d", "a - b + c # d"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeBody(tt.in); got != tt.want {
				t.Errorf("EscapeBody(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestEscapeBodyEscapesOrderedListAndRuleStarts(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"dot", "1. first", "1&#46; first"},
		{"paren", "1) first", "1&#41; first"},
		{"year", "2024. A good year", "2024&#46; A good year"},
		{"dot at end", "7.", "7&#46;"},
		{"rule", "---", "&#45;--"},
		{"spaced rule", "- - -", "&#45; - -"},
		{"two dashes", "-- note", "&#45;- note"},
		{"decimal", "3.14 is pi", "3.14 is pi"},
		{"version", "1.5x growth", "1.5x growth"},
		{"digits only", "2024 results", "2024 results"},
		{"dot inside", "see 1. above", "see 1. above"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeBody(tt.in); got != tt.want {
				t.Errorf("EscapeBody(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// Four or more leading spaces make markdown code, so leading whitespace is
// dropped (all of it: it is invisible in a paragraph anyway). Newlines become
// spaces, and what follows the whitespace is still checked as a line start.
func TestEscapeBodyFlattensNewlinesAndDropsLeadingWhitespace(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"four spaces", "    code", "code"},
		{"tab", "\tcode", "code"},
		{"two spaces", "  text", "text"},
		{"marker after indent", "   - item", "&#45; item"},
		{"newline", "line one\nline two", "line one line two"},
		{"windows newline", "a\r\nb", "a b"},
		{"old mac newline", "a\rb", "a b"},
		{"blank line", "a\n\nb", "a  b"},
		{"indent after newline", "a\n    - b", "a     - b"},
		{"leading newline", "\n# x", "&#35; x"},
		{"inner spaces kept", "a    b", "a    b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeBody(tt.in); got != tt.want {
				t.Errorf("EscapeBody(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// A pipe would end a GFM table cell, so EscapeCell turns it into an entity on
// top of everything EscapeBody does.
func TestEscapeCellEscapesPipe(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"pipe", "a|b", "a&#124;b"},
		{"pipes and markup", "x*y | z", "x&#42;y &#124; z"},
		{"plain", "Q&A", "Q&amp;A"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeCell(tt.in); got != tt.want {
				t.Errorf("EscapeCell(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestEscapeBodyLeavesPipeAlone(t *testing.T) {
	if got, want := EscapeBody("a | b"), "a | b"; got != want {
		t.Errorf("EscapeBody() = %q, want %q", got, want)
	}
}

// A raw fence would swallow every later end_slide in the deck (measured: one
// slide instead of two), so a run of backticks or tildes never survives.
func TestEscapeBodyNeverLeavesAFence(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"backticks", "```go", "&#96;&#96;&#96;go"},
		{"tildes", "~~~", "&#126;&#126;&#126;"},
		{"long run", "`````", "&#96;&#96;&#96;&#96;&#96;"},
		{"indented", "   ```", "&#96;&#96;&#96;"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeBody(tt.in); got != tt.want {
				t.Errorf("EscapeBody(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// Ordinary slide text is not touched: no smart-punctuation step exists, so
// quotes, dashes, symbols and non-Latin scripts pass through unchanged, and
// only the three characters HTML cares about are escaped.
func TestEscapeLeavesOrdinaryTextAlone(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"numbers", "Q3 revenue grew 50% year on year", "Q3 revenue grew 50% year on year"},
		{"code words", "C++ and a=b and snake_case", "C++ and a=b and snake_case"},
		{"typography", "“Curly quotes” — em dash · ellipsis…", "“Curly quotes” — em dash · ellipsis…"},
		{"punctuation", "price: $5, #1 (really) {ok} a/b; c, d! e?", "price: $5, #1 (really) {ok} a/b; c, d! e?"},
		{"scripts", "日本語のテキスト 🚀 größe", "日本語のテキスト 🚀 größe"},
		{"subscripts", "x_1 + y_2 = z", "x_1 + y_2 = z"},
		{"ampersand", "Q&A", "Q&amp;A"},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeBody(tt.in); got != tt.want {
				t.Errorf("EscapeBody(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// Found by the fuzz oracle (spec 5.7 does not list it): a line starting with
// ": " after a paragraph is a definition list in glamour, which swallows the
// colon and restyles the paragraph above as its term.
func TestEscapeBodyEscapesDefinitionColon(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"definition", ": meaning", "&#58; meaning"},
		{"tab", ":\tmeaning", "&#58;\tmeaning"},
		{"no space", ":colon", ":colon"},
		{"colon inside", "note: this", "note: this"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeBody(tt.in); got != tt.want {
				t.Errorf("EscapeBody(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// Found by the fuzz oracle (spec 5.7 says &#92;): glamour decodes entities and
// then strips the backslash from any decoded "\" plus punctuation, so an
// entity backslash before "*" would vanish. A doubled backslash is read as
// one literal backslash by both layers.
func TestEscapeBodyDoublesBackslash(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"path", `C:\temp`, `C:\\temp`},
		{"before markup", `\*`, `\\&#42;`},
		{"unc path", `\\server\share`, `\\\\server\\share`},
		{"at end", `a\`, `a\\`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeBody(tt.in); got != tt.want {
				t.Errorf("EscapeBody(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// Found by the fuzz oracle. GFM links bare URLs, "www." addresses and emails
// on its own, and glamour then goes wrong: an address whose percent escape is
// invalid ("http://x.com/100%") vanishes from the slide, and in a table cell
// a link is drawn as "text[1]" with a "[1]: ..." row added under the table.
// So the starts of all three are neutralised, in body text and in cells.
func TestEscapeNeutralisesAutolinks(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"https", "https://example.com/a", "https&#58;//example.com/a"},
		{"http in text", "see http://x.y now", "see http&#58;//x.y now"},
		{"ftp", "ftp://x.y", "ftp&#58;//x.y"},
		{"invalid percent escape", "http://x.com/100%", "http&#58;//x.com/100%"},
		{"www", "www.example.com", "www&#46;example.com"},
		{"email", "jon@example.com", "jon&#64;example.com"},
		{"time", "at 10:30, ratio 3:1", "at 10:30, ratio 3:1"},
		{"handle", "ask @jon", "ask @jon"},
		{"dots", "e.g. a.b", "e.g. a.b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeBody(tt.in); got != tt.want {
				t.Errorf("EscapeBody(%q) = %q, want %q", tt.in, got, tt.want)
			}
			if got := EscapeCell(tt.in); got != tt.want {
				t.Errorf("EscapeCell(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// Found by the fuzz oracle (corpus 8ca39dc44ac27474): a table row is one line,
// so a "++" in one cell pairs with a "++" in the next and both vanish. A cell
// cannot see its neighbours, so every doubled "==" or "++" in a cell is
// escaped, not only pairs.
func TestEscapeCellEscapesEveryDoubledMarkDelimiter(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"plus", "0++0", "0&#43;&#43;0"},
		{"C++", "C++", "C&#43;&#43;"},
		{"equals", "a == b", "a &#61;&#61; b"},
		{"single signs", "a=b and 1+1", "a=b and 1+1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeCell(tt.in); got != tt.want {
				t.Errorf("EscapeCell(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// Titles and subtitles go through tuipresent's own inline parser, not
// markdown: only a backslash escapes, and only ` * ~~ == and the backslash
// itself are syntax. Everything else, "&" included, stays as it is.
func TestEscapeTitleEscapesInlineSyntax(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"italic and bold", "*a* **b**", `\*a\* \*\*b\*\*`},
		{"code", "run `ls`", "run \\`ls\\`"},
		{"backslash", `C:\dir`, `C:\\dir`},
		{"strike", "~~x~~", `\~\~x\~\~`},
		{"highlight", "==x==", `\=\=x\=\=`},
		{"newline", "line one\nline two", "line one line two"},
		{"leading space", "   Title", "Title"},
		{"ampersand", "Q&A &amp; more", "Q&A &amp; more"},
		{"single tilde and equals", "~5 and a=b", "~5 and a=b"},
		{"other punctuation", "snake_case [x] #1 - 5 > 3 + 2! a.b | c", "snake_case [x] #1 - 5 > 3 + 2! a.b | c"},
		{"angle brackets", "x<y>z", "x<y>z"},
		{"plain", "C++ and 50%", "C++ and 50%"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeTitle(tt.in); got != tt.want {
				t.Errorf("EscapeTitle(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// A title is a line of the deck before it is a title: at the start of a line
// "<!--" opens a note or a directive and "![" an image, so the "!" is escaped.
// Spec 5.7 also has "-->" become "--\>" wherever it stands. The oracle shows
// the parser copes with a raw one in a subtitle argument, so this is the
// spec's caution, kept because arrows in slide text are rare in titles.
func TestEscapeTitleCannotBeTakenForADirectiveOrImage(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"note opener", "<!-- speaker_note: hidden", `<\!-- speaker_note: hidden`},
		{"directive", "<!-- pause -->", `<\!-- pause --\>`},
		{"image", "![a](b.png)", `\![a](b.png)`},
		{"comment end inside", "a --> b", `a --\> b`},
		{"long dash run", "x---->y", `x----\>y`},
		{"comment inside", "see <!-- this", "see <!-- this"},
		{"doctype", "<!DOCTYPE html>", "<!DOCTYPE html>"},
		{"exclamation", "Wow! ![x", "Wow! ![x"},
		{"arrow", "a -> b => c", "a -> b => c"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeTitle(tt.in); got != tt.want {
				t.Errorf("EscapeTitle(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// A speaker note is markdown paragraphs separated by blank lines, escaped like
// body text. The text sits between "<!-- speaker_note:" and "-->", so a "-->"
// in it would end the note and leak the rest onto the slide: it becomes
// "--&gt;" (spec 5.5), which the body rule for ">" already gives.
func TestEscapeNoteKeepsParagraphsAndEscapesEachOne(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"two paragraphs", "First point.\n\nSecond point.", "First point.\n\nSecond point."},
		{"wrapped paragraph", "line one\nline two\n\nnext", "line one line two\n\nnext"},
		{"windows newlines", "a\r\n\r\nb", "a\n\nb"},
		{"blank line with spaces", "a\n  \t\nb", "a\n\nb"},
		{"extra blank lines", "a\n\n\n\nb", "a\n\nb"},
		{"edge blank lines", "\n\na\n\n", "a"},
		{"comment end", "end --> here", "end --&gt; here"},
		{"comment end first", "--> x", "&#45;-&gt; x"}, // the line-start dash rule applies too
		{"directive", "<!-- end_slide -->", "&lt;!-- end_slide --&gt;"},
		{"markup per paragraph", "# one\n\n- two\n\n1. three", "&#35; one\n\n&#45; two\n\n1&#46; three"},
		{"empty", "", ""},
		{"only whitespace", "\n  \n", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeNote(tt.in); got != tt.want {
				t.Errorf("EscapeNote(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// A deck that starts with a line of exactly "---" opens front matter, and the
// next such line closes it, so two slides titled "---" would turn the deck
// into YAML. (Body text cannot do this: its leading dash is escaped.)
func TestEscapeTitleOfThreeDashesIsNotFrontMatter(t *testing.T) {
	title := EscapeTitle("---")
	deck := title + "\n===\n\nOne\n\n<!-- end_slide -->\n\n" + title + "\n===\n\nTwo\n"
	if err := Verify(deck, 2, 0); err != nil {
		t.Errorf("Verify(%q) = %v, want nil", deck, err)
	}
	if got, want := EscapeTitle("--- and more"), "--- and more"; got != want {
		t.Errorf("EscapeTitle() = %q, want %q", got, want)
	}
}

func TestEscapeLinkDest(t *testing.T) {
	cases := []struct{ in, want string }{
		{"https://example.com/spec?a=1&b=2#top", "https://example.com/spec?a=1&b=2#top"}, // nothing to change, & stays
		{"https://x.com/a b", "https://x.com/a%20b"},
		{"https://x.com/a(b)", "https://x.com/a%28b%29"},
		{"https://x.com/<a>", "https://x.com/%3Ca%3E"},
		{`https://x.com/a\b`, "https://x.com/a%5Cb"},
		{"https://x.com/a\nb\tc", "https://x.com/a%0Ab%09c"},
		{"https://x.com/100%25", "https://x.com/100%25"}, // an existing escape is left alone
		{"mailto:jane@example.com", "mailto:jane@example.com"},
		{"https://x.com/café", "https://x.com/café"},
	}
	for _, c := range cases {
		if got := EscapeLinkDest(c.in); got != c.want {
			t.Errorf("EscapeLinkDest(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
