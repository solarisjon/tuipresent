package main

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

// The Program Resume Protocol (OSC 7577) publishes reports with real macs for
// the token "dummy-token-replace-me" "so they can be used to test an
// implementation".
const specToken = "dummy-token-replace-me"

func TestResumeSeqSpecVectors(t *testing.T) {
	at := time.Unix(1795543200, 0)

	nvim, ok := resumeSeq(specToken, 74877, at, []string{"nvim", "-S", "/home/user/.local/state/nvim/sessions/8f2c1d.vim"})
	wantNvim := "\x1b]7577;pid=74877:time=1795543200:argv=bnZpbQ==,LVM=,L2hvbWUvdXNlci8ubG9jYWwvc3RhdGUvbnZpbS9zZXNzaW9ucy84ZjJjMWQudmlt:mac=9dbb99bfb856749a87563839d7ce9062818d78cf25909db93f309e0cd3b1909b\x1b\\"
	if !ok || nvim != wantNvim {
		t.Errorf("nvim report:\n got %q\nwant %q", nvim, wantNvim)
	}

	wrap, ok := resumeSeq(specToken, 90412, at, []string{"resume-wrap", "ssh", "devbox"})
	wantWrap := "\x1b]7577;pid=90412:time=1795543200:argv=cmVzdW1lLXdyYXA=,c3No,ZGV2Ym94:mac=e76149d0ba54a83570ffab0583867dacdfa23928ba9d18604f0badea88b62b65\x1b\\"
	if !ok || wrap != wantWrap {
		t.Errorf("wrapper report:\n got %q\nwant %q", wrap, wantWrap)
	}

	clear := resumeBody(specToken, "pid=74877:time=1795543200:clear=1")
	wantClear := "\x1b]7577;pid=74877:time=1795543200:clear=1:mac=c30603369f98fef581a4098be889175b0c74f0641e49f8b25f4326cb38f97c93\x1b\\"
	if clear != wantClear {
		t.Errorf("clear report:\n got %q\nwant %q", clear, wantClear)
	}
}

func TestResumeSeqRefusesWhatTheProtocolCannotCarry(t *testing.T) {
	at := time.Unix(1795543200, 0)
	many := make([]string, resumeMaxArgv+1)
	for i := range many {
		many[i] = "a"
	}
	long := []string{"tuipresent", strings.Repeat("x", resumeMaxLen)}
	for name, argv := range map[string][]string{
		"empty":           nil,
		"empty program":   {""},
		"dash program":    {"-tuipresent"},
		"newline":         {"tuipresent", "a\nb"},
		"escape":          {"tuipresent", "a\x1bb"},
		"C1 control":      {"tuipresent", "a\u0085b"},
		"invalid utf-8":   {"tuipresent", "a\xffb"},
		"too many":        many,
		"too long":        long,
		"del":             {"tuipresent", "a\x7fb"},
		"nul in argument": {"tuipresent", "a\x00b"},
	} {
		if seq, ok := resumeSeq(specToken, 1, at, argv); ok {
			t.Errorf("%s: accepted %q", name, seq)
		}
	}
	// An empty argument is allowed after the program (it is an empty argument).
	if _, ok := resumeSeq(specToken, 1, at, []string{"tuipresent", ""}); !ok {
		t.Error("empty argument after the program was refused")
	}
}

func TestResumerArgv(t *testing.T) {
	r := &resumer{token: specToken, pid: 7, now: time.Now, prog: "tuipresent", deck: "/talks/deck.md"}
	want := []string{"tuipresent", "-slide", "4", "/talks/deck.md"}
	if got := r.argv(3); !reflect.DeepEqual(got, want) {
		t.Errorf("argv(3) = %q, want %q", got, want)
	}
	if got := r.argv(0); got[2] != "1" {
		t.Errorf("argv(0) = %q: the slide is 1-based", got)
	}
	// The flags it was started with come last: a terminal matches its rule
	// against the first three words and reads the flags after them.
	r.flags = []string{"-theme", "nord", "-fade=false"}
	want = []string{"tuipresent", "-slide", "4", "/talks/deck.md", "-theme", "nord", "-fade=false"}
	if got := r.argv(3); !reflect.DeepEqual(got, want) {
		t.Errorf("argv(3) with flags = %q, want %q", got, want)
	}
	// argv must not alias the flags: a later append must not change them.
	r.argv(0)
	if got := r.argv(3); !reflect.DeepEqual(got, want) {
		t.Errorf("argv changed between calls: %q", got)
	}
}

