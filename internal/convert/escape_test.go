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
		{"backslash", `C:\temp`, "C:&#92;temp"},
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
