# changelog

## v0.1.0

the first public release. we have signed our own commits with it since
october.

- `attrib sign` prints the line a session signs with, `attrib verify` says
  whether a message ends in it, and `attrib whoami` says which session this is
- `attrib hook` is git's commit-msg hook. it signs an agent's commit, leaves a
  person's alone, and refuses one with another session's line pasted in
- it reads the session from claude code or codex, and the name from git
- `git config attrib.bin` says which attrib a repository uses, whatever is
  first on the path