// resumeFields decodes a report into its keys and the decoded argv.
func resumeFields(t *testing.T, seq string) (map[string]string, []string) {
	t.Helper()
	m := regexp.MustCompile(`^\x1b\]7577;(.*)\x1b\\$`).FindStringSubmatch(seq)
	if m == nil {
		t.Fatalf("not an OSC 7577 report: %q", seq)
	}
	f := map[string]string{}
	for _, kv := range strings.Split(m[1], ":") {
		k, v, _ := strings.Cut(kv, "=")
		f[k] = v
	}
	var argv []string
	if f["argv"] != "" {
		for _, e := range strings.Split(f["argv"], ",") {
			b, err := base64.StdEncoding.DecodeString(e)
			if err != nil {
				t.Fatalf("argv element %q: %v", e, err)
			}
			argv = append(argv, string(b))
		}
	}
	return f, argv
}

func TestResumerReportsAndClears(t *testing.T) {
	at := time.Unix(1795543200, 0)
	r := &resumer{token: specToken, pid: 42, now: func() time.Time { return at }, prog: "tuipresent", deck: "/talks/deck.md"}

	f, argv := resumeFields(t, r.report(1))
	if f["pid"] != "42" || f["time"] != "1795543200" || f["mac"] == "" {
		t.Errorf("fields = %v", f)
	}
	if want := []string{"tuipresent", "-slide", "2", "/talks/deck.md"}; !reflect.DeepEqual(argv, want) {
		t.Errorf("argv = %q, want %q", argv, want)
	}
	if strings.Contains(r.report(1), specToken) {
		t.Fatal("the report contains the token")
	}

	// mac is last, as the protocol requires.
	if !strings.Contains(r.report(1), ":mac=") || strings.Index(r.report(1), ":mac=") < strings.Index(r.report(1), "argv=") {
		t.Error("mac is not the last key")
	}

	f, argv = resumeFields(t, r.clear())
	if f["clear"] != "1" || f["argv"] != "" || len(argv) != 0 {
		t.Errorf("clear report = %v", f)
	}

	// A deck path the protocol cannot carry clears the record rather than
	// leaving an older slide to be resumed.
	r.deck = "/talks/bad\ndeck.md"
	if f, _ := resumeFields(t, r.report(1)); f["clear"] != "1" {
		t.Errorf("unreportable path did not clear: %v", f)
	}
}

