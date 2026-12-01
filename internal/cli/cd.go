package cli

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/urfave/cli/v3"
)

func (c *CLI) RunCdCommand(ctx context.Context, cmd *cli.Command) error {
	firstArg := cmd.Args().Get(0)
	if err := c.store.ValidateBookmarkName(firstArg); err != nil {
		return err
	}

	bookmark, err := c.store.GetOne(firstArg)
	if err != nil {
		return err
	}

	cleanedPath := filepath.Clean(bookmark.Directory)

	fileInfo, err := os.Lstat(cleanedPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("bookmark directory no longer exists at: %s", cleanedPath)
		}
		return fmt.Errorf("failed to access directory: %w", err)
	}

	if fileInfo.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("security violation: path is a symlink at: %s", cleanedPath)
	}
	if !fileInfo.IsDir() {
		return fmt.Errorf("path is not a directory: %s", cleanedPath)
	}

	_, err = fmt.Fprintf(cmd.Root().Writer, "cd %s\n", shellQuote(cleanedPath))
	return err
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}
