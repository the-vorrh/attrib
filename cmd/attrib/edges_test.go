package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Verify with no session id says so, and reads nothing.
//
//	tests: verify, session, lineFor
//	behaviour: with no session id, verify says so and exits 1
//	added: 2026-10-18
func TestVerifyWithNoSession(t *testing.T) {
	repo(t, "jean-marie okafor")
	noSession(t)
	code, _, errs := run("verify", message(t, "a\n\njm/4b732342\n"))
	if code != 1 || !strings.Contains(errs, "no session id") {
		t.Errorf("code %d, errs %q", code, errs)
	}
}

// Verify of a file that is not there names it, rather than calling it
// unsigned.
//
//	tests: verify
//	behaviour: a file that is not there is named, not called unsigned
//	added: 2026-10-18
func TestVerifyOfNoFile(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	gone := filepath.Join(t.TempDir(), "gone")
	code, _, errs := run("verify", gone)
	if code != 1 || !strings.Contains(errs, gone) ||
		strings.Contains(errs, "carries no signature") {
		t.Errorf("code %d, errs %q", code, errs)
	}
}

// The hook reads a message before it writes to it: a message it may
// write but not read is refused, not signed blind.
//
//	tests: hook
//	behaviour: a message that cannot be read is refused, not signed blind
//	added: 2026-10-18
func TestTheHookReadsBeforeItWrites(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	path := message(t, "p/9a248f2b\n")
	if err := os.Chmod(path, 0o200); err != nil {
		t.Fatal(err)
	}
	code, _, errs := run("hook", path)
	os.Chmod(path, 0o600)
	if code != 1 || !strings.Contains(errs, "permission denied") ||
		read(t, path) != "p/9a248f2b\n" {
		t.Errorf("code %d, errs %q, message %q", code, errs,
			read(t, path))
	}
}

// A message the hook may read but not write is refused, saying why.
//
//	tests: hook, replace
//	behaviour: a message that cannot be written is refused, saying why
//	added: 2026-10-18
func TestTheHookSaysWhyItCannotWrite(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	path := message(t, "a subject\n")
	if err := os.Chmod(path, 0o400); err != nil {
		t.Fatal(err)
	}
	code, _, errs := run("hook", path)
	if code != 1 || !strings.Contains(errs, "permission denied") ||
		read(t, path) != "a subject\n" {
		t.Errorf("code %d, errs %q", code, errs)
	}
}

// A message with only comment lines or nothing has nothing to sign: it
// is refused, saying so, and left as it was. git would abort the empty
// ones; -m '#5 fixed' would commit unsigned, and is stopped here.
//
//	tests: hook, gitMessage.empty, gitMessage.lines
//	behaviour: a message of comments or nothing is refused and left alone
//	added: 2026-10-18
func TestTheHookRefusesNothingToSign(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	for _, body := range []string{"", "\n\n", "# only a comment\n#\n",
		"\n# Please enter the commit message\n", "#5 fixed\n"} {
		path := message(t, body)
		code, _, errs := run("hook", path)
		if code != 1 || !strings.Contains(errs, "nothing to sign") ||
			!strings.Contains(errs, "--no-verify") ||
			read(t, path) != body {
			t.Errorf("%q: code %d, errs %q, message %q", body, code,
				errs, read(t, path))
		}
	}
}

// cut is git's own cut line as -v writes it: the scissors, then git's
// comment under it, then the diff.
const cut = "#" + scissors + "\n# Do not modify or remove the line " +
	"above.\ndiff --git a/f b/f\n"

// After an editor, the line goes last above git's cut, after the
// comment lines: git strips the comments, and the line ends the commit.
//
//	tests: hook, gitMessage.signedWith
//	behaviour: the line goes after the comments and above git's cut
//	added: 2026-10-18
func TestTheLineGoesAfterTheComments(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	for body, want := range map[string]string{
		"a subject\n\n# Please enter\n#\n": "a subject\n\n" +
			"# Please enter\n#\n\njm/4b732342\n",
		"a subject\n\n#123 was the cause": "a subject\n\n" +
			"#123 was the cause\n\njm/4b732342\n",
		"a subject\n# c\n" + cut: "a subject\n# c\n\njm/4b732342\n" +
			cut,
	} {
		path := message(t, body)
		if code, _, errs := run("hook", path); code != 0 ||
			read(t, path) != want {
			t.Errorf("%q: code %d, errs %q, message %q", body, code,
				errs, read(t, path))
		}
	}
}

