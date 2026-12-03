// Package cli defines the cdbm command-line interface and its subcommands.
package cli

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"github.com/urfave/cli/v3"

	"github.com/xrzks/cdbm/internal/config"
	"github.com/xrzks/cdbm/internal/logger"
	"github.com/xrzks/cdbm/internal/store"
)

type CLI struct {
	store  *store.Store
	logger logger.Logger
	errOut io.Writer // the root command's ErrWriter, for warnings
}

// New builds the cdbm command backed by s. version is reported by --version.
func New(version string, s *store.Store) *cli.Command {
	c := &CLI{store: s}
	cmd := &cli.Command{
		Name:                            "cdbm",
		Usage:                           "manage directory bookmarks",
		Version:                         version,
		UsageText:                       "cdbm [global options] <name>\ncdbm [global options] <command> [command options]",
		EnableShellCompletion:           true,
		ConfigureShellCompletionCommand: configureCompletionCommand,
		ShellComplete:                   c.completeRoot,
		// urfave's own help command exits the process (status 3) for an unknown
		// topic, so rootAction handles `help` instead.
		HideHelpCommand: true,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "debug",
				Aliases: []string{"D"},
				Usage:   "append debug logs to ~/.local/state/cdbm/logs.jsonl",
			},
		},
		Before: c.setupLogger,
		After:  c.closeLogger,
		Commands: []*cli.Command{
			c.newAddCommand(),
			c.newListCommand(),
			c.newEditCommand(),
			c.newRemoveCommand(),
			c.newCleanCommand(),
			c.newInitCommand(),
		},
		Action: c.rootAction,
	}
	setUsageErrors(cmd)
	return cmd
}

// setUsageErrors installs onUsageError on cmd and every nested subcommand.
func setUsageErrors(cmd *cli.Command) {
	cmd.OnUsageError = onUsageError
	for _, sub := range cmd.Commands {
		setUsageErrors(sub)
	}
}

// onUsageError returns usage errors instead of printing them with the full
// help; main prints the returned error, so this keeps it to a single line.
func onUsageError(_ context.Context, cmd *cli.Command, err error, _ bool) error {
	return fmt.Errorf("%w (see %s --help)", err, cmd.FullName())
}

// rootAction shows help for `cdbm`, `cdbm help` and `cdbm help <command>`,
// and otherwise treats the argument as a bookmark to change into.
func (c *CLI) rootAction(ctx context.Context, cmd *cli.Command) error {
	a := cmd.Args().Slice()
	switch {
	case len(a) == 0 || (len(a) == 1 && a[0] == "help"):
		return cli.ShowRootCommandHelp(cmd)
	case len(a) == 2 && a[0] == "help":
		if sub := cmd.Command(a[1]); sub != nil && !sub.Hidden {
			return cli.ShowCommandHelp(ctx, cmd, a[1])
		}
		return fmt.Errorf("unknown command %q (see %s --help)", a[1], cmd.FullName())
	case len(a) > 1:
		return fmt.Errorf("unexpected argument %q (see %s --help)", a[1], cmd.FullName())
	}
	return c.RunCdCommand(ctx, cmd)
}

// noArgs wraps the action of a command that takes no positional arguments and
// rejects any. It is not a Before hook because those also run during shell
// completion, where the word being completed arrives as an argument.
func noArgs(action cli.ActionFunc) cli.ActionFunc {
	return func(ctx context.Context, cmd *cli.Command) error {
		if cmd.NArg() > 0 {
			return fmt.Errorf("unexpected argument %q (see %s --help)", cmd.Args().First(), cmd.FullName())
		}
		return action(ctx, cmd)
	}
}

func (c *CLI) setupLogger(ctx context.Context, cmd *cli.Command) (context.Context, error) {
	c.errOut = cmd.Root().ErrWriter
	if cmd.Bool("debug") {
		statePath, err := config.StateDir()
		if err != nil {
			return ctx, fmt.Errorf("failed to initialize debug logging: %w", err)
		}
		logPath := filepath.Join(statePath, "logs.jsonl")
		lgr, err := logger.NewFileLogger(logPath)
		if err != nil {
			return ctx, fmt.Errorf("failed to create debug logger: %w", err)
		}
		c.logger = lgr
	}
	return ctx, nil
}

func (c *CLI) closeLogger(ctx context.Context, cmd *cli.Command) error {
	if c.logger != nil {
		if fl, ok := c.logger.(*logger.FileLogger); ok {
			return fl.Close()
		}
	}
	return nil
}

func (c *CLI) logDebug(action string, details map[string]any) {
	if c.logger != nil {
		if err := c.logger.Log(action, details); err != nil {
			_, _ = fmt.Fprintf(c.errOut, "warning: failed to write debug log entry: %v\n", err)
		}
	}
}
