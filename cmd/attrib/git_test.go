package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// these tests commit through real git, with hooks/commit-msg installed
// and attrib built, as a person or an agent would. each repository has a
// home and a git config of its own, so nothing of the machine's leaks in.

// attribBuilt is a directory holding attrib, built once for all tests.
var attribBuilt = sync.OnceValues(buildAttrib)

// buildAttrib builds attrib into a new directory.
func buildAttrib() (string, error) {
	dir, err := os.MkdirTemp("", "attrib-bin")
	if err != nil {
		return "", err
	}
	out, err := exec.Command("go", "build", "-o",
		filepath.Join(dir, "attrib"), ".").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("go build: %w: %s", err, out)
	}
	return dir, nil
}

// attribOnPath is the directory holding a built attrib.
func attribOnPath(t *testing.T) string {
	t.Helper()
	dir, err := attribBuilt()
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// attribPath is the full path of a built attrib.
func attribPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(attribOnPath(t), "attrib")
}

// gitRepo is a repository with the hook installed, and how to run git in
// it as a session sid (none for a person), attrib on the path or not.
// thread is a Codex thread's id, when a test sets it. editor is
// GIT_EDITOR, true unless a test sets it; first is a directory put first
// on the path, when a test sets it.
type gitRepo struct {
	t      *testing.T
	dir    string
	sid    string
	thread string
	onPath bool
	editor string
	first  string
}

// newCommitter is a fresh repository for sid, with one commit in it.
func newCommitter(t *testing.T, sid string, onPath bool) *gitRepo {
	t.Helper()
	home := t.TempDir()
	made := &gitRepo{t: t, dir: filepath.Join(home, "repo"), sid: sid,
		onPath: onPath, editor: "true"}
	made.git("init", "-q", "--template=", made.dir)
	made.git("config", "user.name", "jean-marie okafor")
	made.git("config", "user.email", "jean@example.invalid")
	hook, err := os.ReadFile("../../hooks/commit-msg")
	if err != nil {
		t.Fatal(err)
	}
	hooks := filepath.Join(made.dir, ".git", "hooks")
	if err := os.MkdirAll(hooks, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hooks, "commit-msg"), hook,
		0o755); err != nil {
		t.Fatal(err)
	}
	made.git("commit", "-q", "--allow-empty", "--no-verify", "-m", "root")
	return made
}

// run is git run in the repository, its error and what it said.
func (made *gitRepo) run(args ...string) (string, error) {
	path := "/usr/bin:/bin"
	if made.onPath {
		path = attribOnPath(made.t) + ":" + path
	}
	if made.first != "" {
		path = made.first + ":" + path
	}
	git := exec.Command("git", args...)
	git.Dir = made.dir
	if args[0] == "init" {
		git.Dir = ""
	}
	home := filepath.Dir(made.dir)
	git.Env = []string{"PATH=" + path, "HOME=" + home,
		"XDG_CONFIG_HOME=" + home, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_EDITOR=" + made.editor, "GIT_MERGE_AUTOEDIT=no",
		"CLAUDE_CODE_SESSION_ID=" + made.sid,
		"CODEX_THREAD_ID=" + made.thread}
	out, err := git.CombinedOutput()
	return string(out), err
}

