package convert

import (
	"fmt"
	"strings"

	"github.com/solarisjon/tuipresent/internal/deck"
)

// Verify parses markdown as tuipresent would and checks that it holds
// wantSlides slides, wantNotes of them carrying a speaker note. A mismatch
// means the escaper or the assembler wrote something the parser reads as
// structure, typically a raw fence or directive; the error names every count
// that differs, expected first and parsed second.
func Verify(markdown string, wantSlides, wantNotes int) error {
	d, err := deck.Parse(markdown)
	if err != nil {
		return err
	}
	notes := 0
	for _, s := range d.Slides {
		if len(s.Notes) > 0 {
			notes++
		}
	}
	var problems []string
	if len(d.Slides) != wantSlides {
		problems = append(problems, fmt.Sprintf("expected %d slides, parsed %d", wantSlides, len(d.Slides)))
	}
	if notes != wantNotes {
		problems = append(problems, fmt.Sprintf("expected %d slides with notes, parsed %d", wantNotes, notes))
	}
	if len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "; "))
	}
	return nil
}
