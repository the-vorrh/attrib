// Command attrib writes the line a session signs its commits with.
//
// The line is jm/4b732342. It is the initials of git's user.name and a
// slash, then the start of the session's id. It says which session
// wrote a commit.
//
// No session keeps its id across a compaction. So attrib reads the id
// from the harness, CLAUDE_CODE_SESSION_ID for Claude Code and else
// CODEX_THREAD_ID for Codex, and the name from git, and never asks.
//
// It replaces cassowary's attrib.py and its commit-msg hook. It also
// answers whoami from the environment.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/the-vorrh/puzzlemouth/pzm"
	"github.com/the-vorrh/puzzlemouth/verb"
)

// the stamps game build writes into the binary.
var (
	build = "dev"
	built = ""
	who   = ""
	sids  = ""
)

const signPage = `# sign

attrib sign [DIR]

the line this session signs with in DIR, the working directory if none
is given. it is the initials of git's user.name there and a slash, then
the first field of the session's id: CLAUDE_CODE_SESSION_ID, or
CODEX_THREAD_ID when that is not set.

with no session id, or no user.name, it says so and exits 1. a line the
signature's grammar would not read is refused, never printed: five given
names, a given name that starts outside a to z, or an id that is not hex.

attrib.py exited 2 for these. pzm gives a verb's own refusal 1.`

const verifyPage = `# verify

attrib verify FILE [DIR]

whether the commit message in FILE ends in this session's line, its
whitespace off. FILE is read as a stored message: every line in it is
the message, a line starting with # too, since a stored commit has no
comments.

when it does not end in the line, it says why and exits 1. it signs as
another session, or it has a line meant as a signature that is not one
(decorated, or not the last line), or it has none.`

const hookPage = `# hook

attrib hook FILE

the commit-msg hook. git hands it the message's file. install the
hooks/commit-msg in attrib's repository as .git/hooks/commit-msg. it
leaves a person's commit alone before it looks for attrib. it uses the
attrib the repository names, then the first on the PATH:

    git config attrib.bin /full/path/to/attrib

with neither CLAUDE_CODE_SESSION_ID nor CODEX_THREAD_ID it does
nothing, so a person's commits stay theirs.

the message is read as git will clean it, as far as a hook can see.
after an editor, git drops lines starting with #. with -m or -F it
keeps them. commit.cleanup in git's config overrides both. --cleanup
on the command line never reaches a hook, so it is not seen.

git sets GIT_EDITOR to ":" for -m and -F. a caller sets it so to skip
the editor of an --amend, which git still cleans as edited. so with
":", each check holds either way: a message ends in the line with its
comment lines or without them; it is empty when nothing but comments
is left and git's own comment block follows a blank first line.

git cuts at its own scissors line, the one -v writes with its comment
under it. under commit.cleanup scissors, after an editor, it cuts at
any. a message saved from -v and given back with -F still holds that
line, which git then keeps whole and the hook cuts at.

with ":" one shape is taken as signed when git will not keep it so: a
message that ends in this session's line, typed by hand, with a # line
after it.

the line is written last, above any cut, with a blank line before it,
so it ends the commit. a message already ending in this session's line
is left as it is. one with any line that is a signature is refused: the
id is wrong, or another commit's line was pasted. one with nothing git
keeps is refused too, since there is nothing to sign.

a session that cannot sign does not commit. --no-verify is the
deliberate way past, and keeps the message as it is.`

const whoamiPage = `# whoami

attrib whoami [DIR]

which session this is, as json, from the environment: its id, the pid
and socket the harness gave it, the working directory (DIR, or the one
it runs in), the harness, and whether a person is attending.

whoami.py read the session's name from its transcript. transcripts are
vulture's to read, so nothing is read from one here. the keys whoami.py
filled from it are null, and not_read names them.`

// reads are the facts of a verb that only looks.
func reads() verb.Facts {
	return verb.NewFacts(verb.WritesNothing, verb.LeavesAlone,
		verb.ThisMachine, verb.NoOne, verb.Light)
}

// writes are the facts of the verb that changes the message.
func writes() verb.Facts {
	message := verb.WritesTo("the commit message it is given")
	return verb.NewFacts(message, verb.Changes, verb.ThisMachine,
		verb.NoOne, verb.Light)
}

// tool is attrib and its verbs.
func tool() *pzm.Tool {
	made := pzm.New("attrib", "the line a session signs its commits "+
		"with, read from state", pzm.Build(build), pzm.Built(built),
		pzm.Who(who), pzm.Sessions(sids))
	made.Verb("sign", 's', "the line this session signs with",
		signPage, "Example_sign", reads(), sign)
	made.Verb("verify", 'v', "whether a commit message ends in it",
		verifyPage, "Example_verify", reads(), verify)
	made.Verb("hook", 0, "the commit-msg hook: sign, or refuse",
		hookPage, "Example_hook", writes(), hook)
	made.Verb("whoami", 0, "which session this is, from the "+
		"environment", whoamiPage, "Example_whoami", reads(), whoami)
	return made
}

// main runs the verb asked for, and exits as pzm says.
func main() {
	os.Exit(tool().Run(os.Args[1:], os.Stdout, os.Stderr))
}

// The variables a harness names its session in, each defined by the
// harness that sets it.
const (
	claudeSession = "CLAUDE_CODE_SESSION_ID" // defined by Claude Code
	codexThread   = "CODEX_THREAD_ID"        // defined by Codex
)

