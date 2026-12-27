package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The tool is declared right, and every verb's example is here and holds
// its output.
//
//	tests: tool, reads, writes
//	behaviour: every verb is declared whole and has a working example
//	added: 2026-10-18
func TestTheToolIsDeclaredRight(t *testing.T) {
	if err := tool().Examples(os.DirFS(".")); err != nil {
		t.Error(err)
	}
}

// gitAt makes a repository at dir with name as its user.name, with no
// hooks from any template.
func gitAt(dir, name string) {
	exec.Command("git", "init", "-q", "--template=", dir).Run()
	exec.Command("git", "-C", dir, "config", "user.name", name).Run()
}

// environment is variables and what each was.
type environment map[string]string

// setFor sets variables for an example. What it gives puts them back.
func setFor(vars map[string]string) environment {
	was := environment{}
	for name, value := range vars {
		was[name] = os.Getenv(name)
		os.Setenv(name, value)
	}
	return was
}

// restore puts each variable back as it was.
func (was environment) restore() {
	for name, value := range was {
		os.Setenv(name, value)
	}
}

// A session signs with its initials and its id's first field.
func Example_sign() {
	dir, _ := os.MkdirTemp("", "attrib")
	defer os.RemoveAll(dir)
	gitAt(dir, "jean-marie okafor")
	defer setFor(map[string]string{
		"CLAUDE_CODE_SESSION_ID": "4b732342-5e1f-4c2a",
	}).restore()
	tool().Run([]string{"sign", dir}, os.Stdout, os.Stdout)
	// Output:
	// jm/4b732342
}

// verify takes a stored message ending in the line, and says why not
// of one that signs as another session.
func Example_verify() {
	dir, _ := os.MkdirTemp("", "attrib")
	defer os.RemoveAll(dir)
	gitAt(dir, "jean-marie okafor")
	defer setFor(map[string]string{
		"CLAUDE_CODE_SESSION_ID": "4b732342-5e1f-4c2a",
	}).restore()
	good := filepath.Join(dir, "good")
	os.WriteFile(good, []byte("a subject\n\njm/4b732342\n"), 0o644)
	fmt.Println(tool().Run([]string{"verify", good, dir}, os.Stdout,
		os.Stdout))
	other := filepath.Join(dir, "other")
	os.WriteFile(other, []byte("a subject\n\np/9a248f2b\n"), 0o644)
	var refused strings.Builder
	code := tool().Run([]string{"verify", other, dir}, os.Stdout,
		&refused)
	// the refusal, broken after the verb's name to fit the page
	said := refused.String()
	fmt.Print(strings.Replace(said, ": ", ":\n", 1))
	fmt.Println(code)
	// Output:
	// 0
	// attrib verify:
	// this message signs p/9a248f2b and this session is jm/4b732342
	// 1
}

// The hook leaves a person's message alone. It signs an agent's that has
// no line, and with --dry-run only says the line it would write.
func Example_hook() {
	dir, _ := os.MkdirTemp("", "attrib")
	defer os.RemoveAll(dir)
	gitAt(dir, "jean-marie okafor")
	was, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(was)
	path := filepath.Join(dir, "COMMIT_EDITMSG")
	person := setFor(map[string]string{"CLAUDE_CODE_SESSION_ID": "",
		"CODEX_THREAD_ID": ""})
	os.WriteFile(path, []byte("a person's commit\n"), 0o644)
	tool().Run([]string{"hook", path}, os.Stdout, os.Stdout)
	body, _ := os.ReadFile(path)
	fmt.Printf("%q\n", body)
	person.restore()
	agent := setFor(map[string]string{"CLAUDE_CODE_SESSION_ID": "4b732342"})
	defer agent.restore()
	os.WriteFile(path, []byte("an agent's commit\n"), 0o644)
	tool().Run([]string{"hook", "--dry-run", path}, os.Stdout, os.Stdout)
	tool().Run([]string{"hook", path}, os.Stdout, os.Stdout)
	body, _ = os.ReadFile(path)
	fmt.Printf("%q\n", body)
	// Output:
	// "a person's commit\n"
	// would sign it jm/4b732342
	// "an agent's commit\n\njm/4b732342\n"
}

// whoami says which session this is from the environment, with the keys
// whoami.py gave, and says why it has no name.
func Example_whoami() {
	defer setFor(map[string]string{
		"CLAUDE_CODE_SESSION_ID":       "4b732342-5e1f",
		"CLAUDE_CODE_MESSAGING_SOCKET": "/tmp/cc-socks/8032.sock",
		"AI_AGENT":                     "claude-code",
		"CLAUDE_CODE_SESSION_ATTENDED": "1",
	}).restore()
	tool().Run([]string{"whoami", "/srv/a-project"}, os.Stdout, os.Stdout)
	// Output:
	// {
	//   "attended": true,
	//   "cwd": "/srv/a-project",
	//   "harness": "claude-code",
	//   "id": "4b732342-5e1f",
	//   "id_from": "environment",
	//   "name": null,
	//   "name_from": "not read: transcripts are vulture's to read",
	//   "not_read": [
	//     "name",
	//     "ref",
	//     "seen",
	//     "transcript",
	//     "was_called"
	//   ],
	//   "pid": 8032,
	//   "ref": null,
	//   "seen": null,
	//   "socket": "/tmp/cc-socks/8032.sock",
	//   "transcript": null,
	//   "was_called": null
	// }
}

// With nothing in the environment, whoami says nothing it does not know:
// null for each, not a guess, and the working directory it runs in.
//
//	tests: whoami, orNull
//	behaviour: what the environment does not say is null, not a guess
//	added: 2026-10-18
func TestWhoamiWithNothingSet(t *testing.T) {
	for _, name := range []string{"CLAUDE_CODE_SESSION_ID",
		"CODEX_THREAD_ID", "CLAUDE_CODE_MESSAGING_SOCKET", "AI_AGENT",
		"CLAUDE_CODE_SESSION_ATTENDED"} {
		t.Setenv(name, "")
	}
	dir := t.TempDir()
	t.Chdir(dir)
	code, out, errs := run("whoami")
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); code != 0 || err != nil {
		t.Fatalf("code %d, errs %q, %v", code, errs, err)
	}
	here, _ := os.Getwd()
	for key, want := range map[string]any{"id": nil, "id_from": nil,
		"pid": nil, "socket": nil, "harness": nil, "attended": false,
		"cwd": here} {
		if got[key] != want {
			t.Errorf("%s: %v, want %v", key, got[key], want)
		}
	}
}

// A socket's pid is its name's start when that is digits alone, as
// whoami.py's isdigit has it: 0 for 0.sock, and null for -3 or 8a.
//
//	tests: pidOf
//	behaviour: a socket not named for digits alone gives no pid
//	added: 2026-10-18
func TestASocketWithNoPid(t *testing.T) {
	//game:allow number-table two pids, beside the names they are read from
	for socket, want := range map[string]any{
		"/tmp/cc-socks/8032.sock": 8032, "/tmp/x.sock": nil, "": nil,
		"/tmp/0.sock": 0, "/tmp/-3.sock": nil, "/tmp/8a.sock": nil,
	} {
		if got := pidOf(socket); got != want {
			t.Errorf("%q: %v, want %v", socket, got, want)
		}
	}
}
