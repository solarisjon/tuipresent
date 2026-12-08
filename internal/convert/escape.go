package convert

import (
	"fmt"
	"strings"
	"unicode"
)

// bodyEntities maps each character that must never reach markdown as itself
// to its replacement: a character reference that renders as that character,
// except the backslash, which is doubled (glamour strips the backslash from a
// decoded "\*", so an entity for it would not survive).
var bodyEntities = map[rune]string{
	'&':  "&amp;",
	'<':  "&lt;",
	'>':  "&gt;",
	'*':  "&#42;",
	'`':  "&#96;",
	'~':  "&#126;",
	'[':  "&#91;",
	']':  "&#93;",
	'\\': `\\`,
}

// EscapeBody makes s safe as one markdown paragraph or list item, as if it
// began a line. Newlines in s become spaces.
func EscapeBody(s string) string { return escapeMarkdown(s, false) }

// EscapeCell is EscapeBody for the text of one GFM table cell: it also
// escapes the pipe that would end the cell.
func EscapeCell(s string) string { return escapeMarkdown(s, true) }

// escapeMarkdown is the one implementation behind EscapeBody and EscapeCell.
func escapeMarkdown(s string, cell bool) string {
	rs := []rune(flatten(s))
	// A body line holds one text, so a doubled delimiter needs a partner in
	// it; a table row holds other cells, so any doubled delimiter might pair.
	minRuns := 2
	if cell {
		minRuns = 1
	}
	numeric := markDelimiters(rs, minRuns) // the runes to write as numeric entities
	if i := lineStartMarker(rs); i >= 0 {
		numeric[i] = true
	}
	autolinkStarts(rs, numeric)
	if cell {
		for i, r := range rs {
			numeric[i] = numeric[i] || r == '|' // a pipe would end the cell
		}
	}
	var sb strings.Builder
	for i, r := range rs {
		switch {
		case numeric[i]:
			sb.WriteString(fmt.Sprintf("&#%d;", r))
		case r == '_' && !(i > 0 && i+1 < len(rs) && isWordRune(rs[i-1]) && isWordRune(rs[i+1])):
			sb.WriteString("&#95;")
		case bodyEntities[r] != "":
			sb.WriteString(bodyEntities[r])
		default:
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// markDelimiters flags the runes of s that are doubled "==" or "++" runs which
// could pair into tuipresent's ==highlight== and ++underline++ marks: a run of
// two or more of the same character, when s holds at least minRuns such runs.
func markDelimiters(rs []rune, minRuns int) []bool {
	flags := make([]bool, len(rs))
	for _, c := range "=+" {
		var runs [][2]int
		for i := 0; i < len(rs); {
			j := i
			for j < len(rs) && rs[j] == c {
				j++
			}
			if j-i >= 2 {
				runs = append(runs, [2]int{i, j})
			}
			i = max(j, i+1)
		}
		if len(runs) < minRuns {
			continue
		}
		for _, run := range runs {
			for k := run[0]; k < run[1]; k++ {
				flags[k] = true
			}
		}
	}
	return flags
}

// lineStartMarker returns the index of the rune of rs that would make the
// line a block construct (heading, bullet, ordered item, thematic break,
// definition) and so must be escaped, or -1 when the line is plain prose.
// Each marker only counts when markdown would see it: a space, a tab or the
// end of the line follows, so "#1", "-5" and "3.14" are left alone.
// Characters that are escaped wherever they stand (* > ` ~ <) are not looked
// at here.
func lineStartMarker(rs []rune) int {
	if len(rs) == 0 {
		return -1
	}
	blankAt := func(i int) bool { return i >= len(rs) || rs[i] == ' ' || rs[i] == '\t' }
	switch r := rs[0]; {
	case r == '#':
		j := 0
		for j < len(rs) && rs[j] == '#' {
			j++
		}
		if blankAt(j) {
			return 0
		}
	case r == '-':
		if blankAt(1) || (len(rs) > 1 && rs[1] == '-') {
			return 0
		}
	case r == '+':
		if blankAt(1) {
			return 0
		}
	case r == ':':
		if blankAt(1) && len(rs) > 1 {
			return 0
		}
	case r >= '0' && r <= '9':
		j := 0
		for j < len(rs) && rs[j] >= '0' && rs[j] <= '9' {
			j++
		}
		if j < len(rs) && (rs[j] == '.' || rs[j] == ')') && blankAt(j+1) {
			return j
		}
	}
	return -1
}

// lineBreaks turns each line break into one space.
var lineBreaks = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ")

// flatten puts s on one line and drops the whitespace before its first
// character, so nothing is indented (four spaces would make a code block).
func flatten(s string) string {
	return strings.TrimLeft(lineBreaks.Replace(s), " \t")
}

// autolinkStarts flags the characters that let GFM link text on its own: the
// ":" of a scheme before "//", the "." of "www.", and the "@" of an email.
// Writing one as an entity leaves the text as it was and the link unmade.
func autolinkStarts(rs []rune, numeric []bool) {
	for i, r := range rs {
		switch {
		case r == ':' && i+2 < len(rs) && rs[i+1] == '/' && rs[i+2] == '/':
			numeric[i] = true
		case r == '.' && i >= 3 && string(rs[i-3:i]) == "www":
			numeric[i] = true
		case r == '@' && i > 0 && rs[i-1] != ' ' && rs[i-1] != '\t':
			numeric[i] = true
		}
	}
}

// EscapeTitle makes s safe as a slide title (the line above "===") or as the
// argument of a subtitle directive. Both are read by tuipresent's own inline
// parser, where only a backslash escapes. Newlines become spaces.
func EscapeTitle(s string) string {
	flat := flatten(s)
	if strings.TrimSpace(flat) == "---" {
		return `\---` // a line of exactly --- is front matter's delimiter
	}
	rs := []rune(flat)
	// A title is a line of the deck before it is a title: at its start "<!--"
	// would open a note or directive, and "![" would make an image line.
	opensComment, opensImage := strings.HasPrefix(flat, "<!--"), strings.HasPrefix(flat, "![")
	var sb strings.Builder
	for i, r := range rs {
		switch {
		case r == '\\' || r == '`' || r == '*':
			sb.WriteRune('\\')
		case (r == '~' || r == '=') && (i > 0 && rs[i-1] == r || i+1 < len(rs) && rs[i+1] == r):
			sb.WriteRune('\\') // part of a doubled ~~ or ==
		case r == '!' && (i == 1 && opensComment || i == 0 && opensImage):
			sb.WriteRune('\\')
		case r == '>' && i >= 2 && rs[i-1] == '-' && rs[i-2] == '-':
			sb.WriteRune('\\') // a "-->" would close a comment
		}
		sb.WriteRune(r)
	}
	return sb.String()
}

// EscapeNote makes s safe as the body of a speaker note, which tuipresent
// renders as markdown. s is paragraphs separated by blank lines; each is
// escaped like EscapeBody (so a "-->" becomes "--&gt;") and they are joined
// by one blank line. Line breaks inside a paragraph become spaces.
func EscapeNote(s string) string {
	var paras []string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			paras = append(paras, EscapeBody(strings.Join(cur, "\n")))
			cur = nil
		}
	}
	for _, line := range strings.Split(strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(s), "\n") {
		if strings.TrimSpace(line) == "" {
			flush()
		} else {
			cur = append(cur, line)
		}
	}
	flush()
	return strings.Join(paras, "\n\n")
}

// EscapeLinkDest makes a URL safe as the destination of a markdown link:
// spaces, parentheses, angle brackets, backslashes and control characters are
// percent-encoded, nothing else is touched. It is not entity-escaped: an entity
// in a destination would be decoded into a different address.
func EscapeLinkDest(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == ' ' || r == '(' || r == ')' || r == '<' || r == '>' || r == '\\' || r < 0x20 || r == 0x7f {
			fmt.Fprintf(&b, "%%%02X", r) // all of these are ASCII
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
