package convert

import "testing"

func TestEscapeBodyEscapesAmpersandAndAngleBrackets(t *testing.T) {
	got := EscapeBody("a & b < c > d")
	want := "a &amp; b &lt; c &gt; d"
	if got != want {
		t.Errorf("EscapeBody() = %q, want %q", got, want)
	}
}
