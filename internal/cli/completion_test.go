package cli

import (
	"strings"
	"testing"
)

func TestShellCompletion(t *testing.T) {
	s := seedStore(t, map[string]string{"docs": "/tmp/docs", "work": "/tmp/work"})
	tests := []struct {
		args []string
		want []string // exact lines, in order
	}{
		{nil, []string{
			"add:bookmark a directory", "list:list bookmarks", "edit:rename or move a bookmark",
			"remove:remove a bookmark", "clean:remove bookmarks with missing directories or invalid names",
			"init:print shell integration code", "completion:print the shell completion script",
			"docs:/tmp/docs", "work:/tmp/work",
		}},
		{[]string{"docs"}, nil},
		{[]string{"rm"}, []string{"docs:/tmp/docs", "work:/tmp/work"}},
		{[]string{"rm", "docs"}, nil},
		{[]string{"edit"}, []string{"docs:/tmp/docs", "work:/tmp/work"}},
		{[]string{"edit", "docs", "--n"}, []string{"--name:new bookmark name"}},
		{[]string{"add", "--d"}, []string{"--directory:directory to bookmark (default: current directory)", "--debug:append debug logs to ~/.local/state/cdbm/logs.jsonl"}},
		{[]string{"init"}, []string{"bash", "zsh", "fish"}},
		{[]string{"completion"}, []string{"bash:print the bash completion script", "zsh:print the zsh completion script", "fish:print the fish completion script"}},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			out, stderr, err := run(t, s, append(tt.args, "--generate-shell-completion")...)
			if err != nil {
				t.Fatalf("error: %v (stderr %q)", err, stderr)
			}
			var got []string
			if out != "" {
				got = strings.Split(strings.TrimSuffix(out, "\n"), "\n")
			}
			if strings.Join(got, "|") != strings.Join(tt.want, "|") {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCompletionScripts(t *testing.T) {
	for shell, want := range map[string]string{
		"fish": "command cdbm $args --generate-shell-completion",
		"bash": "complete ",
		"zsh":  "compdef ",
	} {
		t.Run(shell, func(t *testing.T) {
			out, _, err := run(t, newTestStore(t), "completion", shell)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out, want) {
				t.Errorf("%s script lacks %q:\n%s", shell, want, out)
			}
		})
	}
}

func TestCompletionUnknownShell(t *testing.T) {
	out, diagnostics, err := run(t, newTestStore(t), "completion", "pwsh")
	if err == nil || !strings.Contains(err.Error(), "unsupported shell") {
		t.Fatalf("want an unsupported shell error, got %v", err)
	}
	if out != "" || diagnostics != "" {
		t.Fatalf("returned error should be reported only by main: stdout=%q stderr=%q", out, diagnostics)
	}
}
