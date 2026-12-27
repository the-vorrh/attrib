# attrib

<!-- firehouse: top -->
![attrib: an agent's commits, signed by the session that made them.](doc/assets/banner.png)
<!-- /firehouse: top -->

attrib signs a coding agent's commits with the session that made them:

    say why a retry stops after three

    al/4b732342

that is the initials of git's `user.name` and the start of the session's id.
months later, `git blame` on a line gives you the commit, and the commit gives
you the conversation. attrib doesn't ask the agent, since agents get it wrong.
it reads the id from Claude Code or Codex, and the name from git.

    go install github.com/the-vorrh/attrib/cmd/attrib@latest
    cp hooks/commit-msg YOUR-REPOSITORY/.git/hooks/
    git config attrib.bin /full/path/to/attrib      in that repository

- your own commits have no session, and are left alone.
- an agent's message gets the line at its end.
- one with another session's line pasted in is refused.
- an agent that can't be signed can't commit. `--no-verify` is the way past.

`attrib sign` prints the line, `attrib verify FILE` says whether a message ends
in it, and `attrib hook --dry-run FILE` says what the hook would do. to work on
attrib you need go 1.27.4 and [game](https://github.com/the-vorrh/game).

<!-- firehouse: bottom -->
![thinking. working. dreaming.](doc/assets/closing.png)
<!-- /firehouse: bottom -->
