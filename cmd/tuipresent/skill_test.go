package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/solarisjon/tuipresent/docs"
)

func skillOptsFor(t *testing.T, target string) (skillOpts, *bytes.Buffer) {
	t.Helper()
	var out bytes.Buffer
	return skillOpts{target: target, cwd: t.TempDir(), home: t.TempDir(), stdout: &out}, &out
}

func TestInstallSkillTargets(t *testing.T) {
	for _, target := range []string{"project", "user", ""} {
		o, out := skillOptsFor(t, target)
		if err := installSkill(o); err != nil {
			t.Fatalf("%q: %v", target, err)
		}
		base := o.cwd
		if target == "user" {
			base = o.home
		}
		dir := filepath.Join(base, ".claude", "skills", "tuipresent-deck")
		for _, f := range docs.SkillFiles() {
			got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f.Path)))
			if err != nil || !bytes.Equal(got, f.Data) {
				t.Errorf("%q: %s: err %v, content differs", target, f.Path, err)
			}
			if !strings.Contains(out.String(), "wrote "+filepath.Join(dir, filepath.FromSlash(f.Path))) {
				t.Errorf("%q: output does not list %s", target, f.Path)
			}
		}
		if !strings.Contains(out.String(), "next:") {
			t.Errorf("%q: no next step printed", target)
		}
	}
}

func TestInstallSkillPath(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my", "skill")
	o, _ := skillOptsFor(t, dir)
	if err := installSkill(o); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "SKILL.md")); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "references", "LANGUAGE.md")); err != nil {
		t.Error(err)
	}
}

