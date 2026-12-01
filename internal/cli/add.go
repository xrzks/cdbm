package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/urfave/cli/v3"
	"github.com/xrzks/cdbm/internal/store"
)

func (c *CLI) newAddCommand() *cli.Command {
	return &cli.Command{
		Name:  "add",
		Usage: "bookmark a directory",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  "name",
				Usage: "bookmark name (default: sanitized directory basename)",
			},
			&cli.StringFlag{
				Name:    "directory",
				Aliases: []string{"d"},
				Usage:   "directory to bookmark (default: current directory)",
			},
		},
		Before: noArgs,
		Action: c.RunAddCommand,
	}
}

func (c *CLI) RunAddCommand(ctx context.Context, cmd *cli.Command) error {
	var name string
	var directory string
	var err error

	nameFlag := cmd.String("name")
	directoryFlag := cmd.String("directory")

	if cmd.IsSet("directory") {
		directory = directoryFlag
	} else {
		directory, err = os.Getwd()
		if err != nil {
			return fmt.Errorf("failed to get current directory: %w", err)
		}
	}
	if cmd.IsSet("name") {
		name = nameFlag
		if err := c.store.ValidateBookmarkName(name); err != nil {
			return err
		}
	} else {
		name = filepath.Base(directory)
		name = store.BookmarkNameSanitizeRegex.ReplaceAllString(name, "")
		if name == "" {
			return fmt.Errorf("cannot generate valid name from directory: %s", directory)
		}
	}
	if err := c.store.Add(name, directory); err != nil {
		return err
	}
	c.logDebug("add", map[string]any{
		"name":      name,
		"directory": directory,
	})
	_, err = fmt.Fprintf(cmd.Root().Writer, "Added bookmark '%s' -> %s\n", name, directory)
	return err
}
