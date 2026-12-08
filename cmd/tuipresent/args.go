package main

import (
	"flag"
	"strings"
)

// parseArgs parses args into fs like flag.Parse, but also accepts flags after
// the deck path, so "tuipresent deck.md -theme nord" works as well as
// "tuipresent -theme nord deck.md". A bare "--" ends the flags: everything
// after it is a path. It returns the paths.
func parseArgs(fs *flag.FlagSet, args []string) ([]string, error) {
	var paths []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		rest := fs.Args()
		if n := len(args) - len(rest); n > 0 && args[n-1] == "--" {
			return append(paths, rest...), nil
		}
		if len(rest) == 0 {
			return paths, nil
		}
		paths = append(paths, rest[0])
		args = rest[1:]
	}
}

// flagsAsTyped returns the flags in args exactly as they were typed (a flag
// and its separate value, or name=value), leaving out paths and -slide, which
// a resume command supplies itself. Rex checks a resume report against the
// flags the process was started with, so they are reported as typed.
func flagsAsTyped(fs *flag.FlagSet, args []string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			break
		}
		if len(a) < 2 || a[0] != '-' {
			continue // a path, or "-"
		}
		name, _, hasValue := strings.Cut(strings.TrimLeft(a, "-"), "=")
		kept := []string{a}
		if f := fs.Lookup(name); f != nil && !hasValue && i+1 < len(args) {
			if bf, ok := f.Value.(interface{ IsBoolFlag() bool }); !ok || !bf.IsBoolFlag() {
				i++
				kept = append(kept, args[i]) // the flag's separate value
			}
		}
		if name != "slide" {
			out = append(out, kept...)
		}
	}
	return out
}