func TestInstallSkillNoOverwrite(t *testing.T) {
	dir := t.TempDir()
	o, _ := skillOptsFor(t, dir)
	mine := filepath.Join(dir, "references", "GUIDE.md")
	if err := os.MkdirAll(filepath.Dir(mine), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mine, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := installSkill(o)
	if err == nil || !strings.Contains(err.Error(), "-force") {
		t.Fatalf("want a -force error, got %v", err)
	}
	if b, _ := os.ReadFile(mine); string(b) != "mine" {
		t.Error("file was overwritten")
	}
	if _, err := os.Stat(filepath.Join(dir, "SKILL.md")); err == nil {
		t.Error("partial install: SKILL.md written although another file blocked it")
	}
	o.force = true
	if err := installSkill(o); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(mine); string(b) == "mine" {
		t.Error("-force did not overwrite")
	}
}

func TestInstallSkillRefusesSymlinks(t *testing.T) {
	outside := t.TempDir()
	secret := filepath.Join(outside, "secret")
	if err := os.WriteFile(secret, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(dir string){
		"target dir":     func(dir string) { os.Symlink(outside, dir) },
		"references dir": func(dir string) { os.MkdirAll(dir, 0o755); os.Symlink(outside, filepath.Join(dir, "references")) },
		"file":           func(dir string) { os.MkdirAll(dir, 0o755); os.Symlink(secret, filepath.Join(dir, "SKILL.md")) },
	}
	for name, setup := range cases {
		dir := filepath.Join(t.TempDir(), "skill")
		setup(dir)
		o, _ := skillOptsFor(t, dir)
		o.force = true // even -force must not follow a symlink
		if err := installSkill(o); err == nil {
			t.Errorf("%s: symlink was accepted", name)
		}
		if b, _ := os.ReadFile(secret); string(b) != "keep" {
			t.Errorf("%s: wrote through the symlink", name)
		}
		if entries, _ := os.ReadDir(outside); len(entries) != 1 {
			t.Errorf("%s: created files outside the target", name)
		}
	}
}

func TestRunSkillCmd(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := runSkillCmd(false, true, "project", "", false, &out, &errOut); code != 0 {
		t.Fatalf("exit %d", code)
	}
	if out.String() != docs.SkillMD() || !strings.HasPrefix(out.String(), "---\nname: tuipresent-deck\n") {
		t.Error("-print-skill output is not the installed SKILL.md")
	}
	if strings.Contains(out.String(), "docs/agent") {
		t.Error("printed skill has repo-relative doc paths")
	}
	out.Reset()
	if code := runSkillCmd(true, true, "project", "", false, &out, &errOut); code != 2 {
		t.Errorf("both flags: exit %d, want 2", code)
	}
	dir := t.TempDir()
	if code := runSkillCmd(true, false, dir, "", false, &out, &errOut); code != 0 {
		t.Errorf("install: exit %d: %s", code, errOut.String())
	}
	if code := runSkillCmd(true, false, dir, "", false, &out, &errOut); code != 1 {
		t.Errorf("second install: exit %d, want 1", code)
	}
}

func TestParseAgents(t *testing.T) {
	ok := map[string][]string{
		"":                   {"claude"}, // the original default
		"  ":                 {"claude"},
		"claude":             {"claude"},
		"PI":                 {"pi"},
		"pi,codex":           {"pi", "codex"},
		" pi , codex ":       {"pi", "codex"},
		"all":                {"claude", "pi", "codex", "opencode", "crush"},
		"ALL":                {"claude", "pi", "codex", "opencode", "crush"},
		"crush,claude,crush": {"crush", "claude"}, // order kept, repeats dropped
		"pi,all":             {"pi", "claude", "codex", "opencode", "crush"},
		"opencode,,codex":    {"opencode", "codex"},
	}
	for in, want := range ok {
		got, err := parseAgents(in)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("parseAgents(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"cursor", "claude,gemini", "claude-code", ",", ","} {
		if _, err := parseAgents(in); err == nil {
			t.Errorf("parseAgents(%q) accepted", in)
		} else if !strings.Contains(err.Error(), "claude, pi, codex, opencode, crush") && in != "," {
			t.Errorf("parseAgents(%q) error does not list the agents: %v", in, err)
		}
	}
}

// Claude Code reads only .claude/skills; every other agent reads the shared
// .agents/skills (OpenCode and Crush read .claude/skills too, but need no copy).
func TestSkillTargetsPerAgent(t *testing.T) {
	cwd, home := "/proj", "/home/me"
	want := map[string]string{
		"claude":   "/proj/.claude/skills/tuipresent-deck",
		"pi":       "/proj/.agents/skills/tuipresent-deck",
		"codex":    "/proj/.agents/skills/tuipresent-deck",
		"opencode": "/proj/.agents/skills/tuipresent-deck",
		"crush":    "/proj/.agents/skills/tuipresent-deck",
	}
	for agent, dir := range want {
		got, err := skillTargets(skillOpts{target: "project", agents: agent, cwd: cwd, home: home})
		if err != nil || len(got) != 1 || got[0].dir != filepath.FromSlash(dir) {
			t.Errorf("project %s: %v, %v; want %s", agent, got, err, dir)
		}
		got, err = skillTargets(skillOpts{target: "user", agents: agent, cwd: cwd, home: home})
		user := strings.Replace(dir, "/proj", "/home/me", 1)
		if err != nil || len(got) != 1 || got[0].dir != filepath.FromSlash(user) {
			t.Errorf("user %s: %v, %v; want %s", agent, got, err, user)
		}
	}
	// "all" is two directories, and the agents that share one share a copy.
	got, err := skillTargets(skillOpts{target: "project", agents: "all", cwd: cwd, home: home})
	if err != nil || len(got) != 2 {
		t.Fatalf("all: %v, %v", got, err)
	}
	if !reflect.DeepEqual(got[0].agents, []string{"claude"}) || !reflect.DeepEqual(got[1].agents, []string{"pi", "codex", "opencode", "crush"}) {
		t.Errorf("all: agents per directory = %v, %v", got[0].agents, got[1].agents)
	}
	// The default is claude alone, as before -agent existed.
	got, _ = skillTargets(skillOpts{target: "project", cwd: cwd, home: home})
	if len(got) != 1 || got[0].dir != filepath.FromSlash("/proj/.claude/skills/tuipresent-deck") {
		t.Errorf("default: %v", got)
	}
}

func TestInstallSkillAllAgents(t *testing.T) {
	o, out := skillOptsFor(t, "project")
	o.agents = "all"
	if err := installSkill(o); err != nil {
		t.Fatal(err)
	}
	for _, root := range []string{".claude", ".agents"} {
		dir := filepath.Join(o.cwd, root, "skills", "tuipresent-deck")
		for _, f := range docs.SkillFiles() {
			got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f.Path)))
			if err != nil || !bytes.Equal(got, f.Data) {
				t.Errorf("%s/%s: err %v, content differs", root, f.Path, err)
			}
		}
	}
	// Nothing is written for the other agents' private directories.
	for _, private := range []string{".pi", ".codex", ".opencode", ".crush"} {
		if _, err := os.Stat(filepath.Join(o.cwd, private)); err == nil {
			t.Errorf("%s was created", private)
		}
	}
	text := out.String()
	for _, want := range []string{"(for claude)", "(for pi, codex, opencode, crush)",
		"next: claude:", "next: pi:", "next: codex:", "next: opencode:", "next: crush:"} {
		if !strings.Contains(text, want) {
			t.Errorf("output lacks %q:\n%s", want, text)
		}
	}
}

