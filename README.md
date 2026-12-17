# umpire

Umpire is a local code review UI that aggregates your feedback to give back to your AI coding agent. It also tracks your feedback across sessions so you can teach your agent to align with your preferences over time.

## Install

```
brew install z-morgan/tap/umpire
```

## Usage

Run from any git repository:

```
umpire
```

This diffs the current branch against `main`, opens a browser with the review UI, and waits for you to submit your review. Reviews are saved as JSON files in `.umpire/reviews/`.

### Flags

```
--base string             base branch to diff against (default "main")
--head string             head ref to review (default: current branch)
--port int                port to serve on (default: auto)
-w, --ignore-whitespace   open the review with whitespace-only changes hidden
```

### Examples

Review the current branch against main:

```
umpire
```

Review against a different base branch:

```
umpire --base develop
```

Review a specific branch:

```
umpire --base main --head feature/auth
```

## Reviewing from a Claude Code session

Umpire ships a Claude Code skill that closes the loop, so you don't have to
leave your session to run a review and then come back and explain the result.
Install it once:

```
umpire install-skill
```

That writes `~/.claude/skills/umpire/SKILL.md`, which covers every repository on
the machine. Use `--project` to scope it to the current repo instead, and
`--force` to overwrite an existing file. The skill is embedded in the binary, so
`brew upgrade umpire` plus a re-run picks up any changes to it.

Then, in a session:

```
/umpire
```

Claude starts umpire in the background and ends its turn while you review. When
you submit and dismiss the UI, the process exits, and Claude picks the review up
and works it: answering any questions you asked first, and otherwise amending
the commits your comments landed on rather than piling fixups at the tip.

Arguments pass straight through, so `/umpire --base develop` works the way the
CLI flag does.

### Under a Bash sandbox

Umpire binds a localhost port and opens a browser window, and a sandboxed Bash
tool blocks both. **Run umpire outside the sandbox.** That's the short version,
and it's the only thing that gets you the browser: auto-open is refused at the
Mach layer, so your browser is activated without receiving the URL and comes to
the front with no new tab. Launching the browser binary directly fails the same
way, and there's no allowlist entry for it.

If you'd rather keep umpire sandboxed and open the URL yourself, these two keys
get it far enough to serve the review, in `.claude/settings.json` or
`.claude/settings.local.json`:

```json
{
  "sandbox": {
    "network": { "allowLocalBinding": true },
    "filesystem": { "write": { "allow": ["~/.umpire"] } }
  }
}
```

Settings changes take effect at session start, so a session that's already
running won't pick them up.

## Features

- Commit-by-commit or full-diff view with syntax-highlighted diffs
- Expand additional context lines around any hunk
- Ignore-whitespace toggle (or `?w=1`) to hide reformatting noise
- Inline commenting on any diff line
- Propose commit message rewrites (subject and body) alongside your review
- Resizable sidebar and commit-message panes
- Review summary with submit, saved as JSON for scripting and CI integration
- Optional feedback capture after submitting: record your reviews and generate a prompt for Claude to propose config improvements
- Keyboard shortcuts: `j`/`k` to navigate files, `←`/`→` to move between commits
- A `/umpire` skill for Claude Code, so a review round-trips without leaving the session
