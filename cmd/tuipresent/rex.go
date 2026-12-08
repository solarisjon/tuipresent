package main

// Rex support. Rex (https://www.superlogical.com/rex) is a terminal and
// multiplexer built on libghostty. Beyond what any capable terminal gets
// (kitty images, curly underlines, see internal/img and internal/render),
// it defines two escape sequences that tuipresent speaks:
//
//   - OSC 7501, Program Status: the presenter tells the terminal it is running
//     and how far through the deck it is. Rex shows it in the tab header and
//     the session picker. Rex ignores the OSC 9;4 progress bar, so in Rex this
//     replaces it.
//   - OSC 7577, Program Resume: the presenter tells the terminal how to reopen
//     the deck, on the slide it is showing, if the terminal restarts. The
//     terminal decides whether to do it; Rex only resumes programs a
//     resume.trust rule names (see docs/guide/reference.md, Terminal integration).

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

// resumeTokenEnv is set by a terminal that supports OSC 7577. Reports must
// carry a hash computed with it; it must never be written anywhere.
const resumeTokenEnv = "OSC7577_TOKEN"

// Limits every terminal accepts (the protocol's minimums).
const (
	resumeMaxLen  = 2048
	resumeMaxArgv = 64
	statusMaxMsg  = 120 // runes of slide title kept in a status message
)

// multiplexed reports whether the output goes through tmux or screen, which
// swallow sequences meant for the outer terminal.
func multiplexed(getenv func(string) string) bool {
	t := getenv("TERM")
	return getenv("TMUX") != "" || strings.HasPrefix(t, "screen") || strings.HasPrefix(t, "tmux")
}

// inRex reports whether the presenter runs directly in a Rex terminal. Rex
// sets TERM to xterm-256color, so it is found by TERM_PROGRAM (or REX_BLOCK).
func inRex(getenv func(string) string) bool {
	if multiplexed(getenv) {
		return false
	}
	return strings.EqualFold(getenv("TERM_PROGRAM"), "rex") || getenv("REX_BLOCK") != ""
}

// takeResumeToken returns the terminal's resume token and removes it from the
// environment, so nothing the presenter starts (+exec blocks, VHS, Freeze)
// inherits the ability to register commands for the terminal to run later.
func takeResumeToken() string {
	tok := os.Getenv(resumeTokenEnv)
	os.Unsetenv(resumeTokenEnv)
	return tok
}

// ---- Program status (OSC 7501) ----

// statusClear removes the presenter's status record.
const statusClear = "\x1b]7501;state=clear\x1b\\"

// statusSeq reports that slide (0-based) of slides is showing: a working
// record with the deck's progress, so Rex can show it in the tab header, and
// a one-line message. A presenter is waiting on its audience rather than on
// the user, so it is never reported as blocked or done.
func statusSeq(slide, slides int, title string) string {
	if slides < 1 {
		return statusClear
	}
	pct := min(max((slide+1)*100/slides, 0), 100)
	msg := fmt.Sprintf("Slide %d of %d", slide+1, slides)
	if t := oneLine(title, statusMaxMsg); t != "" {
		msg += ": " + t
	}
	return fmt.Sprintf("\x1b]7501;state=working:app=tuipresent:progress=%d:msg=%s\x1b\\", pct, b64(msg))
}

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// oneLine makes s a single line of at most n runes: control characters (which
// the protocol forbids in a message) become spaces.
func oneLine(s string, n int) string {
	s = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || !utf8.ValidRune(r) {
			return ' '
		}
		return r
	}, s)), " ")
	if r := []rune(s); len(r) > n {
		s = string(r[:n-1]) + "…"
	}
	return s
}

// progressReport is the sequence that reports the current slide: the Rex
// status record in Rex, the OSC 9;4 tab progress bar elsewhere.
func (m *model) progressReport() string {
	if m.rex {
		title := ""
		if m.slide >= 0 && m.slide < len(m.deck.Slides) {
			title = m.deck.Slides[m.slide].Title
		}
		return statusSeq(m.slide, len(m.deck.Slides), title)
	}
	return progressSeq(m.slide, len(m.deck.Slides))
}

// progressClearSeq removes whatever progressReport showed.
func (m *model) progressClearSeq() string {
	if m.rex {
		return statusClear
	}
	return progressClear
}