// git is run, which must work.
func (made *gitRepo) git(args ...string) string {
	made.t.Helper()
	out, err := made.run(args...)
	if err != nil {
		made.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return out
}

// last is the newest commit's message as git keeps it, without the
// newlines git log puts after it.
func (made *gitRepo) last() string {
	return strings.TrimRight(made.git("log", "-1", "--format=%B"), "\n")
}

// A person commits where attrib is not installed: the hook leaves a
// commit with no session id before it looks for attrib.
//
//	behaviour: a person's commit goes through where attrib is missing
//	added: 2026-10-18
//
//game:allow test-header hooks/commit-msg is what it tests, a shell script
func TestAPersonCommitsWithoutAttrib(t *testing.T) {
	person := newCommitter(t, "", false)
	person.git("commit", "-q", "--allow-empty", "-m", "a person's")
	if got := person.last(); got != "a person's" {
		t.Errorf("message %q", got)
	}
}

// An agent with no attrib on the path is refused, and told how to fix
// it.
//
//	behaviour: an agent with no attrib is refused and told what to do
//	added: 2026-10-18
//
//game:allow test-header hooks/commit-msg is what it tests, a shell script
func TestAnAgentWithoutAttribIsTold(t *testing.T) {
	agent := newCommitter(t, "4b732342", false)
	out, err := agent.run("commit", "-q", "--allow-empty", "-m", "x")
	if err == nil || agent.last() != "root" ||
		!strings.Contains(out, "attrib is not on the PATH") ||
		!strings.Contains(out, "--no-verify") {
		t.Errorf("err %v, out %q, last %q", err, out, agent.last())
	}
}

// A Codex agent's commit goes through the installed hook script and is
// signed with its thread's id, CLAUDE_CODE_SESSION_ID empty.
//
// Anti-test: the hook's first line once looked for Claude Code's id
// alone, and this commit was kept as "a subject", unsigned and unseen.
//
//	tests: main
//	behaviour: a real commit by a Codex agent ends in its line
//	added: 2026-11-09
func TestACodexAgentsCommitIsSigned(t *testing.T) {
	agent := newCommitter(t, "", true)
	agent.thread = "01a1ba43-9e0f-7c2d"
	agent.git("commit", "-q", "--allow-empty", "-m", "a subject")
	if got := agent.last(); got != "a subject\n\njm/01a1ba43" {
		t.Errorf("message %q", got)
	}
}

// An agent's commit with -m is signed, a blank line before the line.
//
//	tests: main
//	behaviour: a real commit by an agent ends in its line
//	added: 2026-10-18
func TestAnAgentsCommitIsSigned(t *testing.T) {
	agent := newCommitter(t, "4b732342-aaaa", true)
	agent.git("commit", "-q", "--allow-empty", "-m", "a subject")
	if got := agent.last(); got != "a subject\n\njm/4b732342" {
		t.Errorf("message %q", got)
	}
}

// commit -v puts a scissors line and the diff in the file, and git keeps
// nothing below it. the line goes above it, so the commit is signed.
//
//	tests: main
//	behaviour: commit -v is signed above the diff
//	added: 2026-10-18
func TestCommitVerboseIsSigned(t *testing.T) {
	agent := newCommitter(t, "4b732342", true)
	if err := os.WriteFile(filepath.Join(agent.dir, "f"), []byte("x\n"),
		0o644); err != nil {
		t.Fatal(err)
	}
	agent.git("add", "f")
	agent.git("commit", "-q", "-v", "-e", "-m", "a subject")
	if got := agent.last(); got != "a subject\n\njm/4b732342" {
		t.Errorf("message %q", got)
	}
}

// With another comment mark, git's comments and scissors use it, and the
// hook reads them so.
//
//	tests: main
//	behaviour: another comment mark in git's config is read
//	added: 2026-10-18
func TestAnotherCommentMark(t *testing.T) {
	agent := newCommitter(t, "4b732342", true)
	if err := os.WriteFile(filepath.Join(agent.dir, "f"), []byte("x\n"),
		0o644); err != nil {
		t.Fatal(err)
	}
	agent.git("add", "f")
	agent.git("-c", "core.commentChar=;", "commit", "-q", "-v", "-e", "-m",
		"a subject")
	if got := agent.last(); got != "a subject\n\njm/4b732342" {
		t.Errorf("message %q", got)
	}
}

// An agent amending its own signed commit in an editor keeps it as it
// is: git's comments below the line do not hide it.
//
//	tests: main
//	behaviour: an amended commit keeps its one line
//	added: 2026-10-18
func TestAmendingAnOwnCommit(t *testing.T) {
	agent := newCommitter(t, "4b732342", true)
	agent.git("commit", "-q", "--allow-empty", "-m", "a subject")
	agent.git("commit", "-q", "--amend", "--allow-empty", "-e")
	if got := agent.last(); got != "a subject\n\njm/4b732342" {
		t.Errorf("message %q", got)
	}
}

// An editor left with only git's comments is refused, as nothing to
// sign: the same outcome as git's own abort. nothing is committed.
//
//	tests: main
//	behaviour: a message left empty in the editor commits nothing
//	added: 2026-10-18
func TestAnEmptyMessageAborts(t *testing.T) {
	agent := newCommitter(t, "4b732342", true)
	out, err := agent.run("commit", "--allow-empty")
	if err == nil || !strings.Contains(out, "nothing to sign") ||
		agent.last() != "root" {
		t.Errorf("err %v, out %q, last %q", err, out, agent.last())
	}
}

// With -m, git keeps a line starting with #. the signature goes after
// it, so the commit still ends in the signature.
//
//	tests: main
//	behaviour: the line goes after a # line that git keeps
//	added: 2026-10-18
func TestAHashLineKeptByGitIsSignedAfter(t *testing.T) {
	agent := newCommitter(t, "4b732342", true)
	agent.git("commit", "-q", "--allow-empty", "-m",
		"a subject\n\n#123 was the cause")
	want := "a subject\n\n#123 was the cause\n\njm/4b732342"
	if got := agent.last(); got != want {
		t.Errorf("message %q", got)
	}
}

// -m '#5 fixed' is all one # line, and git keeps it: no editor ran. it
// is signed, not left unsigned.
//
//	tests: main
//	behaviour: a message that is one # line is signed
//	added: 2026-10-18
func TestAMessageOfOneHashLineIsSigned(t *testing.T) {
	agent := newCommitter(t, "4b732342", true)
	agent.git("commit", "-q", "--allow-empty", "-m", "#5 fixed")
	if got := agent.last(); got != "#5 fixed\n\njm/4b732342" {
		t.Errorf("message %q", got)
	}
}

// -m subject -m '# notes': git keeps the notes, and the line ends the
// commit after them.
//
//	tests: main
//	behaviour: notes given by a second -m stay, and the line ends them
//	added: 2026-10-18
func TestNotesAfterTheSubjectAreSignedAfter(t *testing.T) {
	agent := newCommitter(t, "4b732342", true)
	agent.git("commit", "-q", "--allow-empty", "-m", "a subject", "-m",
		"# notes")
	if got := agent.last(); got != "a subject\n\n# notes\n\njm/4b732342" {
		t.Errorf("message %q", got)
	}
}

// -F of a message with a scissors-shaped line: with no editor git cuts
// nothing and keeps what is below it, so the line ends the commit.
// amending it after in an editor leaves it signed.
//
//	tests: main
//	behaviour: a scissors line from a file is kept, and the commit signed
//	added: 2026-10-18
func TestAScissorsShapedLineFromAFile(t *testing.T) {
	agent := newCommitter(t, "4b732342", true)
	file := filepath.Join(filepath.Dir(agent.dir), "msg")
	body := "a subject\n#" + scissors + "\nbelow it\n"
	if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	agent.git("commit", "-q", "--allow-empty", "-F", file)
	want := "a subject\n#" + scissors + "\nbelow it\n\njm/4b732342"
	if got := agent.last(); got != want {
		t.Errorf("-F: message %q", got)
	}
	agent.git("commit", "-q", "--amend", "--allow-empty", "-e")
	if got := agent.last(); !strings.HasSuffix(got, "\n\njm/4b732342") {
		t.Errorf("amended: message %q", got)
	}
}

// A merge's message has no newline at its end. the line still goes on a
// line of its own, after a blank one, and the subject is git's.
//
//	tests: main
//	behaviour: a merge is signed below git's own subject
//	added: 2026-10-18
func TestAMergeIsSignedBelowItsSubject(t *testing.T) {
	agent := newCommitter(t, "4b732342", true)
	agent.git("checkout", "-q", "-b", "side")
	agent.git("commit", "-q", "--allow-empty", "-m", "on the side")
	agent.git("checkout", "-q", "-")
	agent.git("commit", "-q", "--allow-empty", "-m", "on main")
	agent.git("merge", "-q", "--no-ff", "side")
	got := agent.last()
	subject, _, _ := strings.Cut(got, "\n")
	if subject != "Merge branch 'side'" ||
		!strings.HasSuffix(got, "\n\njm/4b732342") {
		t.Errorf("message %q", got)
	}
}

// A pasted line of another session's is refused, and the refusal says
// what to do next. nothing is committed.
//
//	tests: main
//	behaviour: a pasted line commits nothing, and says what to do next
//	added: 2026-10-18
func TestAPastedLineIsRefusedWithTheNextStep(t *testing.T) {
	agent := newCommitter(t, "4b732342", true)
	out, err := agent.run("commit", "--allow-empty", "-m",
		"a subject\n\np/9a248f2b")
	if err == nil || agent.last() != "root" ||
		!strings.Contains(out, "take that line out") ||
		!strings.Contains(out, "--no-verify") {
		t.Errorf("err %v, out %q, last %q", err, out, agent.last())
	}
}

// GIT_EDITOR=: skips the editor of an --amend, and git still cleans the
// message as edited: its comment block is in the file. an agent's own
// signed commit amended so is left as it is.
//
//	tests: main
//	behaviour: an amend with the editor skipped keeps its one line
//	added: 2026-10-18
func TestAnAmendWithTheEditorSkipped(t *testing.T) {
	agent := newCommitter(t, "4b732342", true)
	agent.git("commit", "-q", "--allow-empty", "-m", "a subject")
	agent.editor = ":"
	agent.git("commit", "-q", "--amend", "--allow-empty")
	if got := agent.last(); got != "a subject\n\njm/4b732342" {
		t.Errorf("message %q", got)
	}
}

// GIT_EDITOR=: with no message leaves git's empty message: its comment
// block under a blank line. it is refused, as nothing to sign, and
// nothing is committed.
//
//	tests: main
//	behaviour: no message with the editor skipped commits nothing
//	added: 2026-10-18
func TestNoMessageWithTheEditorSkipped(t *testing.T) {
	agent := newCommitter(t, "4b732342", true)
	agent.editor = ":"
	out, err := agent.run("commit", "--allow-empty")
	if err == nil || !strings.Contains(out, "nothing to sign") ||
		agent.last() != "root" {
		t.Errorf("err %v, out %q, last %q", err, out, agent.last())
	}
}

// impostor is a program called attrib in a directory of its own, which
// does not answer --age as attrib does.
func impostor(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "attrib")
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 2\n"),
		0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// Some other attrib may come first on the path, such as an old link to
// cassowary's attrib.py. It is found out and named, and the commit is
// refused. The hook says to name attrib-road's. It says to leave the
// other alone, since the PATH is shared.
//
//	behaviour: another program called attrib is found out and named
//	added: 2026-10-18
//
//game:allow test-header hooks/commit-msg is what it tests, a shell script
func TestAnotherAttribFirstOnThePath(t *testing.T) {
	agent := newCommitter(t, "4b732342", true)
	other := impostor(t)
	agent.first = filepath.Dir(other)
	out, err := agent.run("commit", "--allow-empty", "-m", "a subject")
	if err == nil || agent.last() != "root" ||
		!strings.Contains(out, "first on the PATH is "+other+",") ||
		!strings.Contains(out, "git config\nattrib.bin") ||
		!strings.Contains(out, "it may be someone else's") ||
		strings.Contains(out, "take it off") {
		t.Errorf("err %v, out %q, last %q", err, out, agent.last())
	}
}

// The attrib the repository names in attrib.bin signs, whatever comes
// first on the PATH. That is how the vorrh's repositories sign while the
// PATH holds someone else's attrib.
//
//	tests: main
//	behaviour: attrib.bin signs, whatever is first on the PATH
//	added: 2026-10-18
func TestAttribBinSignsWhateverIsOnThePath(t *testing.T) {
	agent := newCommitter(t, "4b732342", false)
	agent.first = filepath.Dir(impostor(t))
	agent.git("config", "attrib.bin", attribPath(t))
	agent.git("commit", "-q", "--allow-empty", "-m", "a subject")
	if got := agent.last(); got != "a subject\n\njm/4b732342" {
		t.Errorf("message %q", got)
	}
}

// keel's hooks have no attrib on the PATH at all. There attrib.bin
// signs.
//
//	tests: main
//	behaviour: attrib.bin signs with no attrib on the PATH
//	added: 2026-10-18
func TestAttribBinSignsWithNoAttribOnThePath(t *testing.T) {
	agent := newCommitter(t, "4b732342", false)
	agent.git("config", "attrib.bin", attribPath(t))
	agent.git("commit", "-q", "--allow-empty", "-m", "a subject")
	if got := agent.last(); got != "a subject\n\njm/4b732342" {
		t.Errorf("message %q", got)
	}
}

// attrib.bin naming nothing that runs is refused with what it names.
// So is attrib.bin naming a program that is not attrib-road's, and one
// that is not a full path. Each is said as attrib.bin's, with the config
// file that sets it.
//
//	behaviour: a wrong attrib.bin is refused, with the file that sets it
//	added: 2026-10-18
//
//game:allow test-header hooks/commit-msg is what it tests, a shell script
func TestAttribBinNamingTheWrongThingIsRefused(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "attrib")
	other := impostor(t)
	for named, says := range map[string]string{
		missing: "the attrib attrib.bin names " + missing +
			", which is not a",
		other:        "the attrib attrib.bin names " + other + ",",
		"bin/attrib": "attrib.bin is bin/attrib, which is not a full",
		"~/attrib":   "attrib.bin is ~/attrib, which is not a full",
	} {
		agent := newCommitter(t, "4b732342", true)
		agent.git("config", "attrib.bin", named)
		out, err := agent.run("commit", "--allow-empty", "-m", "x")
		if err == nil || agent.last() != "root" ||
			!strings.Contains(out, says) ||
			!strings.Contains(out, "file:.git/config sets") {
			t.Errorf("%s: err %v, out %q, last %q", named, err, out,
				agent.last())
		}
	}
}

