package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/solarisjon/tuipresent/docs"
)

// skillOpts are the -install-skill settings.
type skillOpts struct {
	target string // project, user or a directory
	agents string // comma-separated agent names or "all"; empty means claude
	force  bool
	cwd    string // base of "project"
	home   string // base of "user"
	stdout io.Writer
}

// skillUsageError is a bad -agent or -skill-dir combination: it exits 2, like
// any other mistake in the flags, rather than 1.
type skillUsageError struct{ msg string }

func (e skillUsageError) Error() string { return e.msg }

// The agents the skill installs for, in the order they are reported.
var skillAgents = []string{"claude", "pi", "codex", "opencode", "crush"}

// skillRoot is the dot directory an agent reads skills from. Claude Code reads
// only .claude/skills. The other agents read the shared Agent Skills location,
// .agents/skills, in the project (from the working directory up to the
// repository root) and in the home directory; OpenCode and Crush read
// .claude/skills as well, which is why they need no copy of their own.
func skillRoot(agent string) string {
	if agent == "claude" {
		return ".claude"
	}
	return ".agents"
}

// skillHints is what to do next, per agent, once the skill is in place.
var skillHints = map[string]string{
	"claude":   "claude: start `claude` and ask \"make me a 10-slide deck about X\", or run /tuipresent-deck",
	"pi":       "pi: start `pi` (or /reload in a running session) and ask for a deck, or run /skill:tuipresent-deck",
	"codex":    "codex: restart `codex` if it is running, then ask for a deck, or mention $tuipresent-deck",
	"opencode": "opencode: start `opencode` and ask for a deck, or mention @tuipresent-deck",
	"crush":    "crush: start `crush` and ask for a deck; the skill loads on demand from its description",
}

// parseAgents turns the -agent value into agent names: a comma-separated list
// (any case), or "all". Empty means claude, the original default.
func parseAgents(v string) ([]string, error) {
	if strings.TrimSpace(v) == "" {
		return []string{"claude"}, nil
	}
	var out []string
	seen := map[string]bool{}
	for _, a := range strings.Split(v, ",") {
		a = strings.ToLower(strings.TrimSpace(a))
		var add []string
		switch {
		case a == "all":
			add = skillAgents
		case a == "":
			continue
		case slices.Contains(skillAgents, a):
			add = []string{a}
		default:
			return nil, skillUsageError{fmt.Sprintf("-agent %q: unknown agent (want %s, or all)", a, strings.Join(skillAgents, ", "))}
		}
		for _, n := range add {
			if !seen[n] {
				seen[n] = true
				out = append(out, n)
			}
		}
	}
	if len(out) == 0 {
		return nil, skillUsageError{"-agent: no agent named"}
	}
	return out, nil
}

// skillTarget is one directory the skill is installed into and the agents
// that read it.
type skillTarget struct {
	dir    string
	agents []string
	warn   string // a likely mistake in a directory target, reported after the install
}

// skillTargets resolves where to install. A directory target is the skill
// directory itself, for a runtime this tool does not know, and takes no
// agents. Otherwise each agent maps to the directory it reads, and agents that
// read the same one share a single copy.
func skillTargets(o skillOpts) ([]skillTarget, error) {
	if o.target != "" && o.target != "project" && o.target != "user" {
		if strings.TrimSpace(o.agents) != "" {
			return nil, skillUsageError{"-agent cannot be used with -skill-dir DIR: DIR is the skill directory itself"}
		}
		dir, err := filepath.Abs(o.target)
		t := skillTarget{dir: dir}
		if base := filepath.Base(dir); base != docs.SkillName {
			// The usual cause is naming a skills directory (~/.claude/skills)
			// where the skill's own directory belongs.
			t.warn = fmt.Sprintf("warning: the skill is named %q but its directory is named %q; Crush skips a skill whose name does not match its directory, and agents look for <skills directory>/%s/SKILL.md, not a SKILL.md directly in a skills directory. To install into a skills directory use -skill-dir %s, or -agent instead of a directory",
				docs.SkillName, base, docs.SkillName, filepath.Join(dir, docs.SkillName))
		}
		return []skillTarget{t}, err
	}
	base := o.cwd
	if o.target == "user" {
		base = o.home
	}
	if base == "" {
		if o.target == "user" {
			return nil, errors.New("-skill-dir user: cannot find the home directory")
		}
		return nil, errors.New("-skill-dir project: cannot find the current directory")
	}
	agents, err := parseAgents(o.agents)
	if err != nil {
		return nil, err
	}
	var out []skillTarget
	for _, a := range agents {
		dir := filepath.Join(base, skillRoot(a), "skills", docs.SkillName)
		if i := slices.IndexFunc(out, func(t skillTarget) bool { return t.dir == dir }); i >= 0 {
			out[i].agents = append(out[i].agents, a)
		} else {
			out = append(out, skillTarget{dir: dir, agents: []string{a}})
		}
	}
	return out, nil
}

