package main

import (
	"flag"
	"io"
	"reflect"
	"testing"
)

// testFlags is a flag set shaped like the presenter's: a string, an int and
// two booleans.
func testFlags() (*flag.FlagSet, *string, *int, *bool, *bool) {
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	theme := fs.String("theme", "", "")
	slide := fs.Int("slide", 1, "")
	fade := fs.Bool("fade", true, "")
	mouse := fs.Bool("mouse", true, "")
	return fs, theme, slide, fade, mouse
}

func TestParseArgsAcceptsFlagsAfterThePath(t *testing.T) {
	for name, tc := range map[string]struct {
		args  []string
		paths []string
		theme string
		slide int
		fade  bool
	}{
		"before":         {[]string{"-theme", "nord", "d.md"}, []string{"d.md"}, "nord", 1, true},
		"after":          {[]string{"d.md", "-theme", "nord"}, []string{"d.md"}, "nord", 1, true},
		"both sides":     {[]string{"-slide", "3", "d.md", "-theme", "nord", "-fade=false"}, []string{"d.md"}, "nord", 3, false},
		"name=value":     {[]string{"d.md", "-theme=nord", "-slide=2"}, []string{"d.md"}, "nord", 2, true},
		"double dash":    {[]string{"d.md", "--theme", "nord"}, []string{"d.md"}, "nord", 1, true},
		"bool no value":  {[]string{"d.md", "-fade=false"}, []string{"d.md"}, "", 1, false},
		"no path":        {[]string{"-theme", "nord"}, nil, "nord", 1, true},
		"two paths":      {[]string{"a.md", "-theme", "nord", "b.md"}, []string{"a.md", "b.md"}, "nord", 1, true},
		"dash is a path": {[]string{"-", "-theme", "nord"}, []string{"-"}, "nord", 1, true},
		// After "--" everything is a path, even something that looks like a flag.
		"terminator":       {[]string{"-theme", "nord", "--", "-odd.md"}, []string{"-odd.md"}, "nord", 1, true},
		"terminator after": {[]string{"d.md", "--", "-theme", "x"}, []string{"d.md", "-theme", "x"}, "", 1, true},
	} {
		fs, theme, slide, fade, _ := testFlags()
		paths, err := parseArgs(fs, tc.args)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if !reflect.DeepEqual(paths, tc.paths) || *theme != tc.theme || *slide != tc.slide || *fade != tc.fade {
			t.Errorf("%s: paths %q theme %q slide %d fade %v; want %q %q %d %v",
				name, paths, *theme, *slide, *fade, tc.paths, tc.theme, tc.slide, tc.fade)
		}
	}
}

func TestParseArgsRejectsUnknownFlags(t *testing.T) {
	fs, _, _, _, _ := testFlags()
	if _, err := parseArgs(fs, []string{"d.md", "-nope"}); err == nil {
		t.Error("an unknown flag after the path was accepted")
	}
	fs, _, _, _, _ = testFlags()
	if _, err := parseArgs(fs, []string{"d.md", "-slide", "x"}); err == nil {
		t.Error("a bad value after the path was accepted")
	}
}

func TestFlagsAsTyped(t *testing.T) {
	for name, tc := range map[string]struct {
		args []string
		want []string
	}{
		"none":             {[]string{"d.md"}, nil},
		"value flag":       {[]string{"-theme", "nord", "d.md"}, []string{"-theme", "nord"}},
		"after the path":   {[]string{"d.md", "-theme", "nord"}, []string{"-theme", "nord"}},
		"slide is dropped": {[]string{"-slide", "3", "-theme", "nord", "d.md"}, []string{"-theme", "nord"}},
		"slide=N dropped":  {[]string{"-slide=3", "d.md"}, nil},
		"bool as typed":    {[]string{"-fade=false", "d.md", "-mouse=false"}, []string{"-fade=false", "-mouse=false"}},
		"bare bool":        {[]string{"-fade", "d.md"}, []string{"-fade"}}, // a bool takes no separate value, d.md stays a path
		"double dash":      {[]string{"--theme", "nord", "d.md"}, []string{"--theme", "nord"}},
		"name=value":       {[]string{"-theme=nord", "d.md"}, []string{"-theme=nord"}},
		"order kept":       {[]string{"-mouse=false", "-theme", "nord", "-fade=false", "d.md"}, []string{"-mouse=false", "-theme", "nord", "-fade=false"}},
		"after terminator": {[]string{"-theme", "nord", "--", "-odd.md"}, []string{"-theme", "nord"}},
		"dash path":        {[]string{"-"}, nil},
	} {
		fs, _, _, _, _ := testFlags()
		if got := flagsAsTyped(fs, tc.args); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %q, want %q", name, got, tc.want)
		}
	}
}