// Relative attrib.bin paths would run a program the repository holds.
// The hook refuses one before anything runs.
//
//	behaviour: a relative attrib.bin runs nothing from the repository
//	added: 2026-10-18
//
//game:allow test-header hooks/commit-msg is what it tests, a shell script
func TestARelativeAttribBinRunsNothing(t *testing.T) {
	agent := newCommitter(t, "4b732342", true)
	ran := filepath.Join(t.TempDir(), "ran")
	inTree := filepath.Join(agent.dir, "bin", "attrib")
	if err := os.MkdirAll(filepath.Dir(inTree), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(inTree, []byte("#!/bin/sh\ntouch "+ran+"\n"),
		0o755); err != nil {
		t.Fatal(err)
	}
	agent.git("config", "attrib.bin", "bin/attrib")
	out, err := agent.run("commit", "--allow-empty", "-m", "x")
	if _, made := os.Stat(ran); made == nil || err == nil {
		t.Errorf("the repository's bin/attrib ran: err %v, out %q", err,
			out)
	}
}

// Commits made from a subdirectory are signed by attrib.bin too, and a
// path with a space in it is taken whole.
//
//	tests: main
//	behaviour: attrib.bin signs from a subdirectory, spaces and all
//	added: 2026-10-18
func TestAttribBinFromASubdirectoryAndAPathWithASpace(t *testing.T) {
	agent := newCommitter(t, "4b732342", false)
	spaced := filepath.Join(t.TempDir(), "a dir", "attrib")
	if err := os.MkdirAll(filepath.Dir(spaced), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(attribPath(t), spaced); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(agent.dir, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	agent.git("config", "attrib.bin", spaced)
	agent.git("-C", "sub", "commit", "-q", "--allow-empty", "-m", "deep")
	if got := agent.last(); got != "deep\n\njm/4b732342" {
		t.Errorf("message %q", got)
	}
}
