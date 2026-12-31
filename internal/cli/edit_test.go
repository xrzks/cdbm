package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestEdit(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		newDir   bool
		wantName string
		wantDir  string // "old" or "new"
		wantOut  []string
		wantErr  string
	}{
		{name: "rename", args: []string{"--name", "renamed"}, wantName: "renamed", wantDir: "old", wantOut: []string{"name changed to 'renamed'"}},
		{name: "same name", args: []string{"--name", "orig"}, wantName: "orig", wantDir: "old"},
		{name: "move", newDir: true, wantName: "orig", wantDir: "new", wantOut: []string{"'orig' -> directory changed"}},
		{name: "rename and move", args: []string{"--name", "renamed"}, newDir: true, wantName: "renamed", wantDir: "new", wantOut: []string{"name changed to 'renamed'", "'renamed' -> directory changed"}},
		{name: "invalid new name", args: []string{"--name", "bad name"}, wantErr: "invalid characters"},
		{name: "named like a command", args: []string{"--name", "help"}, wantErr: "is a cdbm command"},
		{name: "duplicate name", args: []string{"--name", "other"}, wantErr: "already exists"},
		{name: "unknown bookmark", args: []string{"--name", "x"}, wantErr: "does not exist"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base := t.TempDir()
			oldDir := mkdir(t, filepath.Join(base, "old"))
			newDir := mkdir(t, filepath.Join(base, "new"))
			s := seedStore(t, map[string]string{"orig": oldDir, "other": oldDir})
			target := "orig"
			if tt.name == "unknown bookmark" {
				target = "nosuch"
			}
			args := append([]string{"edit", target}, tt.args...)
			if tt.newDir {
				args = append(args, "--directory", newDir)
			}
			out, _, err := run(t, s, args...)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want one containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range tt.wantOut {
				if !strings.Contains(out, want) {
					t.Errorf("output %q does not contain %q", out, want)
				}
			}
			b, err := s.GetOne(tt.wantName)
			if err != nil {
				t.Fatal(err)
			}
			want := map[string]string{"old": oldDir, "new": newDir}[tt.wantDir]
			if got, _ := filepath.EvalSymlinks(b.Directory); got != mustEval(t, want) {
				t.Errorf("directory = %q, want %q", b.Directory, want)
			}
		})
	}
}

func mustEval(t *testing.T, path string) string {
	t.Helper()
	p, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return p
}
