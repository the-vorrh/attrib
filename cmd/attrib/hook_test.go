package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// repo is a git repository with name as its user.name, made without the
// template's hooks, and the directory a test runs in moved into it.
func repo(t *testing.T, name string) string {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q", "--template=", dir},
		{"-C", dir, "config", "user.name", name},
	} {
		out, err := exec.Command("git", args...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	t.Chdir(dir)
	return dir
}

// noSession leaves the test with no session in either harness's
// variable, as a person's shell has, whatever harness runs the tests.
func noSession(t *testing.T) {
	t.Helper()
	t.Setenv(claudeSession, "")
	t.Setenv(codexThread, "")
}

// message writes a commit message to a file and is its path.
func message(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "COMMIT_EDITMSG")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// run is attrib run with args, its exit, what it wrote and what it said.
func run(args ...string) (int, string, string) {
	var out, errs strings.Builder
	code := tool().Run(args, &out, &errs)
	return code, out.String(), errs.String()
}

// read is a file's text.
func read(t *testing.T, path string) string {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(got)
}

// The line is the initials of git's user.name and the id's first field.
//
//	tests: sign, dirFrom, lineFor
//	behaviour: the line is the initials and the id's first field
//	added: 2026-10-18
func TestSignIsTheInitialsAndTheIdsFirstField(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342-aaaa-bbbb")
	if code, out, errs := run("sign"); code != 0 ||
		out != "jm/4b732342\n" {
		t.Errorf("code %d, out %q, errs %q", code, out, errs)
	}
}

// With no session id, no user.name, or a line the grammar would not read
// as a signature, nothing is signed, and the refusal says why.
//
//	tests: sign, lineFor
//	behaviour: a line the grammar would not read is refused, saying why
//	added: 2026-10-18
func TestSignRefusesWhatCannotSign(t *testing.T) {
	for _, each := range []struct {
		name, sid, says string
	}{
		{"jean-marie okafor", "", "no session id"},
		{"", "4b732342", "no user.name"},
		{"a b c d e f", "4b732342", "is not a signature"},
		{"jean okafor", "zz732342", "is not a signature"},
		{"jean okafor", "4b73", "is not a signature"},
		{"Øystein okafor", "4b732342", "is not a signature"},
	} {
		repo(t, each.name)
		t.Setenv("CLAUDE_CODE_SESSION_ID", each.sid)
		code, out, errs := run("sign")
		if code != 1 || out != "" ||
			!strings.Contains(errs, each.says) {
			t.Errorf("%q %q: code %d, out %q, errs %q", each.name,
				each.sid, code, out, errs)
		}
	}
}

// The hook does nothing for a person: no session id, nothing added and
// nothing refused.
//
//	tests: hook, session
//	behaviour: with no session id, a message is left as it is
//	added: 2026-10-18
func TestTheHookLeavesAPersonsCommitAlone(t *testing.T) {
	repo(t, "jean-marie okafor")
	noSession(t)
	path := message(t, "a person's commit\n")
	if code, _, errs := run("hook", path); code != 0 ||
		read(t, path) != "a person's commit\n" {
		t.Errorf("code %d, errs %q, message %q", code, errs,
			read(t, path))
	}
}

// hookSigned is the exit of a hook that signed. It's defined: pzm gives
// a verb that worked 0.
const hookSigned = 0

// A Codex agent is an agent: with only CODEX_THREAD_ID set, the hook
// signs with the first field of the thread's id.
//
// Anti-test: before Codex was read, this commit was taken for a
// person's and left unsigned, with no error.
//
//	tests: hook, session
//	behaviour: with only a Codex thread's id, that id signs
//	added: 2026-11-09
func TestTheHookSignsForACodexThread(t *testing.T) {
	repo(t, "jean-marie okafor")
	noSession(t)
	t.Setenv(codexThread, "01a1ba43-9e0f-7c2d")
	path := message(t, "a subject\n")
	if code, _, errs := run("hook", path); code != hookSigned ||
		read(t, path) != "a subject\n\njm/01a1ba43\n" {
		t.Errorf("code %d, errs %q, message %q", code, errs,
			read(t, path))
	}
}

// A process with both ids is Claude Code's: its id signs, not Codex's.
//
// Anti-test: the Codex id is not the one in the line.
//
//	tests: hook, session
//	behaviour: with both ids, Claude Code's signs
//	added: 2026-11-09
func TestClaudeCodesIdComesFirst(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv(claudeSession, "4b732342-aaaa")
	t.Setenv(codexThread, "01a1ba43-9e0f")
	path := message(t, "a subject\n")
	if code, _, errs := run("hook", path); code != hookSigned {
		t.Fatalf("code %d, errs %q", code, errs)
	}
	got := read(t, path)
	if got != "a subject\n\njm/4b732342\n" ||
		strings.Contains(got, "01a1ba43") {
		t.Errorf("message %q", got)
	}
}

// The hook adds the line to a message that has none, after a blank line.
//
//	tests: hook, gitMessage.signedWith, replace
//	behaviour: a message with no line is given one after a blank line
//	added: 2026-10-18
func TestTheHookSigns(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342-aaaa")
	path := message(t, "a subject\n\na body\n")
	if code, _, errs := run("hook", path); code != 0 ||
		read(t, path) != "a subject\n\na body\n\njm/4b732342\n" {
		t.Errorf("code %d, errs %q, message %q", code, errs,
			read(t, path))
	}
}

// A message already ending in this session's line is left as it is,
// trailing whitespace and all.
//
//	tests: hook, gitMessage.signedBy, gitMessage.ends, endsIn
//	behaviour: a message that is signed already is not touched
//	added: 2026-10-18
func TestTheHookLeavesASignedMessage(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	body := "a subject\n\njm/4b732342  \n"
	path := message(t, body)
	if code, _, errs := run("hook", path); code != 0 ||
		read(t, path) != body {
		t.Errorf("code %d, errs %q, message %q", code, errs,
			read(t, path))
	}
}

// A message with another's signature on any line is refused and left as
// it was: the id is wrong, or another commit's line was pasted. that is
// commit-msg-attrib's grep, which looks at every line.
//
//	tests: hook, gitMessage.pasted, whyNot
//	behaviour: another's signature on any line is refused
//	added: 2026-10-18
func TestTheHookRefusesAnothersSignature(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	for body, says := range map[string]string{
		"a subject\n\np/9a248f2b\n": "signs p/9a248f2b and this " +
			"session is jm/4b732342",
		"who wrote it:\np/9a248f2b\nnot this one\n": "not the last " +
			"line",
	} {
		path := message(t, body)
		code, _, errs := run("hook", path)
		if code != 1 || !strings.Contains(errs, says) ||
			read(t, path) != body {
			t.Errorf("%q: code %d, errs %q, message %q", body, code,
				errs, read(t, path))
		}
	}
}

// A decorated line is not a signature to the hook's eye, so the line is
// added after it; verify would have said it was meant as one.
//
//	tests: hook, gitMessage.pasted
//	behaviour: a decorated line does not count, and the line is added
//	added: 2026-10-18
func TestTheHookSignsUnderADecoratedLine(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	path := message(t, "a subject\n\n-- jm/4b732342\n")
	want := "a subject\n\n-- jm/4b732342\n\njm/4b732342\n"
	if code, _, _ := run("hook", path); code != 0 ||
		read(t, path) != want {
		t.Errorf("code %d, message %q", code, read(t, path))
	}
}

// A session that cannot sign does not commit: the hook refuses.
//
//	tests: hook, lineFor
//	behaviour: a session that cannot sign does not commit
//	added: 2026-10-18
func TestTheHookRefusesWhenItCannotSign(t *testing.T) {
	repo(t, "")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	path := message(t, "a subject\n")
	code, _, errs := run("hook", path)
	refused := "cannot sign, so this commit is refused"
	if code != 1 || read(t, path) != "a subject\n" ||
		!strings.Contains(errs, refused) {
		t.Errorf("code %d, errs %q", code, errs)
	}
}

// Verify is nothing for a message ending in the line, and says why not
// for the three ways a message can miss it.
//
//	tests: verify, whyNot, endsIn
//	behaviour: a signed message passes, and each miss says why
//	added: 2026-10-18
func TestVerifySaysWhyNot(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	code, _, errs := run("verify", message(t, "a\n\njm/4b732342\n"))
	if code != 0 {
		t.Errorf("signed: code %d, errs %q", code, errs)
	}
	for body, says := range map[string]string{
		"a\n\np/9a248f2b": "this message signs p/9a248f2b and this " +
			"session is jm/4b732342",
		"a\n\n(jm/4b732342)": "not one (decorated):\n  " +
			"(jm/4b732342)\nit wants jm/4b732342 alone on its " +
			"last line",
		"a\n\nno line here": "this message carries no signature; it " +
			"wants jm/4b732342 as its last line",
	} {
		code, _, errs := run("verify", message(t, body))
		if code != 1 || !strings.Contains(errs, says) {
			t.Errorf("%q: code %d, errs %q", body, code, errs)
		}
	}
}

// Each verb refuses words it does not take, and runs nothing. pzm gives
// a verb's own refusal exit 1, where attrib.py exited 2; the pages say
// so.
//
//	tests: sign, verify, hook, whoami
//	behaviour: each verb refuses words it does not take
//	added: 2026-10-18
func TestVerbsRefuseTheWrongWords(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "4b732342")
	for want, args := range map[string][]string{
		"sign takes a directory at most":   {"sign", "a", "b"},
		"verify takes a message file":      {"verify", "a", "b", "x"},
		"verify takes a message file: at":  {"verify"},
		"hook takes the message file":      {"hook", "a", "b"},
		"hook takes the message file git":  {"hook"},
		"whoami takes a directory at most": {"whoami", "a", "b"},
	} {
		if code, out, errs := run(args...); code != 1 || out != "" ||
			!strings.Contains(errs, want) {
			t.Errorf("%v: code %d, out %q, errs %q", args, code,
				out, errs)
		}
	}
}

