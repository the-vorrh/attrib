package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// shut is a file that is closed already, so every write to it fails.
func shut(t *testing.T) *os.File {
	t.Helper()
	dir := t.TempDir()
	file, err := os.Create(filepath.Join(dir, "shut"))
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	return file
}

// A verb whose answer can't be written fails, so nobody takes an answer that
// was lost for one that was empty.
//
//	tests: sign, hook, whoami
//	behaviour: an answer that cannot be written exits 1 and says why
//	added: 2026-12-26
func TestAnAnswerThatIsLostIsAFailure(t *testing.T) {
	repo(t, "jean-marie okafor")
	t.Setenv(claudeSession, "4b732342")
	for _, words := range [][]string{
		{"sign"},
		{"whoami"},
		{"hook", "--dry-run", message(t, "a subject\n")},
	} {
		var errs strings.Builder
		code := tool().Run(words, shut(t), &errs)
		if code != 1 || !strings.Contains(errs.String(), "already closed") {
			t.Errorf("%s: code %d, errs %q", words[0], code, errs.String())
		}
	}
}

// chmod changes who may do what to a file, in the words of macOS's own.
func chmod(t *testing.T, path string, words ...string) {
	t.Helper()
	out, err := exec.Command("/bin/chmod",
		append(words, path)...).CombinedOutput()
	if err != nil {
		t.Fatalf("chmod %v: %v %s", words, err, out)
	}
}

// A message that can be written but not replaced is refused, and what was
// written beside it is taken away.
//
//	tests: hook, replace
//	behaviour: a rename that is refused is said, and leaves the message and nothing beside it
//	added: 2026-12-26
func TestAMessageThatCannotBeReplaced(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("only macOS can keep a file from being replaced and let " +
			"it be written")
	}
	repo(t, "jean-marie okafor")
	t.Setenv(claudeSession, "4b732342")
	path := message(t, "a subject\n")
	chmod(t, path, "+a", "everyone deny delete")
	code, _, errs := run("hook", path)
	chmod(t, path, "-N")
	if code != 1 || !strings.Contains(errs, "rename") ||
		read(t, path) != "a subject\n" {
		t.Errorf("code %d, errs %q, message %q", code, errs,
			read(t, path))
	}
	beside, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(beside) != 1 {
		t.Errorf("beside the message: %v", beside)
	}
}
