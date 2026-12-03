package cli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func (c *CLI) newRemoveCommand() *cli.Command {
	return &cli.Command{
		Name:          "remove",
		Usage:         "remove a bookmark",
		Aliases:       []string{"rm"},
		ArgsUsage:     "<name>",
		ShellComplete: c.completeBookmark,
		Action:        c.RunRemoveCommand,
	}
}

func (c *CLI) RunRemoveCommand(ctx context.Context, cmd *cli.Command) error {
	name := cmd.Args().Get(0)
	if name == "" {
		return fmt.Errorf("no bookmark name specified (see %s --help)", cmd.FullName())
	}
	if cmd.NArg() > 1 {
		return fmt.Errorf("unexpected argument %q (see %s --help)", cmd.Args().Get(1), cmd.FullName())
	}
	if err := c.store.Delete(name); err != nil {
		return err
	}
	c.logDebug("remove", map[string]any{
		"name": name,
	})
	_, err := fmt.Fprintf(cmd.Root().Writer, "Removed bookmark '%s'\n", name)
	return err
}
