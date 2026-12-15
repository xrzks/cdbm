# cdbm

- `just check` must pass before every commit.
- Commands live in `internal/cli`, one file per subcommand; other logic goes in
  its own package under `internal/`.
- Return errors; only `main` prints them. Usage errors point to `--help`.
- Config and state paths come from `internal/config` (XDG).
- Update the README with every flag or command change.
- `cdbm <name>` prints `cd '<path>'`, which the shell wrappers in `internal/cli`
  eval. A jump must print nothing else to stdout.
- The wrappers list every subcommand. Add a new one to both, or the shell treats
  it as a bookmark name.
- Bookmarks that resolve to a symlink are refused on purpose.
