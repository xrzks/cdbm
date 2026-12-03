package cli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func (c *CLI) newEditCommand() *cli.Command {
	return &cli.Command{
		Name:          "edit",
		Usage:         "rename or move a bookmark",
		ArgsUsage:     "<name>",
		ShellComplete: c.completeBookmark,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  "name",
				Usage: "new bookmark name",
			},
			&cli.StringFlag{
				Name:    "directory",
				Aliases: []string{"d"},
				Usage:   "new directory",
			},
		},
		Action: c.RunEditCommand,
	}
}

func (c *CLI) RunEditCommand(ctx context.Context, cmd *cli.Command) error {
	name := cmd.Args().Get(0)
	if name == "" {
		return fmt.Errorf("no bookmark name specified (see %s --help)", cmd.FullName())
	}
	if cmd.NArg() > 1 {
		return fmt.Errorf("unexpected argument %q (see %s --help)", cmd.Args().Get(1), cmd.FullName())
	}
	newName := cmd.String("name")
	newDirectory := cmd.String("directory")

	if newName == "" && newDirectory == "" {
		return fmt.Errorf("at least one of --name or --directory is required (see %s --help)", cmd.FullName())
	}

	if newName != "" {
		if err := c.store.ValidateBookmarkName(newName); err != nil {
			return err
		}
	}

	if err := c.store.Edit(name, newName, newDirectory); err != nil {
		return err
	}

	details := map[string]any{
		"old_name": name,
	}
	if newName != "" {
		details["new_name"] = newName
	}
	if newDirectory != "" {
		details["new_directory"] = newDirectory
	}
	c.logDebug("edit", details)

	w := cmd.Root().Writer
	if newName != "" {
		if _, err := fmt.Fprintf(w, "Edited bookmark '%s' -> name changed to '%s'\n", name, newName); err != nil {
			return err
		}
		name = newName
	}
	if newDirectory != "" {
		if _, err := fmt.Fprintf(w, "Edited bookmark '%s' -> directory changed to %s\n", name, newDirectory); err != nil {
			return err
		}
	}
	return nil
}
