package cli

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/urfave/cli/v3"
)

func (c *CLI) newCleanCommand() *cli.Command {
	return &cli.Command{
		Name:  "clean",
		Usage: "remove bookmarks with missing directories or invalid names",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "dry-run",
				Aliases: []string{"n"},
				Usage:   "show what would happen without making changes",
			},
			&cli.BoolFlag{
				Name:  "invalid-names",
				Usage: "only remove bookmarks with invalid names",
			},
			&cli.BoolFlag{
				Name:  "missing-dirs",
				Usage: "only remove bookmarks whose directories no longer exist",
			},
		},
		Action: noArgs(c.RunCleanCommand),
	}
}

func (c *CLI) RunCleanCommand(ctx context.Context, cmd *cli.Command) error {
	w := cmd.Root().Writer
	cleanInvalidNames := cmd.Bool("invalid-names")
	cleanMissingDirs := cmd.Bool("missing-dirs")

	if !cleanInvalidNames && !cleanMissingDirs {
		cleanInvalidNames = true
		cleanMissingDirs = true
	}

	bookmarks := c.store.GetAll()

	if len(bookmarks) == 0 {
		_, err := fmt.Fprintln(w, "No bookmarks to clean")
		return err
	}

	var removed []string
	var skipped []struct {
		name string
		err  error
	}
	for _, bm := range bookmarks {
		var removeReason string
		if cleanInvalidNames {
			if err := c.store.ValidateBookmarkName(bm.Name); err != nil {
				removeReason = fmt.Sprintf("invalid name: %s", err)
			}
		}

		if removeReason == "" && cleanMissingDirs {
			if _, err := os.Lstat(bm.Directory); err != nil {
				if errors.Is(err, fs.ErrNotExist) {
					removeReason = "directory does not exist"
				} else {
					skipped = append(skipped, struct {
						name string
						err  error
					}{name: bm.Name, err: err})
					continue
				}
			}
		}

		if removeReason != "" {
			if cmd.Bool("dry-run") {
				removed = append(removed, bm.Name)
				c.logDebug("clean", map[string]any{
					"name":      bm.Name,
					"directory": bm.Directory,
					"reason":    removeReason,
					"dry_run":   true,
				})
				continue
			}
			if err := c.store.Delete(bm.Name); err != nil {
				return fmt.Errorf("failed to remove bookmark '%s': %w", bm.Name, err)
			}
			removed = append(removed, bm.Name)
			c.logDebug("clean", map[string]any{
				"name":      bm.Name,
				"directory": bm.Directory,
				"reason":    removeReason,
			})
		}
	}

	for _, s := range skipped {
		_, _ = fmt.Fprintf(cmd.Root().ErrWriter, "warning: skipped bookmark '%s': %v\n", s.name, s.err)
	}

	if len(removed) == 0 {
		_, err := fmt.Fprintln(w, "All bookmarks point to valid directories")
		return err
	}

	verb := "Removed"
	if cmd.Bool("dry-run") {
		verb = "Would remove"
	}
	if _, err := fmt.Fprintf(w, "%s %d bookmark(s):\n", verb, len(removed)); err != nil {
		return err
	}
	for _, name := range removed {
		if _, err := fmt.Fprintf(w, "  - %s\n", name); err != nil {
			return err
		}
	}
	return nil
}
