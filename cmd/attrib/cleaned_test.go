package main

import (
	"os/exec"
	"strings"
	"testing"
)

// set gives a key a value in the config of the repository at dir.
func set(t *testing.T, dir, key, value string) {
	t.Helper()
	out, err := exec.Command("git", "-C", dir, "config", key,
		value).CombinedOutput()
	if err != nil {
		t.Fatalf("git config %s: %v %s", key, err, out)
	}
}

// When git keeps comment lines, one under the signature is the message's
// last line. So the message isn't signed, and its signature is in the wrong
// place.
//
//	tests: hook, cleanupIn, gitMessage.signedBy
//	behaviour: where git keeps comments, a signature above one does not sign
//	added: 2026-12-26
func TestACommentGitKeepsComesAfterTheLine(t *testing.T) {
	dir := repo(t, "jean-marie okafor")
	t.Setenv(claudeSession, "4b732342")
	body := "a subject\n\njm/4b732342\n# a note\n"
	for _, editor := range []string{":", "vi"} {
		t.Setenv("GIT_EDITOR", editor)
		for _, cleanup := range []string{"whitespace", "verbatim"} {
			set(t, dir, "commit.cleanup", cleanup)
			path := message(t, body)
			code, _, errs := run("hook", path)
			if code != 1 || !strings.Contains(errs, "not the last line") ||
				read(t, path) != body {
				t.Errorf("%s, editor %s: code %d, errs %q, message %q",
					cleanup, editor, code, errs, read(t, path))
			}
		}
	}
}

// When git keeps comment lines, a message is empty only when every line is
// blank, whatever its first line is.
//
//	tests: hook, gitMessage.empty
//	behaviour: where git keeps comments, comments are a message and blank lines are not
//	added: 2026-12-26
func TestWhatIsEmptyWhereGitKeepsComments(t *testing.T) {
	dir := repo(t, "jean-marie okafor")
	t.Setenv(claudeSession, "4b732342")
	set(t, dir, "commit.cleanup", "whitespace")
	path := message(t, "\n# all there is\n")
	want := "\n# all there is\n\njm/4b732342\n"
	if code, _, errs := run("hook", path); code != 0 ||
		read(t, path) != want {
		t.Errorf("code %d, errs %q, message %q", code, errs,
			read(t, path))
	}
	code, _, errs := run("hook", message(t, "\n \n"))
	if code != 1 || !strings.Contains(errs, "nothing to sign") {
		t.Errorf("blank lines: code %d, errs %q", code, errs)
	}
}

// A message with words in it is not empty for starting with a blank line,
// when no hook can tell what git will keep.
//
//	tests: hook, gitMessage.empty
//	behaviour: a blank first line alone does not make a message empty
//	added: 2026-12-26
func TestAMessageMayStartWithABlankLine(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv(claudeSession, "4b732342")
	t.Setenv("GIT_EDITOR", ":")
	path := message(t, "\na subject\n")
	if code, _, errs := run("hook", path); code != 0 ||
		read(t, path) != "\na subject\n\njm/4b732342\n" {
		t.Errorf("code %d, errs %q, message %q", code, errs,
			read(t, path))
	}
}

// Under commit.cleanup scissors git cuts at any scissors line after an
// editor. With no editor it cuts only at its own, so one typed by hand is
// in the message and the signature goes below it.
//
//	tests: hook, cleanup.read
//	behaviour: with no editor, a scissors line typed by hand is not a cut
//	added: 2026-12-26
func TestCleanupScissorsWithNoEditor(t *testing.T) {
	dir := repo(t, "jean-marie okafor")
	t.Setenv(claudeSession, "4b732342")
	set(t, dir, "commit.cleanup", "scissors")
	t.Setenv("GIT_EDITOR", ":")
	body := "a subject\n#" + scissors + "\nbelow it\n"
	path := message(t, body)
	if code, _, errs := run("hook", path); code != 0 ||
		read(t, path) != body+"\njm/4b732342\n" {
		t.Errorf("code %d, errs %q, message %q", code, errs,
			read(t, path))
	}
}

// Whitespace before the last line is off when it is judged, as it is after.
//
//	tests: verify, lines, endsIn
//	behaviour: a signature with spaces before it is the signature
//	added: 2026-12-26
func TestASignatureMayBeIndented(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv(claudeSession, "4b732342")
	path := message(t, "a subject\n\n  jm/4b732342\n")
	if code, _, errs := run("verify", path); code != 0 {
		t.Errorf("code %d, errs %q", code, errs)
	}
}
