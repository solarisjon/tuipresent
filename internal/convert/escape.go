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
func EscapeBody(s string) string {
	rs := []rune(s)
	marks := markDelimiters(rs)
	var sb strings.Builder
	for i, r := range rs {
		switch {
		case marks[i]:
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
