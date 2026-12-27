package main

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// signature is the grammar of a signature line. It is up to four
// initials and a slash, then six or more hex digits of the session's id.
// It is matched against a whole line, never searched for inside one.
var signature = regexp.MustCompile(`^[a-z]{1,4}/[0-9a-f]{6,}$`)

// decoration is what may sit round a signature that somebody meant. It
// is the marks below: dashes and bullets and quotes and brackets and
// stops.
const decoration = " \t-*#<>()[]\"'.,;:"

// lines are the lines of a message with their whitespace off. The empty
// ones are left out. Nobody sees a trailing space or a CRLF ending, so
// neither ever decides who is credited.
func lines(body string) []string {
	var out []string
	for _, line := range strings.Split(strings.TrimSpace(body), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}
	return out
}

// signatureOf is the signature a message carries. That is its last line
// when the line is one, and nothing else. Position is part of the
// grammar. So a message that lists other sessions is not signed by the
// last one it lists, unless that line ends it.
func signatureOf(body string) string {
	all := lines(body)
	if len(all) > 0 && signature.MatchString(all[len(all)-1]) {
		return all[len(all)-1]
	}
	return ""
}

// near is a line meant as a signature that is not one, and why.
type near struct {
	line, why string
}

// nearSignatures are the lines that are a signature once decoration is
// off but are decorated or not last. Only a line that is nothing but the
// token qualifies. So prose with a hash in it never does. They are
// reported but never accepted, since two forms is the same as none.
func nearSignatures(body string) []near {
	all := lines(body)
	var out []near
	for i, line := range all {
		bare := strings.Trim(line, decoration)
		if !signature.MatchString(bare) {
			continue
		}
		last := i == len(all)-1
		switch {
		case last && line == bare: // it is one
		case last:
			out = append(out, near{line, "decorated"})
		default:
			out = append(out, near{line, "not the last line"})
		}
	}
	return out
}

// initials are the letters a person signs with. Each part of the given
// names gives one, and the family name gives none. Hyphens and
// apostrophes split a given name into parts.
func initials(full string) string {
	parts := strings.Fields(full)
	if len(parts) > 1 {
		parts = parts[:len(parts)-1]
	}
	var letters strings.Builder
	for _, part := range parts {
		for _, piece := range strings.FieldsFunc(part, splitsAName) {
			first, _ := utf8.DecodeRuneInString(piece)
			lower := unicode.ToLower(first)
			letters.WriteRune(lower)
		}
	}
	return letters.String()
}

// splitsAName is whether a rune splits one given name into two.
func splitsAName(mark rune) bool { return mark == '-' || mark == '\'' }

// lineFor is the signature line a session signs with in dir. It is the
// initials of git's user.name there and a slash, then the first field of
// the session's id.
//
// When the grammar would not read the line as a signature, it is refused
// and never written. Five given names would do that. So would a given
// name that starts outside a to z, or an id that is not hex. Such a line
// would sign commits that read as unsigned.
func lineFor(sid, dir string) (string, error) {
	if sid == "" {
		return "", fmt.Errorf("no session id: neither %s nor %s is "+
			"set, and a person's commits are not signed",
			claudeSession, codexThread)
	}
	who := initials(gitConfig(dir, "user.name"))
	if who == "" {
		return "", fmt.Errorf("git has no user.name in %s, so "+
			"there are no initials to sign with: git config "+
			"user.name NAME", dir)
	}
	field, _, _ := strings.Cut(sid, "-")
	made := who + "/" + field
	if !signature.MatchString(made) {
		return "", fmt.Errorf("%q is not a signature, which is "+
			"up to four initials from a to z, a slash and six or "+
			"more hex digits", made)
	}
	return made, nil
}

// endsIn is whether a message's last line is want, whitespace off.
func endsIn(body, want string) bool {
	all := lines(body)
	return len(all) > 0 && all[len(all)-1] == want
}

// whyNot says why a message does not end in want. It signs as somebody
// else. Or it has a line meant as a signature that is not one. Or it has
// none.
func whyNot(body, want string) error {
	if found := signatureOf(body); found != "" {
		return fmt.Errorf("this message signs %s and this session "+
			"is %s", found, want)
	}
	if nearly := nearSignatures(body); len(nearly) > 0 {
		last := nearly[len(nearly)-1]
		return fmt.Errorf("this message has a line meant as a "+
			"signature that is not one (%s):\n  %s\nit wants %s "+
			"alone on its last line", last.why, last.line, want)
	}
	return fmt.Errorf("this message carries no signature; it wants "+
		"%s as its last line", want)
}