// ---- Program resume (OSC 7577) ----

// resumer builds the OSC 7577 reports for one running presenter.
type resumer struct {
	token string
	pid   int
	now   func() time.Time
	prog  string   // argv[0]: a bare name found on PATH, else an absolute path
	deck  string   // absolute path of the deck
	flags []string // the flags the presenter was started with, as typed (see flagsAsTyped)
}

// newResumer prepares reports for the deck at path, with flags (as typed on
// the command line) after it. It returns nil when the presenter cannot name
// itself.
func newResumer(token, path string, flags []string) *resumer {
	prog := resumeProgram()
	deck, err := filepath.Abs(path)
	if token == "" || prog == "" || err != nil {
		return nil
	}
	return &resumer{token: token, pid: os.Getpid(), now: time.Now, prog: prog, deck: deck, flags: flags}
}

// resumeProgram names this executable the way a resumed terminal can find it:
// a bare name when PATH resolves it to this very file, so the command stays
// valid when the binary moves (an update), else its absolute path.
func resumeProgram() string {
	exe, err := os.Executable()
	if err != nil || !filepath.IsAbs(exe) {
		return ""
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	base := filepath.Base(exe)
	if p, err := exec.LookPath(base); err == nil && !strings.HasPrefix(base, "-") {
		if real, err := filepath.EvalSymlinks(p); err == nil && real == exe {
			return base
		}
	}
	return exe
}

// argv is the command that reopens the deck on slide (0-based):
// "tuipresent -slide N DECK" and then the flags it was started with. A
// terminal matches a rule against the first three words and reads the flags
// after them, which is why they come last (see docs/guide/reference.md, Terminal integration).
func (r *resumer) argv(slide int) []string {
	a := []string{r.prog, "-slide", strconv.Itoa(slide + 1), r.deck}
	return append(a, r.flags...)
}

// report is the sequence that makes slide the one a restart reopens. A
// command the protocol cannot carry (too long, or a control character in a
// path) clears the record instead, so an older slide is not resumed in its
// place.
func (r *resumer) report(slide int) string {
	if seq, ok := resumeSeq(r.token, r.pid, r.now(), r.argv(slide)); ok {
		return seq
	}
	return r.clear()
}

// clear is the sequence that stops the terminal resuming the presenter. Send
// it when the user quits, never on SIGHUP or SIGTERM: those mean the terminal
// is ending, which is when the record is needed.
func (r *resumer) clear() string {
	return resumeBody(r.token, fmt.Sprintf("pid=%d:time=%d:clear=1", r.pid, r.now().Unix()))
}

// resumeSeq builds an OSC 7577 report for argv. ok is false when the protocol
// cannot carry it.
func resumeSeq(token string, pid int, t time.Time, argv []string) (seq string, ok bool) {
	if len(argv) == 0 || len(argv) > resumeMaxArgv || argv[0] == "" || strings.HasPrefix(argv[0], "-") {
		return "", false
	}
	enc := make([]string, len(argv))
	for i, a := range argv {
		if !utf8.ValidString(a) || strings.IndexFunc(a, unicode.IsControl) >= 0 {
			return "", false
		}
		enc[i] = b64(a)
	}
	seq = resumeBody(token, fmt.Sprintf("pid=%d:time=%d:argv=%s", pid, t.Unix(), strings.Join(enc, ",")))
	return seq, len(seq) <= resumeMaxLen
}

// resumeBody appends the mac, the SHA-256 of the body, a colon and the token,
// and wraps the result as OSC 7577.
func resumeBody(token, body string) string {
	sum := sha256.Sum256([]byte(body + ":" + token))
	return "\x1b]7577;" + body + ":mac=" + hex.EncodeToString(sum[:]) + "\x1b\\"
}

// withResume reports the slide a restart should reopen, when it changed.
func (m *model) withResume(cmd tea.Cmd) tea.Cmd {
	if m.resume == nil || (m.resumeShown && m.resumeSlide == m.slide) {
		return cmd
	}
	m.resumeShown, m.resumeSlide = true, m.slide
	return tea.Batch(tea.Raw(m.resume.report(m.slide)), cmd)
}

// quit ends the presenter because the user asked to.
func (m *model) quit() tea.Cmd {
	m.userQuit = true
	return tea.Quit
}
