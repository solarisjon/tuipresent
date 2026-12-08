package convert_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/solarisjon/tuipresent/internal/convert"
	"github.com/solarisjon/tuipresent/internal/deck"
	"github.com/solarisjon/tuipresent/internal/pptx"
	"github.com/solarisjon/tuipresent/internal/render"
	"github.com/solarisjon/tuipresent/internal/report"
)

// The committed fixtures (what PowerPoint-style decks contain) against golden
// decks written by hand from the spec. A golden is never generated from the
// converter's output.
func TestFixturesConvertToTheirGoldens(t *testing.T) {
	cases := []struct {
		fixture          string
		slides, notes    int
		assets, warnings []string // asset file names; substrings, one per warning in order
	}{
		{"fixture-a-title", 2, 1, nil, nil},
		{"fixture-b-bullets", 3, 1, nil, nil},
		{"fixture-c-mixed", 4, 3,
			[]string{"image01.emf", "image02.png", "image03.png"},
			[]string{"slide 2: image01.emf", "slide 3: hidden", "slide 4: empty title"}},
	}
	for _, c := range cases {
		t.Run(c.fixture, func(t *testing.T) {
			p, err := pptx.Open(filepath.Join("..", "pptx", "testdata", c.fixture+".pptx"))
			if err != nil {
				t.Fatal(err)
			}
			res, err := convert.Deck(p, convert.Options{AssetsDir: c.fixture + "_assets"})
			if err != nil {
				t.Fatal(err)
			}

			golden, err := os.ReadFile(filepath.Join("testdata", c.fixture+".md"))
			if err != nil {
				t.Fatal(err)
			}
			if res.Markdown != string(golden) {
				t.Errorf("markdown differs from testdata/%s.md:\n%s\nwant:\n%s", c.fixture, res.Markdown, golden)
			}
			if res.Slides != c.slides || res.Notes != c.notes {
				t.Errorf("Slides = %d, Notes = %d, want %d and %d", res.Slides, res.Notes, c.slides, c.notes)
			}
			var assets []string
			for _, a := range res.Assets {
				assets = append(assets, a.Name)
			}
			if strings.Join(assets, ",") != strings.Join(c.assets, ",") {
				t.Errorf("assets = %v, want %v", assets, c.assets)
			}
			if len(res.Warnings) != len(c.warnings) {
				t.Fatalf("warnings = %q, want %d (%q)", res.Warnings, len(c.warnings), c.warnings)
			}
			for i, w := range c.warnings {
				if !strings.Contains(res.Warnings[i], w) {
					t.Errorf("warning %d = %q, want it to contain %q", i, res.Warnings[i], w)
				}
			}

			// The round trip: the output is a deck that loads with the same
			// slides and notes, and fits a 100x30 terminal.
			if err := convert.Verify(res.Markdown, res.Slides, res.Notes); err != nil {
				t.Errorf("Verify: %v", err)
			}
			d, err := deck.Parse(res.Markdown)
			if err != nil {
				t.Fatal(err)
			}
			if warns := report.LayoutWarnings(render.New(d), 100); len(warns) > 0 {
				t.Errorf("layout warnings at 100 columns: %q", warns)
			}
		})
	}
}
