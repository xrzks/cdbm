package cli

import (
	"context"
	_ "embed"
	"fmt"
	"io"

	"github.com/urfave/cli/v3"
)

//go:embed shell_integration.sh
var shellIntegration string

//go:embed shell_integration.fish
var shellIntegrationFish string

func (c *CLI) newInitCommand() *cli.Command {
	return &cli.Command{
		Name:          "init",
		Usage:         "print shell integration code",
		ArgsUsage:     "<bash|zsh|fish>",
		ShellComplete: completeShell,
		Action:        runInitCommand,
	}
}

func runInitCommand(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() > 1 {
		return fmt.Errorf("unexpected argument %q (see %s --help)", cmd.Args().Get(1), cmd.FullName())
	}
	shell := cmd.Args().Get(0)
	return installShellIntegration(cmd.Root().Writer, shell)
}

func installShellIntegration(w io.Writer, shell string) error {
	switch shell {
	case "zsh", "bash":
		_, err := fmt.Fprintln(w, shellIntegration)
		return err
	case "fish":
		_, err := fmt.Fprintln(w, shellIntegrationFish)
		return err
	case "":
		return fmt.Errorf("no shell specified (see cdbm init --help)")
	default:
		return fmt.Errorf("unsupported shell %q: use bash, zsh, or fish (see cdbm init --help)", shell)
	}
}
