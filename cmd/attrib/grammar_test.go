package main

import "testing"

// the verdicts a message can get from the grammar
const (
	signed  = "signed"
	nearly  = "near"
	neither = "neither"
)

// verdict is what the grammar makes of a body, as one word.
func verdict(body string) string {
	switch {
	case signatureOf(body) != "":
		return signed
	case len(nearSignatures(body)) > 0:
		return nearly
	}
	return neither
}

// judged is one case of cassowary's attrib-test.py: a body, the verdict
// that file expects of it, and the signature when it is signed.
type judged struct {
	name, body, want, sig string
}

// judge holds each case to the verdict attrib-test.py gives it.
func judge(t *testing.T, cases []judged) {
	t.Helper()
	for _, each := range cases {
		if got := verdict(each.body); got != each.want {
			t.Errorf("%s: %s, want %s (near %q)", each.name, got,
				each.want, nearSignatures(each.body))
		}
		if each.sig != "" && signatureOf(each.body) != each.sig {
			t.Errorf("%s: signs %q, want %q", each.name,
				signatureOf(each.body), each.sig)
		}
	}
}

// Ordinary prose with a hash in it is neither signed nor near. the
// negatives are the point: this runs over commits a person wrote by
// hand, and a false "near" tells her she botched a signature.
//
//	tests: signatureOf, nearSignatures
//	behaviour: prose with a hash in it is neither signed nor near
//	added: 2026-10-18
func TestProseIsNeither(t *testing.T) {
	judge(t, []judged{
		{"a commit url", "it was already fixed there\n\n" +
			"https://github.com/someone/dodo/commit/4731e30abc",
			neither, ""},
		{"a path with a hash in it",
			"the repack left junk behind\n\n" +
				"moved objects/ab/cdef0123456 out of the way",
			neither, ""},
		{"a road and a tip", "review notes\n\n" +
			"road main/0ba1fcb is what was reviewed", neither, ""},
		{"a tag and a sha", "cut at v0.3.3, tree dbadb47b came out",
			neither, ""},
		{"a go pseudo-version",
			"auklet at v0.0.0-20260916142233-9f2c1ab4de77",
			neither, ""},
		{"a short log line", "reverting 9879949, it broke the build",
			neither, ""},
		{"a branch with a slash",
			"merged feature/7cc48a0d into the dev branch",
			neither, ""},
		{"plain message", "the agents table was aligned", neither,
			""},
		{"empty", "", neither, ""},
		{"too short a field", "a message\n\njm/7cc4", neither, ""},
		{"too many initials", "a message\n\njeanm/7cc48a0d", neither,
			""},
		{"upper-case initials", "a message\n\nJM/7cc48a0d", neither,
			""},
	})
}

// The last line signs when it is a signature, whatever whitespace
// nobody can see is round it, and whatever was quoted above it.
//
//	tests: signatureOf, lines
//	behaviour: the last line signs, whatever whitespace is round it
//	added: 2026-10-18
func TestTheLastLineSigns(t *testing.T) {
	judge(t, []judged{
		{"canonical", "a message\n\njm/7cc48a0d", signed,
			"jm/7cc48a0d"},
		{"trailing space", "a message\n\njm/7cc48a0d   ", signed,
			"jm/7cc48a0d"},
		{"crlf endings", "a message\r\n\r\njm/7cc48a0d\r", signed,
			"jm/7cc48a0d"},
		{"blank lines after", "a message\n\njm/7cc48a0d\n\n\n",
			signed, "jm/7cc48a0d"},
		{"a long session field", "a message\n\njm/7cc48a0de69a",
			signed, "jm/7cc48a0de69a"},
		{"signed after a quoted one",
			"someone said:\n  jm/47b52e80\n\njm/7cc48a0d", signed,
			"jm/7cc48a0d"},
	})
}

// A signature dressed up, or not on the last line, is near: reported,
// never accepted, because two forms is the same as none.
//
//	tests: nearSignatures, signatureOf
//	behaviour: a decorated or misplaced line is near, and never signs
//	added: 2026-10-18
func TestDecorationAndPositionAreNear(t *testing.T) {
	judge(t, []judged{
		{"em-dashed", "a message\n\n-- jm/47b52e80", nearly, ""},
		{"full stop", "a message\n\njm/7cc48a0d.", nearly, ""},
		{"in brackets", "a message\n\n(jm/7cc48a0d)", nearly, ""},
		{"bulleted", "a message\n\n* jm/7cc48a0d", nearly, ""},
		{"quoted", "a message\n\n\"jm/7cc48a0d\"", nearly, ""},
		{"signature then prose",
			"a message\n\njm/7cc48a0d\nand a note underneath",
			nearly, ""},
		{"a list of other sessions", "who wrote what:\n" +
			"jm/7cc48a0d\njm/47b52e80\nnone of them wrote this",
			nearly, ""},
	})
}

// A near line says why it is near: decorated when it is last, not the
// last line when it is not.
//
//	tests: nearSignatures
//	behaviour: a near line says if it is decorated or not the last
//	added: 2026-10-18
func TestANearLineSaysWhy(t *testing.T) {
	got := nearSignatures("a\n\n-- jm/47b52e80")
	if len(got) != 1 || got[0].why != "decorated" ||
		got[0].line != "-- jm/47b52e80" {
		t.Errorf("decorated: %+v", got)
	}
	got = nearSignatures("a\njm/47b52e80\nb")
	if len(got) != 1 || got[0].why != "not the last line" {
		t.Errorf("not last: %+v", got)
	}
}

// Initials are a letter for each part of the given names, never the
// family name, as attrib.py's initials makes them.
//
//	tests: initials, splitsAName
//	behaviour: initials are the given names' and never the family name's
//	added: 2026-10-18
func TestInitialsAreTheGivenNames(t *testing.T) {
	for full, want := range map[string]string{
		"jean-marie okafor": "jm",
		"Ada Mae King":      "am",
		"o'brien smith":     "ob",
		"beatrice":          "b",
		"  stack  ":         "s",
		"":                  "",
		"Émile zola":        "é",
		"a--b c":            "ab",
	} {
		if got := initials(full); got != want {
			t.Errorf("%q: %q, want %q", full, got, want)
		}
	}
}