// One blocked directory must stop the whole install: no half-installed agents.
func TestInstallSkillAllOrNothing(t *testing.T) {
	o, _ := skillOptsFor(t, "project")
	o.agents = "claude,pi"
	blocked := filepath.Join(o.cwd, ".agents", "skills", "tuipresent-deck", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(blocked), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(blocked, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := installSkill(o)
	if err == nil || !strings.Contains(err.Error(), "-force") {
		t.Fatalf("want a -force error, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(o.cwd, ".claude")); err == nil {
		t.Error(".claude was written although the .agents install was blocked")
	}
	if b, _ := os.ReadFile(blocked); string(b) != "mine" {
		t.Error("existing file was overwritten")
	}
}

func TestInstallSkillSharedDirOnce(t *testing.T) {
	o, out := skillOptsFor(t, "project")
	o.agents = "pi,codex"
	if err := installSkill(o); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(out.String(), "installed the tuipresent-deck skill in"); n != 1 {
		t.Errorf("shared directory installed %d times:\n%s", n, out.String())
	}
	if !strings.Contains(out.String(), "(for pi, codex)") {
		t.Errorf("output does not say both agents read it:\n%s", out.String())
	}
}

func TestRunSkillCmdAgentUsageErrors(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := runSkillCmd(true, false, "project", "cursor", false, &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "unknown agent") {
		t.Errorf("unknown agent: exit %d, %q", code, errOut.String())
	}
	errOut.Reset()
	if code := runSkillCmd(true, false, t.TempDir(), "pi", false, &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "-skill-dir DIR") {
		t.Errorf("-agent with a directory: exit %d, %q", code, errOut.String())
	}
	if out.Len() != 0 {
		t.Errorf("a usage error wrote files: %q", out.String())
	}
}

// pi, Codex, OpenCode and Crush all follow the Agent Skills specification,
// and Claude Code its own variant of it; this is the part they share. Pi does
// not load a skill without a description, and Codex requires both fields.
func TestSkillFrontmatterIsPortable(t *testing.T) {
	md := docs.SkillMD()
	m := regexp.MustCompile(`(?s)\A---\n(.*?)\n---\n`).FindStringSubmatch(md)
	if m == nil {
		t.Fatal("SKILL.md has no front matter")
	}
	keys := map[string]string{}
	for _, line := range strings.Split(m[1], "\n") {
		k, v, ok := strings.Cut(line, ": ")
		if !ok {
			t.Fatalf("front matter line %q is not key: value (a multi-line value is not portable)", line)
		}
		keys[k] = v
	}
	name, desc := keys["name"], keys["description"]
	if name != docs.SkillName {
		t.Errorf("name %q must equal the directory name %q (some agents require it)", name, docs.SkillName)
	}
	if !regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`).MatchString(name) || len(name) > 64 {
		t.Errorf("name %q: want lowercase letters, digits and single hyphens, at most 64 characters", name)
	}
	if desc == "" || len(desc) > 1024 {
		t.Errorf("description has %d characters, want 1 to 1024", len(desc))
	}
	for k := range keys {
		if k != "name" && k != "description" {
			t.Errorf("front matter key %q: only name and description are understood by every agent", k)
		}
	}
}

// Naming a skills directory (the natural thing to type) instead of the skill's
// own directory installs a SKILL.md Crush rejects and Claude Code does not find.
// It still installs, as documented, but says so.
func TestInstallSkillWarnsOnMismatchedDirName(t *testing.T) {
	skills := filepath.Join(t.TempDir(), ".claude", "skills")
	o, out := skillOptsFor(t, skills)
	if err := installSkill(o); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	want := filepath.Join(skills, "tuipresent-deck")
	if !strings.Contains(text, "warning:") || !strings.Contains(text, `directory is named "skills"`) || !strings.Contains(text, "-skill-dir "+want) {
		t.Errorf("no warning that names the fix (-skill-dir %s):\n%s", want, text)
	}
	// A directory named after the skill is fine, and so is every -agent install.
	for name, o := range map[string]skillOpts{
		"named dir": func() skillOpts { o, _ := skillOptsFor(t, filepath.Join(t.TempDir(), "tuipresent-deck")); return o }(),
		"agents":    func() skillOpts { o, _ := skillOptsFor(t, "project"); o.agents = "all"; return o }(),
	} {
		var b bytes.Buffer
		o.stdout = &b
		if err := installSkill(o); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if strings.Contains(b.String(), "warning:") {
			t.Errorf("%s: unexpected warning:\n%s", name, b.String())
		}
	}
}