// A dry run says the line it would write and writes nothing. It refuses
// what the hook would, in the same words.
//
//	tests: hook, gitMessage.pasted
//	behaviour: a dry run says the line, refuses the same, writes nothing
//	added: 2026-12-26
func TestADryRunWritesNothing(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv(claudeSession, "4b732342")
	path := message(t, "a subject\n")
	code, out, errs := run("hook", "--dry-run", path)
	if code != hookSigned || out != "would sign it jm/4b732342\n" ||
		read(t, path) != "a subject\n" {
		t.Errorf("code %d, out %q, errs %q, message %q", code, out, errs,
			read(t, path))
	}
	pasted := message(t, "a subject\n\np/9a248f2b\n")
	code, out, errs = run("hook", "--dry-run", pasted)
	if code == hookSigned || out != "" ||
		!strings.Contains(errs, "signs p/9a248f2b") {
		t.Errorf("pasted: code %d, out %q, errs %q", code, out, errs)
	}
}

// A message named with no directory is in the working one, and so is
// what is written beside it. A rename from anywhere else could cross to
// another disk and fail.
//
//	tests: hook, replace
//	behaviour: a bare file name is signed in the directory it is in
//	added: 2026-12-26
func TestABareNameIsWrittenBesideItself(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv(claudeSession, "4b732342")
	t.Setenv("TMPDIR", "/nowhere/to/write")
	name := "MSG"
	if err := os.WriteFile(name, []byte("a subject\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := run("hook", name); code != hookSigned ||
		read(t, name) != "a subject\n\njm/4b732342\n" {
		t.Errorf("code %d, errs %q, message %q", code, errs,
			read(t, name))
	}
}