// installSkill writes the skill's files into every target directory and
// reports them. It writes nothing unless every file in every directory can be
// written: it refuses symlinks (the target, its references directory or any
// file in it) and existing files, unless force is set.
func installSkill(o skillOpts) error {
	targets, err := skillTargets(o)
	if err != nil {
		return err
	}
	files := docs.SkillFiles()
	for _, t := range targets {
		if err := checkSkillTarget(t.dir, files, o.force); err != nil {
			return err
		}
	}
	for _, t := range targets {
		for _, f := range files {
			dest := filepath.Join(t.dir, filepath.FromSlash(f.Path))
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return err
			}
			if err := writeNew(dest, f.Data, o.force); err != nil {
				return err
			}
			fmt.Fprintf(o.stdout, "wrote %s\n", dest)
		}
		who := ""
		if len(t.agents) > 0 {
			who = " (for " + strings.Join(t.agents, ", ") + ")"
		}
		fmt.Fprintf(o.stdout, "installed the %s skill in %s%s\n", docs.SkillName, t.dir, who)
		if t.warn != "" {
			fmt.Fprintln(o.stdout, t.warn)
		}
	}
	for _, t := range targets {
		if len(t.agents) == 0 {
			fmt.Fprintln(o.stdout, "next: point your agent runtime at SKILL.md in that directory (its references/ hold the exact syntax)")
			continue
		}
		for _, a := range t.agents {
			fmt.Fprintf(o.stdout, "next: %s\n", skillHints[a])
		}
	}
	return nil
}

// checkSkillTarget fails before anything is written if the target is not
// safe: a symlinked or non-directory skill or references directory, a
// symlink or directory where a file goes, or (without force) any file that
// exists.
func checkSkillTarget(dir string, files []docs.File, force bool) error {
	if err := checkDir(dir); err != nil {
		return err
	}
	if err := checkDir(filepath.Join(dir, "references")); err != nil {
		return err
	}
	var exist []string
	for _, f := range files {
		if strings.Contains(f.Path, "..") || filepath.IsAbs(f.Path) {
			return fmt.Errorf("internal error: unsafe skill path %q", f.Path)
		}
		dest := filepath.Join(dir, filepath.FromSlash(f.Path))
		fi, err := os.Lstat(dest)
		switch {
		case errors.Is(err, os.ErrNotExist):
		case err != nil:
			return err
		case !fi.Mode().IsRegular():
			return fmt.Errorf("%s exists and is not a regular file; not touching it", dest)
		default:
			exist = append(exist, dest)
		}
	}
	if len(exist) > 0 && !force {
		return fmt.Errorf("not overwriting existing files (use -force to replace them):\n  %s", strings.Join(exist, "\n  "))
	}
	return nil
}

// checkDir allows a directory that is missing or a real directory.
func checkDir(p string) error {
	fi, err := os.Lstat(p)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil
	case err != nil:
		return err
	case fi.Mode()&os.ModeSymlink != 0:
		return fmt.Errorf("%s is a symlink; refusing to write through it", p)
	case !fi.IsDir():
		return fmt.Errorf("%s exists and is not a directory", p)
	}
	return nil
}

// writeNew creates path with data. An existing regular file is removed first
// only with force; a symlink swapped in meanwhile makes the create fail.
func writeNew(path string, data []byte, force bool) error {
	if force {
		if fi, err := os.Lstat(path); err == nil && fi.Mode().IsRegular() {
			if err := os.Remove(path); err != nil {
				return err
			}
		}
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// runSkillCmd handles -install-skill and -print-skill; it returns the exit status.
func runSkillCmd(install, print bool, target, agents string, force bool, stdout, stderr io.Writer) int {
	if install && print {
		fmt.Fprintln(stderr, "-install-skill and -print-skill cannot be combined")
		return 2
	}
	if print {
		io.WriteString(stdout, docs.SkillMD())
		return 0
	}
	cwd, _ := os.Getwd()
	home, _ := os.UserHomeDir()
	if err := installSkill(skillOpts{target: target, agents: agents, force: force, cwd: cwd, home: home, stdout: stdout}); err != nil {
		fmt.Fprintln(stderr, err)
		var ue skillUsageError
		if errors.As(err, &ue) {
			return 2
		}
		return 1
	}
	return 0
}
