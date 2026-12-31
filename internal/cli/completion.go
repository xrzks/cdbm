package cli

import (
	"context"
	_ "embed"
	"fmt"
	"slices"
	"strings"

	"github.com/urfave/cli/v3"
)

//go:embed completion.fish
var completionFish string

// configureCompletionCommand adjusts the `completion` command urfave adds for
// EnableShellCompletion: it is shown in help, offers only the shells the
// wrapper supports, and prints cdbm's own fish script, which calls the binary
// directly (not the wrapper function) and completes directories after -d.
func configureCompletionCommand(cmd *cli.Command) {
	cmd.Hidden = false
	cmd.Usage = "print the shell completion script"
	cmd.ArgsUsage = "<bash|zsh|fish>"
	cmd.Description = "Fish: cdbm completion fish > ~/.config/fish/completions/cdbm.fish\n" +
		"Bash: add `source <(cdbm completion bash)` to ~/.bashrc\n" +
		"Zsh:  add `source <(cdbm completion zsh)` to ~/.zshrc, after compinit"
	cmd.Commands = slices.DeleteFunc(cmd.Commands, func(sub *cli.Command) bool {
		return sub.Name == "pwsh"
	})
	// Runs when no known shell is given; urfave's default would print a help
	// topic error and exit the process itself.
	cmd.Action = func(ctx context.Context, cmd *cli.Command) error {
		if cmd.NArg() == 0 {
			return cli.ShowSubcommandHelp(cmd)
		}
		return fmt.Errorf("unsupported shell %q: use bash, zsh, or fish (see %s --help)", cmd.Args().First(), cmd.FullName())
	}
	for _, sub := range cmd.Commands {
		sub.Usage = fmt.Sprintf("print the %s completion script", sub.Name)
		if sub.Name == "fish" {
			sub.Action = func(_ context.Context, cmd *cli.Command) error {
				_, err := fmt.Fprint(cmd.Root().Writer, completionFish)
				return err
			}
		}
	}
}

// completeRoot suggests subcommands and bookmark names for `cdbm <TAB>`.
func (c *CLI) completeRoot(ctx context.Context, cmd *cli.Command) {
	if completingFlag(cmd) {
		cli.DefaultCompleteWithFlags(ctx, cmd)
		return
	}
	if cmd.NArg() > 0 {
		return
	}
	w := cmd.Root().Writer
	for _, sub := range cmd.Commands {
		if !sub.Hidden {
			_, _ = fmt.Fprintf(w, "%s:%s\n", sub.Name, sub.Usage)
		}
	}
	c.printBookmarks(cmd)
}

// completeBookmark suggests bookmark names for commands that take one.
func (c *CLI) completeBookmark(ctx context.Context, cmd *cli.Command) {
	if completingFlag(cmd) {
		cli.DefaultCompleteWithFlags(ctx, cmd)
		return
	}
	if cmd.NArg() == 0 {
		c.printBookmarks(cmd)
	}
}

// completeShell suggests the shells `init` supports.
func completeShell(ctx context.Context, cmd *cli.Command) {
	if completingFlag(cmd) {
		cli.DefaultCompleteWithFlags(ctx, cmd)
		return
	}
	if cmd.NArg() == 0 {
		_, _ = fmt.Fprintln(cmd.Root().Writer, "bash\nzsh\nfish")
	}
}

// completingFlag reports whether the word being completed is a flag; the
// completion scripts pass it as the last argument only in that case.
func completingFlag(cmd *cli.Command) bool {
	n := cmd.NArg()
	return n > 0 && strings.HasPrefix(cmd.Args().Get(n-1), "-")
}

// printBookmarks writes one `name:directory` completion line per bookmark.
func (c *CLI) printBookmarks(cmd *cli.Command) {
	for _, b := range c.store.GetAll() {
		_, _ = fmt.Fprintf(cmd.Root().Writer, "%s:%s\n", b.Name, b.Directory)
	}
}
