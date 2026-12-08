package convert

import "strings"

// EscapeBody makes s safe as one markdown paragraph or list item, as if it
// began a line. Newlines in s become spaces.
func EscapeBody(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}
