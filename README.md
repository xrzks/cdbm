# cdbm

`cdbm` manages directory bookmarks. Save a directory under a name, then jump to
it from anywhere using your shell (Bash, Zsh or Fish).

## Install

```sh
go install github.com/xrzks/cdbm@latest
```

Requires Go 1.27 or newer. Then add the line for your shell to its startup file
(`~/.bashrc`, `~/.zshrc`, or `~/.config/fish/config.fish`):

```sh
eval "$(cdbm init bash)"    # bash
eval "$(cdbm init zsh)"     # zsh
cdbm init fish | source     # fish
```

For tab completion of subcommands, flags and bookmark names, install the
completion script:

```sh
cdbm completion fish > ~/.config/fish/completions/cdbm.fish   # fish
source <(cdbm completion bash)                                # bash, in ~/.bashrc
source <(cdbm completion zsh)                                 # zsh, in ~/.zshrc, after compinit
```

## Usage

```text
cdbm [global options] <name>
cdbm [global options] <command> [command options]
```

`cdbm <name>` jumps to a bookmark; anything else is a subcommand.

## Options

| Flag        | Alias | Description                                           |
| ----------- | ----- | ----------------------------------------------------- |
| `--debug`   | `-D`  | append debug logs to `~/.local/state/cdbm/logs.jsonl` |
| `--help`    | `-h`  | show help                                             |
| `--version` | `-v`  | print the version                                     |

## Examples

```sh
# bookmark the current directory by its name, or under a custom one
cdbm add
cdbm add --name docs --directory ~/Documents/docs

# jump to a bookmark
cdbm docs

# list, rename and remove bookmarks
cdbm list
cdbm edit docs --name my-docs
cdbm rm my-docs
```

## Commands

### `add`

Bookmarks a directory.

| Flag                | Alias | Description                                           |
| ------------------- | ----- | ----------------------------------------------------- |
| `--name <name>`     |       | bookmark name (default: sanitized directory basename) |
| `--directory <dir>` | `-d`  | directory to bookmark (default: current directory)    |

### `list`

Lists bookmarks, sorted by name.

### `edit`

Renames or moves a bookmark; needs at least one flag.

| Flag                | Alias | Description       |
| ------------------- | ----- | ----------------- |
| `--name <name>`     |       | new bookmark name |
| `--directory <dir>` | `-d`  | new directory     |

### `remove` (`rm`)

Removes a bookmark.

### `clean`

Removes bookmarks with missing directories or invalid names.

| Flag              | Alias | Description                                             |
| ----------------- | ----- | ------------------------------------------------------- |
| `--dry-run`       | `-n`  | show what would happen without making changes           |
| `--invalid-names` |       | only remove bookmarks with invalid names                |
| `--missing-dirs`  |       | only remove bookmarks whose directories no longer exist |

### `init`

Prints the shell integration for `bash`, `zsh` or `fish`.

### `completion`

Prints the completion script for `bash`, `zsh` or `fish` (see Install).

## Configuration

| File       | Path                             |
| ---------- | -------------------------------- |
| Store      | `~/.config/cdbm/store.json`      |
| Config     | `~/.config/cdbm/config.json`     |
| Debug logs | `~/.local/state/cdbm/logs.jsonl` |

`XDG_CONFIG_HOME` and `XDG_STATE_HOME` override the directories. The optional
config file has one key, `store_path` (`~` and `$ENV` are expanded):

```json
{
  "store_path": "/custom/path/to/store.json"
}
```

## Development

```sh
just check    # golangci-lint (with gofmt and go vet), go test -race
just build    # bin/cdbm, stamped with git describe
```

## License

MIT. See [LICENSE](LICENSE).
