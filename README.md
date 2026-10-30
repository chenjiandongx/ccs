# ccs

Launch [Claude Code](https://claude.com/claude-code) with the providers you
manage in [CC-Switch](https://github.com/farion1231/cc-switch).

ccs reads `~/.cc-switch/cc-switch.db` in read-only mode and passes the selected
provider's settings to `claude` at launch. It never modifies
`~/.claude/settings.json`.

## Usage

```bash
ccs                # pick a provider from a menu
ccs -p <name>      # launch with a provider (case-insensitive name match)
ccs -s             # pick a session in this directory to resume
ccs -s <id>        # resume that session directly, skipping the picker
ccs -s -p <name>   # resume with that provider
ccs -l             # list providers
```

When [fzf](https://github.com/junegunn/fzf) is installed, the session picker
uses it: type to fuzzy-filter, `↑`/`↓` to move, Enter to resume, Esc to cancel.
Without fzf, and in the provider menu, a numbered menu accepts a number to
select, free text to filter, and `q` to cancel. Session rows lead with their
relative age and are listed newest first.

## How it works

- The provider's settings are deep-merged with the CC-Switch common config when
  the provider enables it, then passed to `claude` via `--settings`.
- `ANTHROPIC_MODEL` (falling back through the default sonnet/opus/haiku
  mappings) is pinned via `claude --model`, so sessions start on the right model
  without running `/model`.
- Resuming a session reopens it in its original project directory.

## Requirements

- The [Claude Code](https://claude.com/claude-code) CLI (`claude`) on `PATH`.
- At least one provider configured in CC-Switch.
- [fzf](https://github.com/junegunn/fzf) is optional; only the session picker
  uses it.

## Install

```bash
go install github.com/chenjiandongx/ccs@latest
```

## License

[MIT](./LICENSE)
