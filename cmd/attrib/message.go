package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"
)

// scissors is what follows the comment mark on the line where git cuts
// a message. git commit -v puts the diff below it.
const scissors = " ------------------------ >8 ------------------------"

// mode is whether git will drop comment lines from the message.
type mode int

const (
	// unknown is when no hook can tell. git sets GIT_EDITOR to ":" for
	// -m and -F. Callers set it so to skip the editor of an --amend.
	// git still cleans that as edited.
	unknown mode = iota
	// stripping is when git drops comment lines, as after an editor.
	stripping
	// keeping is when git keeps them, as commit.cleanup whitespace says.
	keeping
)

// cleanup is how git will clean a commit's message once the hook is
// done. It is only as much as a hook can see. git-commit(1) says the
// rest under --cleanup.
type cleanup struct {
	// comment is the mark a comment line starts with.
	comment string
	// mode is whether comment lines go.
	mode mode
	// editing is whether a real editor ran. GIT_EDITOR is ":" when none
	// did. Outside git it is taken as yes.
	editing bool
	// scissors is whether commit.cleanup is scissors.
	scissors bool
}

// cleanupIn is the cleanup git will do in dir. --cleanup given on git's
// command line never reaches a hook, so only commit.cleanup is read.
func cleanupIn(dir string) cleanup {
	how := cleanup{comment: commentMark(dir), mode: unknown,
		editing: os.Getenv("GIT_EDITOR") != ":"}
	switch gitConfig(dir, "commit.cleanup") {
	case "strip":
		how.mode = stripping
	case "whitespace", "verbatim":
		how.mode = keeping
	case "scissors":
		how.mode, how.scissors = keeping, true
	case "", "default":
		if how.editing {
			how.mode = stripping
		}
	}
	return how
}

// gitMessage is a commit message file read as git will keep it. The
// hook runs before git cleans the message up.
type gitMessage struct {
	// pieces are the lines above the cut, each with its newline when it
	// has one.
	pieces []string
	// tail is the cut line and all below it, or nothing.
	tail string
	// how is the cleanup it was read for.
	how cleanup
}

// read is raw cut where git will cut it. git's own cut line is the one
// -v writes. git's comment follows it. Under commit.cleanup scissors
// after an editor, any cut line is cut at.
func (how cleanup) read(raw string) gitMessage {
	pieces := strings.SplitAfter(raw, "\n")
	for at, piece := range pieces {
		if strings.TrimSuffix(piece, "\n") != how.comment+scissors {
			continue
		}
		gits := at+1 < len(pieces) &&
			strings.HasPrefix(pieces[at+1], how.comment)
		if gits || how.scissors && how.editing {
			return gitMessage{pieces[:at],
				strings.Join(pieces[at:], ""), how}
		}
	}
	return gitMessage{pieces, "", how}
}

// lines are the message's lines that are not blank, without their
// newlines. Comment lines are in them only when withComments.
func (read gitMessage) lines(withComments bool) []string {
	var out []string
	for _, piece := range read.pieces {
		comment := strings.HasPrefix(piece, read.how.comment)
		if strings.TrimSpace(piece) != "" &&
			(withComments || !comment) {
			out = append(out, strings.TrimSuffix(piece, "\n"))
		}
	}
	return out
}

// body is the message as git keeps it. When that is unknown the
// comment lines are in it, since git may keep them.
func (read gitMessage) body() string {
	return strings.Join(read.lines(read.how.mode != stripping), "\n")
}

// signedBy is whether the message already ends in line as git will keep
// it. When that is unknown, ending in it without the comments will do. One
// that ends in it with them does so without them too.
func (read gitMessage) signedBy(line string) bool {
	return read.ends(read.how.mode == keeping, line)
}

// ends is whether the message's last line is line, with its comment
// lines counted or without them.
func (read gitMessage) ends(withComments bool, line string) bool {
	kept := strings.Join(read.lines(withComments), "\n")
	return endsIn(kept, line)
}

// pasted is why a message this session has not signed is refused when
// some line of it is a signature. The id is wrong, or the line was
// pasted from another commit. It is nil when no line is one.
func (read gitMessage) pasted(line string) error {
	if !slices.ContainsFunc(read.lines(true), signature.MatchString) {
		return nil
	}
	why := whyNot(read.body(), line)
	return fmt.Errorf("refused: %w\ntake that line out, or commit with "+
		"--no-verify to keep it as it is", why)
}

// empty is whether git will keep nothing of the message. When that is
// unknown, one thing is git's own empty message. It is a file of only
// comment lines that starts with a blank line. git writes its comment
// block below the blank line where a message would go.
func (read gitMessage) empty() bool {
	without := len(read.lines(false)) == 0
	switch read.how.mode {
	case stripping:
		return without
	case keeping:
		return len(read.lines(true)) == 0
	}
	first, _, _ := strings.Cut(strings.Join(read.pieces, ""), "\n")
	return without && strings.TrimSpace(first) == ""
}

// signedWith is the file with line written last above the cut, after
// a blank line. It goes after any comment lines too. So it ends the
// commit whether git strips them or keeps them. When the file has no
// newline at its end it gets one first, as git's MERGE_MSG needs.
func (read gitMessage) signedWith(line string) string {
	before := strings.Join(read.pieces, "")
	if !strings.HasSuffix(before, "\n") {
		before += "\n"
	}
	return before + "\n" + line + "\n" + read.tail
}

// commentMark is the mark git starts a comment line with in dir. It is
// core.commentString or core.commentChar when set, and # when not.
// git's "auto" picks a mark by what the message held before git wrote
// its comments. No hook can see that, so auto is read as #.
func commentMark(dir string) string {
	for _, key := range []string{"core.commentString",
		"core.commentChar"} {
		if mark := gitConfig(dir, key); mark != "" && mark != "auto" {
			return mark
		}
	}
	return "#"
}

// gitConfig is the value of key in dir's git config, or nothing. git
// gets ten seconds, since a hook must not hang a commit.
func gitConfig(dir, key string) string {
	ctx, cancel := context.WithTimeout(context.Background(),
		10*time.Second)
	defer cancel()
	said, err := exec.CommandContext(ctx, "git", "-C", dir, "config",
		key).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(said))
}
