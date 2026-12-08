package convert

import (
	"fmt"
	"strings"
	"unicode"
)

// bodyEntities maps each character that must not reach markdown as itself to
// the entity that renders as that character.
var bodyEntities = map[rune]string{
	'&':  "&amp;",
	'<':  "&lt;",
	'>':  "&gt;",
	'*':  "&#42;",
	'`':  "&#96;",
	'~':  "&#126;",
	'[':  "&#91;",
	']':  "&#93;",
	'\\': "&#92;",
}

// EscapeBody makes s safe as one markdown paragraph or list item, as if it
// began a line. Newlines in s become spaces.
func EscapeBody(s string) string { return escapeMarkdown(s, false) }

// EscapeCell is EscapeBody for the text of one GFM table cell: it also
// escapes the pipe that would end the cell.
func EscapeCell(s string) string { return escapeMarkdown(s, true) }

func escapeMarkdown(s string, cell bool) string {
	rs := []rune(flatten(s))
	marks := markDelimiters(rs)
	start := lineStartMarker(rs)
	var sb strings.Builder
	for i, r := range rs {
		switch {
		case marks[i], i == start, cell && r == '|':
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
// two or more of the same character, when s holds at least two such runs.
func markDelimiters(rs []rune) []bool {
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
		if len(runs) < 2 {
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
// Characters that are always escaped (* _ > ` ~ <) are not looked at here.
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
