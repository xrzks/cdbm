package cli

import (
	"context"

	"charm.land/lipgloss/v2"
	"github.com/urfave/cli/v3"
)

func (c *CLI) newListCommand() *cli.Command {
	return &cli.Command{
		Name:   "list",
		Usage:  "list bookmarks",
		Before: noArgs,
		Action: c.RunListCommand,
	}
}

func (c *CLI) RunListCommand(ctx context.Context, cmd *cli.Command) error {
	for _, bookmark := range c.store.GetAll() {
		if _, err := lipgloss.Fprintln(cmd.Root().Writer, bookmark.Pretty()); err != nil {
			return err
		}
	}
	return nil
}
