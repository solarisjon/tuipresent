package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/solarisjon/tuipresent/internal/convert"
	"github.com/solarisjon/tuipresent/internal/pptx"
)

// importOpts are the -import settings.
type importOpts struct {
	paths []string // the positional arguments: exactly one, the .pptx
	w, h  int
}

// runImport converts a .pptx into a deck and returns the exit status.
func runImport(o importOpts, stdout, stderr io.Writer) int {
	input := o.paths[0]
	p, err := pptx.Open(input)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	stem := strings.TrimSuffix(filepath.Base(input), filepath.Ext(input))
	out := stem + ".md"
	assetsDir := stem + "_assets"
	res, err := convert.Deck(p, convert.Options{AssetsDir: assetsDir})
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err := writeImport(out, assetsDir, res); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "wrote %s: %s\n", out, importSummary(res, assetsDir))
	return 0
}

// writeImport writes the assets, then the deck. The deck goes to a temporary
// file in its own directory first and is renamed into place once everything
// else is written, so a failed import never leaves a half-written deck. The
// temporary file is made before the assets so that an unwritable output
// directory fails before anything else is written.
func writeImport(out, assetsDir string, res convert.Result) error {
	tmp, err := os.CreateTemp(filepath.Dir(out), "."+filepath.Base(out)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // a no-op once renamed
	if _, err := tmp.WriteString(res.Markdown); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if len(res.Assets) > 0 {
		dir := filepath.Join(filepath.Dir(out), assetsDir)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		for _, a := range res.Assets {
			if err := os.WriteFile(filepath.Join(dir, a.Name), a.Data, 0o644); err != nil {
				return err
			}
		}
	}
	return os.Rename(tmp.Name(), out)
}

// importSummary is what follows "wrote DECK: " on the summary line.
func importSummary(res convert.Result, assetsDir string) string {
	s := fmt.Sprintf("%s, %s", count(res.Slides, "slide"), count(len(res.Warnings), "warning"))
	if n := len(res.Assets); n > 0 {
		s += fmt.Sprintf(", %s (%s/)", count(n, "image"), assetsDir)
	}
	return s
}

// count is "1 slide" or "2 slides".
func count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