// The message keeps its file's mode when it is signed.
//
//	tests: hook, replace
//	behaviour: a signed message's file keeps its mode
//	added: 2026-10-18
func TestTheMessageKeepsItsMode(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	path := message(t, "a subject\n")
	if err := os.Chmod(path, 0o640); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := run("hook", path); code != 0 {
		t.Fatalf("code %d, errs %q", code, errs)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o640 {
		t.Errorf("mode %v, err %v", info.Mode().Perm(), err)
	}
}

// When nothing can be written beside the message, it is left as it was
// and the hook says why: a failed write never loses the message.
//
//	tests: hook, replace
//	behaviour: a write that fails leaves the message as it was
//	added: 2026-10-18
func TestAFailedWriteLeavesTheMessage(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	path := message(t, "a subject\n")
	dir := filepath.Dir(path)
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	code, _, errs := run("hook", path)
	os.Chmod(dir, 0o700)
	if code != 1 || !strings.Contains(errs, "permission denied") ||
		read(t, path) != "a subject\n" {
		t.Errorf("code %d, errs %q, message %q", code, errs,
			read(t, path))
	}
}

// A message that is only this session's line is left as it is: it ends
// in the line, so it is not a pasted one.
//
//	tests: hook, gitMessage.signedBy, signatureOf
//	behaviour: a message of only this session's line is signed already
//	added: 2026-10-18
func TestAMessageOfOnlyTheLine(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	path := message(t, "jm/4b732342\n")
	if code, _, errs := run("hook", path); code != 0 ||
		read(t, path) != "jm/4b732342\n" {
		t.Errorf("code %d, errs %q, message %q", code, errs,
			read(t, path))
	}
	if got := signatureOf("jm/4b732342"); got != "jm/4b732342" {
		t.Errorf("a message of one line signs %q", got)
	}
}

// A socket named for pid 1 gives pid 1, and one whose digits are more
// than an int holds gives null: no process has that pid.
//
//	tests: pidOf
//	behaviour: pid 1 is read, and one too big for an int is null
//	added: 2026-10-18
func TestASocketForPidOne(t *testing.T) {
	if got := pidOf("/tmp/cc-socks/1.sock"); got != 1 {
		t.Errorf("pid %v", got)
	}
	if got := pidOf("/tmp/99999999999999999999.sock"); got != nil {
		t.Errorf("an overflowing pid is %v", got)
	}
}

// A file that begins with git's cut holds nothing git keeps: the diff
// below it is not the message. it is refused, as nothing to sign, and
// left as it was.
//
//	tests: hook, cleanup.read, gitMessage.empty
//	behaviour: a file that begins with git's cut has nothing to sign
//	added: 2026-10-18
func TestScissorsOnTheFirstLine(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	path := message(t, cut)
	code, _, errs := run("hook", path)
	if code != 1 || !strings.Contains(errs, "nothing to sign") ||
		read(t, path) != cut {
		t.Errorf("code %d, errs %q, message %q", code, errs,
			read(t, path))
	}
}

// With no editor (GIT_EDITOR is ":", as git sets it for -m and -F), git
// keeps lines starting with # and cuts nothing. so they are the message,
// and the line goes after them.
//
//	tests: hook, cleanupIn, cleanup.read
//	behaviour: with no editor, lines starting with # are the message
//	added: 2026-10-18
func TestWithNoEditorHashLinesAreTheMessage(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	t.Setenv("GIT_EDITOR", ":")
	for body, want := range map[string]string{
		"#5 fixed\n": "#5 fixed\n\njm/4b732342\n",
		"a subject\n\n# notes\n": "a subject\n\n# notes\n\n" +
			"jm/4b732342\n",
		"a subject\n#" + scissors + "\nbelow it\n": "a subject\n#" +
			scissors + "\nbelow it\n\njm/4b732342\n",
	} {
		path := message(t, body)
		if code, _, errs := run("hook", path); code != 0 ||
			read(t, path) != want {
			t.Errorf("%q: code %d, errs %q, message %q", body, code,
				errs, read(t, path))
		}
	}
}

// With GIT_EDITOR ":" git may strip comments or keep them. a message
// ending in the line with git's comment block below is signed already;
// git's empty message, its block under a blank first line, is nothing
// to sign; a # line with no blank above is the message, and is signed.
//
//	tests: hook, gitMessage.signedBy, gitMessage.empty
//	behaviour: when git may keep comments or not, either way will do
//	added: 2026-10-18
func TestWithTheEditorSkippedEachCheckHoldsBothWays(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	t.Setenv("GIT_EDITOR", ":")
	block := "# Please enter the commit message\n#\n# On branch x\n"
	signed := "a subject\n\njm/4b732342\n\n" + block
	path := message(t, signed)
	if code, _, errs := run("hook", path); code != 0 ||
		read(t, path) != signed {
		t.Errorf("amend: code %d, errs %q, message %q", code, errs,
			read(t, path))
	}
	for _, empty := range []string{"\n" + block, cut} {
		path = message(t, empty)
		code, _, errs := run("hook", path)
		if code != 1 || !strings.Contains(errs, "nothing to sign") ||
			read(t, path) != empty {
			t.Errorf("%q: code %d, errs %q", empty, code, errs)
		}
	}
}

// commit.cleanup default is the same as none: after an editor, git
// strips, so a message of only comments is nothing to sign.
//
//	tests: hook, cleanupIn
//	behaviour: commit.cleanup default strips comments after an editor
//	added: 2026-10-18
func TestCleanupDefaultIsNone(t *testing.T) {
	dir := repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	out, err := exec.Command("git", "-C", dir, "config", "commit.cleanup",
		"default").CombinedOutput()
	if err != nil {
		t.Fatalf("%v %s", err, out)
	}
	code, _, errs := run("hook", message(t, "#5 fixed\n"))
	if code != 1 || !strings.Contains(errs, "nothing to sign") {
		t.Errorf("code %d, errs %q", code, errs)
	}
}

// After an editor, a pasted line is judged with git's comments out: it
// signs as another session, though comments follow it in the file.
//
//	tests: hook, gitMessage.pasted, gitMessage.body
//	behaviour: another session's line above git's comments is refused
//	added: 2026-10-18
func TestAPastedLineAboveGitsComments(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	path := message(t, "a subject\n\np/9a248f2b\n\n# Please enter\n")
	code, _, errs := run("hook", path)
	if code != 1 || !strings.Contains(errs, "signs p/9a248f2b") {
		t.Errorf("code %d, errs %q", code, errs)
	}
}

// commit.cleanup in git's config overrides the editor's default: strip
// drops # lines with no editor, and whitespace keeps them after one.
//
//	tests: hook, cleanupIn, gitConfig
//	behaviour: commit.cleanup overrides what the editor implies
//	added: 2026-10-18
func TestCommitCleanupIsRead(t *testing.T) {
	dir := repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	for _, each := range []struct{ cleanup, editor, body string }{
		{"strip", ":", "# only\n"},
		{"whitespace", "vi", "# kept\n"},
	} {
		out, err := exec.Command("git", "-C", dir, "config",
			"commit.cleanup", each.cleanup).CombinedOutput()
		if err != nil {
			t.Fatalf("%v %s", err, out)
		}
		t.Setenv("GIT_EDITOR", each.editor)
		code, _, errs := run("hook", message(t, each.body))
		refused := strings.Contains(errs, "nothing to sign")
		if (each.cleanup == "strip") != refused ||
			refused != (code == 1) {
			t.Errorf("%s: code %d, errs %q", each.cleanup, code,
				errs)
		}
	}
}

// With commit.cleanup scissors, git cuts at the scissors line after an
// editor even when no comment of git's follows it.
//
//	tests: hook, cleanupIn, cleanup.read
//	behaviour: commit.cleanup scissors cuts at any scissors line
//	added: 2026-10-18
func TestCleanupScissorsCuts(t *testing.T) {
	dir := repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	out, err := exec.Command("git", "-C", dir, "config", "commit.cleanup",
		"scissors").CombinedOutput()
	if err != nil {
		t.Fatalf("%v %s", err, out)
	}
	body := "a subject\n#" + scissors + "\nbelow it\n"
	path := message(t, body)
	want := "a subject\n\njm/4b732342\n#" + scissors + "\nbelow it\n"
	if code, _, errs := run("hook", path); code != 0 ||
		read(t, path) != want {
		t.Errorf("code %d, errs %q, message %q", code, errs,
			read(t, path))
	}
}

// After an editor, a cut line is git's only when git's comment follows
// it. one typed with plain text under it, one that ends the file, and
// one with nothing after but the end are not cut at; one followed by a
// comment with no newline at the end is.
//
//	tests: hook, cleanup.read
//	behaviour: a scissors line is a cut only with git's comment under it
//	added: 2026-10-18
func TestOnlyGitsCutIsCutAt(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	line := "#" + scissors
	for body, want := range map[string]string{
		"a subject\n" + line + "\nbelow it\n": "a subject\n" + line +
			"\nbelow it\n\njm/4b732342\n",
		"a subject\n" + line: "a subject\n" + line +
			"\n\njm/4b732342\n",
		"a subject\n" + line + "\n# git's": "a subject\n\n" +
			"jm/4b732342\n" + line + "\n# git's",
	} {
		path := message(t, body)
		if code, _, errs := run("hook", path); code != 0 ||
			read(t, path) != want {
			t.Errorf("%q: code %d, errs %q, message %q", body, code,
				errs, read(t, path))
		}
	}
}

// verify of an empty file says it carries no signature.
//
//	tests: verify, whyNot
//	behaviour: an empty file is said to carry no signature
//	added: 2026-10-18
func TestVerifyOfAnEmptyFile(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	code, _, errs := run("verify", message(t, ""))
	if code != 1 || !strings.Contains(errs, "carries no signature") {
		t.Errorf("code %d, errs %q", code, errs)
	}
}

// The cut line is a whole line: one that only starts with it is not.
//
//	tests: hook, cleanup.read
//	behaviour: a line that only starts like the cut is not one
//	added: 2026-10-18
func TestTheCutIsAWholeLine(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	body := "a subject\n#" + scissors + " and more\n# c\nbelow\n"
	path := message(t, body)
	if code, _, errs := run("hook", path); code != 0 ||
		read(t, path) != body+"\njm/4b732342\n" {
		t.Errorf("code %d, errs %q, message %q", code, errs,
			read(t, path))
	}
}

// verify reads a stored message whole: a line starting with # is part
// of it, so one ending in such a line is not signed, and one of only
// such lines carries no signature.
//
//	tests: verify, whyNot, nearSignatures
//	behaviour: in a stored message, a line starting with # is part of it
//	added: 2026-10-18
func TestVerifyReadsAStoredMessageWhole(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	code, _, errs := run("verify", message(t, "# a comment\n"))
	if code != 1 || !strings.Contains(errs, "carries no signature") {
		t.Errorf("only #: code %d, errs %q", code, errs)
	}
	code, _, errs = run("verify",
		message(t, "a subject\n\njm/4b732342\n#123 after it\n"))
	if code != 1 || !strings.Contains(errs, "not the last line") {
		t.Errorf("# after: code %d, errs %q", code, errs)
	}
}

// main runs the verb its words ask for: the test binary, run again as
// attrib, signs.
//
//	tests: main
//	behaviour: the program runs the verb its words ask for
//	added: 2026-10-18
func TestMainRunsTheVerbAsked(t *testing.T) {
	if os.Getenv("ATTRIB_AS_MAIN") == "1" {
		words := strings.Fields(os.Getenv("ATTRIB_ARGS"))
		os.Args = append([]string{"attrib"}, words...)
		main()
		return
	}
	dir := repo(t, "jean-marie okafor")
	child := exec.Command(os.Args[0],
		"-test.run=^TestMainRunsTheVerbAsked$")
	child.Env = append(os.Environ(), "ATTRIB_AS_MAIN=1",
		"ATTRIB_ARGS=sign "+dir, "CLAUDE_CODE_SESSION_ID=4b732342")
	out, err := child.Output()
	if err != nil || string(out) != "jm/4b732342\n" {
		t.Errorf("err %v, out %q", err, out)
	}
}

// The comment mark is read from git's config: commentString before
// commentChar, and # when neither is set. git's auto picks a mark no
// hook can see, so it is read as #.
//
//	tests: commentMark, gitConfig
//	behaviour: the mark is commentString, else commentChar, else #
//	added: 2026-12-26
func TestTheCommentMarkIsGits(t *testing.T) {
	for _, each := range []struct{ text, char, want string }{
		{"", "", "#"},
		{"", ";", ";"},
		{"//", "", "//"},
		{"//", ";", "//"},
		{"", "auto", "#"},
		{"auto", ";", ";"},
	} {
		dir := repo(t, "jean-marie okafor")
		t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
		t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
		for key, value := range map[string]string{
			"core.commentString": each.text,
			"core.commentChar":   each.char,
		} {
			if value == "" {
				continue
			}
			out, err := exec.Command("git", "-C", dir, "config", key,
				value).CombinedOutput()
			if err != nil {
				t.Fatalf("%v %s", err, out)
			}
		}
		if got := commentMark(dir); got != each.want {
			t.Errorf("string %q, char %q: %q, want %q", each.text,
				each.char, got, each.want)
		}
	}
}