// session is this session's id, as the harness set it: Claude Code's,
// or else Codex's, the order keel reads them in. A process with both is
// Claude Code's; with neither it is a person's.
func session() string {
	if id := os.Getenv(claudeSession); id != "" {
		return id
	}
	return os.Getenv(codexThread)
}

// dirFrom is the directory a verb's words name at, or the working one.
func dirFrom(args []string, at int) string {
	if len(args) > at {
		return args[at]
	}
	return "."
}

// sign is the sign verb: this session's line, printed.
func sign(call pzm.Call) error {
	if len(call.Args()) > 1 {
		return errors.New("sign takes a directory at most: attrib " +
			"sign [DIR]")
	}
	dir := dirFrom(call.Args(), 0)
	made, err := lineFor(session(), dir)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(call.Out(), made)
	return err
}

// verify is the verify verb: nothing when the message ends in this
// session's line, and why not when it does not.
func verify(call pzm.Call) error {
	args := call.Args()
	if len(args) < 1 || len(args) > 2 {
		return errors.New("verify takes a message file: attrib " +
			"verify FILE [DIR]")
	}
	made, err := lineFor(session(), dirFrom(args, 1))
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	if endsIn(string(raw), made) {
		return nil
	}
	return whyNot(string(raw), made)
}

// hook is the hook verb: git's commit-msg hook. git runs a hook at the
// top of the working tree (githooks(5)), so the repository it asks about
// is the one it is in. A dry run reads all it would and refuses all it
// would, and says the line it would write.
func hook(call pzm.Call) error {
	args := call.Args()
	if len(args) != 1 {
		return errors.New("hook takes the message file git hands it: " +
			"attrib hook FILE")
	}
	id := session()
	if id == "" {
		return nil
	}
	made, err := lineFor(id, ".")
	if err != nil {
		return fmt.Errorf("cannot sign, so this commit is refused: %w",
			err)
	}
	raw, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	read := cleanupIn(".").read(string(raw))
	if read.empty() {
		return errors.New("refused: this message has only " +
			"comment lines or nothing, so there is nothing to " +
			"sign. git aborts an empty message anyway; a message " +
			"meant as it is wants --no-verify")
	}
	if read.signedBy(made) {
		return nil
	}
	if err := read.pasted(made); err != nil {
		return err
	}
	if call.DryRun() {
		_, err = fmt.Fprintf(call.Out(), "would sign it %s\n", made)
		return err
	}
	return replace(args[0], read.signedWith(made))
}

// replace puts text in place of the file at path, whole. The text is
// written beside it first and then renamed over it. So a write that
// fails leaves the message as it was. The file must be one this
// process may write, and it keeps its mode.
func replace(path, text string) error {
	held, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	info, err := held.Stat()
	if err = errors.Join(err, held.Close()); err != nil {
		return err
	}
	mode := info.Mode().Perm()
	dir, name := filepath.Dir(path), filepath.Base(path)
	beside, err := os.CreateTemp(dir, "."+name+".")
	if err != nil {
		return err
	}
	_, err = beside.WriteString(text)
	err = errors.Join(err, beside.Chmod(mode), beside.Close())
	if err == nil {
		err = os.Rename(beside.Name(), path)
	}
	if err != nil {
		os.Remove(beside.Name())
	}
	return err
}

// notRead are the keys whoami.py filled from the session's transcript,
// which is not read here.
var notRead = []string{"name", "ref", "seen", "transcript", "was_called"}

// whoami is the whoami verb. It says which session this is, as json
// read from the environment. The keys are whoami.py's. Those it read
// from a transcript are null here, and not_read names them.
func whoami(call pzm.Call) error {
	args := call.Args()
	if len(args) > 1 {
		return errors.New("whoami takes a directory at most: attrib " +
			"whoami [DIR]")
	}
	cwd := dirFrom(args, 0)
	if cwd == "." {
		here, err := os.Getwd()
		if err != nil {
			return err
		}
		cwd = here
	}
	socket := os.Getenv("CLAUDE_CODE_MESSAGING_SOCKET")
	facts := map[string]any{
		"id":        orNull(session()),
		"id_from":   nil,
		"pid":       pidOf(socket),
		"socket":    orNull(socket),
		"cwd":       cwd,
		"harness":   orNull(os.Getenv("AI_AGENT")),
		"attended":  os.Getenv("CLAUDE_CODE_SESSION_ATTENDED") == "1",
		"name_from": "not read: transcripts are vulture's to read",
		"not_read":  notRead,
	}
	for _, key := range notRead {
		facts[key] = nil
	}
	if session() != "" {
		facts["id_from"] = "environment"
	}
	said, err := json.MarshalIndent(facts, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(call.Out(), "%s\n", said)
	return err
}

// orNull is text, or json's null when there is none.
func orNull(text string) any {
	if text == "" {
		return nil
	}
	return text
}

// pidOf is the pid a messaging socket is named for: 8032 for 8032.sock.
// As in whoami.py, the name's start must be digits alone; otherwise it
// is null.
func pidOf(socket string) any {
	first, _, _ := strings.Cut(filepath.Base(socket), ".")
	if strings.Trim(first, "0123456789") != "" {
		return nil
	}
	pid, err := strconv.Atoi(first)
	if err != nil {
		return nil
	}
	return pid
}