func TestResumeProgramNamesThisBinary(t *testing.T) {
	p := resumeProgram()
	if p == "" {
		t.Fatal("no program name")
	}
	if !filepath.IsAbs(p) && strings.ContainsAny(p, `/\`) {
		t.Errorf("program %q is neither a bare name nor absolute", p)
	}
}

func TestWithResumeOnlyOnChange(t *testing.T) {
	m := progressModel(t, "")
	if m.withResume(nil) != nil {
		t.Error("reported with no resumer")
	}
	m.resume = &resumer{token: specToken, pid: 1, now: time.Now, prog: "tuipresent", deck: "/d.md"}
	if m.withResume(nil) == nil {
		t.Fatal("first frame did not report a resume command")
	}
	if m.withResume(nil) != nil {
		t.Error("resume repeated without a slide change")
	}
	m.slide = 1
	if m.withResume(nil) == nil {
		t.Error("slide change did not report a resume command")
	}
}

func TestQuitMarksUserQuit(t *testing.T) {
	m := progressModel(t, "")
	if m.userQuit {
		t.Fatal("userQuit set before quitting")
	}
	if cmd := m.key("q"); cmd == nil || !m.userQuit {
		t.Errorf("q: cmd=%v userQuit=%v", cmd != nil, m.userQuit)
	}
	m = progressModel(t, "")
	m.openOverview()
	if cmd := m.key("ctrl+c"); cmd == nil || !m.userQuit {
		t.Errorf("ctrl+c in the overview: cmd=%v userQuit=%v", cmd != nil, m.userQuit)
	}
}

func TestTakeResumeTokenRemovesIt(t *testing.T) {
	t.Setenv(resumeTokenEnv, specToken)
	if got := takeResumeToken(); got != specToken {
		t.Errorf("token = %q", got)
	}
	if v, ok := os.LookupEnv(resumeTokenEnv); ok {
		t.Errorf("token still in the environment (%q): children would inherit it", v)
	}
	if got := takeResumeToken(); got != "" {
		t.Errorf("second take = %q", got)
	}
}

func TestInRex(t *testing.T) {
	for name, tc := range map[string]struct {
		env  func(string) string
		want bool
	}{
		"rex":                {env("TERM_PROGRAM", "rex", "TERM", "xterm-256color"), true},
		"rex upper":          {env("TERM_PROGRAM", "Rex", "TERM", "xterm-256color"), true},
		"rex block":          {env("REX_BLOCK", "block:1", "TERM", "xterm-256color"), true},
		"rex in tmux":        {env("TERM_PROGRAM", "rex", "TERM", "tmux-256color", "TMUX", "/tmp/x"), false},
		"rex in screen":      {env("TERM_PROGRAM", "rex", "TERM", "screen"), false},
		"ghostty":            {env("TERM_PROGRAM", "ghostty", "TERM", "xterm-ghostty"), false},
		"plain":              {env("TERM", "xterm-256color"), false},
		"empty environment":  {env(), false},
		"terminal.app":       {env("TERM_PROGRAM", "Apple_Terminal", "TERM", "xterm-256color"), false},
		"lookalike variable": {env("TERM_PROGRAM", "rexx"), false},
	} {
		if got := inRex(tc.env); got != tc.want {
			t.Errorf("%s: inRex = %v, want %v", name, got, tc.want)
		}
	}
}

// statusFields decodes an OSC 7501 report.
func statusFields(t *testing.T, seq string) map[string]string {
	t.Helper()
	m := regexp.MustCompile(`^\x1b\]7501;(.*)\x1b\\$`).FindStringSubmatch(seq)
	if m == nil {
		t.Fatalf("not an OSC 7501 report: %q", seq)
	}
	f := map[string]string{}
	for _, kv := range strings.Split(m[1], ":") {
		k, v, _ := strings.Cut(kv, "=")
		f[k] = v
	}
	return f
}

func TestStatusSeq(t *testing.T) {
	f := statusFields(t, statusSeq(3, 10, "Live demo"))
	msg, err := base64.StdEncoding.DecodeString(f["msg"])
	if err != nil {
		t.Fatal(err)
	}
	if f["state"] != "working" || f["app"] != "tuipresent" || f["progress"] != "40" || string(msg) != "Slide 4 of 10: Live demo" {
		t.Errorf("fields = %v, msg %q", f, msg)
	}
	if len(f) != 4 {
		t.Errorf("unexpected keys: %v", f)
	}

	// Last slide reads 100, first reads 1/N, and a deck with no slides clears.
	if f := statusFields(t, statusSeq(9, 10, "")); f["progress"] != "100" {
		t.Errorf("last slide progress = %q", f["progress"])
	}
	if got := statusSeq(0, 0, "x"); got != statusClear {
		t.Errorf("no slides = %q, want the clear report", got)
	}
	// No title: the message is just the position.
	f = statusFields(t, statusSeq(0, 2, ""))
	if msg, _ := base64.StdEncoding.DecodeString(f["msg"]); string(msg) != "Slide 1 of 2" {
		t.Errorf("untitled msg = %q", msg)
	}
}

func TestStatusSeqIsAValidReport(t *testing.T) {
	// A title with control characters (forbidden in a message: the terminal
	// would discard the whole report) and one too long for a status line.
	for name, title := range map[string]string{
		"newline and escape": "a\nb\x1b[31mc\td",
		"c1":                 "a\u0085b",
		"long":               strings.Repeat("é", 500),
	} {
		seq := statusSeq(0, 5, title)
		f := statusFields(t, seq)
		raw, err := base64.StdEncoding.DecodeString(f["msg"])
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, r := range string(raw) {
			if r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) {
				t.Errorf("%s: control character %U in %q", name, r, raw)
			}
		}
		if n := len([]rune(string(raw))); n > len("Slide 1 of 5: ")+statusMaxMsg {
			t.Errorf("%s: message has %d runes", name, n)
		}
		if len(seq) > 4096 || len(f["msg"]) > 2732 {
			t.Errorf("%s: report is %d bytes, msg %d", name, len(seq), len(f["msg"]))
		}
		// The value character set is [A-Za-z0-9_.,+/=-].
		if !regexp.MustCompile(`^[A-Za-z0-9_.,+/=-]*$`).MatchString(f["msg"]) {
			t.Errorf("%s: msg %q outside the value character set", name, f["msg"])
		}
	}
}

func TestProgressReportByTerminal(t *testing.T) {
	m := progressModel(t, "")
	if got := m.progressReport(); !strings.HasPrefix(got, "\x1b]9;4;1;") || m.progressClearSeq() != progressClear {
		t.Errorf("default terminal: report %q, clear %q", got, m.progressClearSeq())
	}
	m.rex = true
	got := m.progressReport()
	f := statusFields(t, got)
	if msg, _ := base64.StdEncoding.DecodeString(f["msg"]); f["progress"] != "50" || string(msg) != "Slide 1 of 2: One" {
		t.Errorf("rex: %q (msg %q)", got, msg)
	}
	if strings.Contains(got, "9;4") || m.progressClearSeq() != statusClear {
		t.Errorf("rex still uses OSC 9;4: report %q clear %q", got, m.progressClearSeq())
	}
	// It goes out through the same once-per-change path as the tab progress.
	m = progressModel(t, "")
	m.rex = true
	if m.withProgress(nil) == nil || m.withProgress(nil) != nil {
		t.Error("rex status should be reported once per slide change")
	}
}
