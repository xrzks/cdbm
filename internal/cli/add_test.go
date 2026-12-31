package cli

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestAdd(t *testing.T) {
	tests := []struct {
		name     string
		dirName  string
		args     func(dir string) []string
		existing map[string]string
		want     []string
		wantErr  string
	}{
		{name: "explicit name", dirName: "proj", args: func(d string) []string { return []string{"--name", "p", "-d", d} }, want: []string{"p"}},
		{name: "name from directory", dirName: "my project!", args: func(d string) []string { return []string{"--directory", d} }, want: []string{"myproject"}},
		{name: "name from working directory", dirName: "here", args: func(string) []string { return nil }, want: []string{"here"}},
		{name: "invalid name", dirName: "proj", args: func(d string) []string { return []string{"--name", "bad name", "-d", d} }, wantErr: "invalid characters"},
		{name: "name too long", dirName: "proj", args: func(d string) []string { return []string{"--name", strings.Repeat("a", 101), "-d", d} }, wantErr: "too long"},
		{name: "unusable directory name", dirName: "!!!", args: func(d string) []string { return []string{"-d", d} }, wantErr: "cannot generate valid name"},
		{name: "relative directory", dirName: "here", args: func(string) []string { return []string{"-d", "."} }, want: []string{"here"}},
		{name: "named like a command", dirName: "proj", args: func(string) []string { return []string{"--name", "rm"} }, wantErr: "is a cdbm command"},
		{name: "directory named like a command", dirName: "list", args: func(string) []string { return nil }, wantErr: "choose one with --name"},
		{name: "directory named like a flag", dirName: "-x", args: func(string) []string { return nil }, wantErr: "looks like a flag"},
		{name: "missing directory", dirName: "proj", args: func(d string) []string { return []string{"-d", d + "-gone"} }, wantErr: "does not exist"},
		{name: "duplicate", dirName: "proj", existing: map[string]string{"proj": ""}, args: func(d string) []string { return []string{"-d", d} }, want: []string{"proj"}, wantErr: "already exists"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := mkdir(t, filepath.Join(t.TempDir(), tt.dirName))
			t.Chdir(dir)
			for name := range tt.existing {
				tt.existing[name] = dir
			}
			s := seedStore(t, tt.existing)
			out, _, err := run(t, s, append([]string{"add"}, tt.args(dir)...)...)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want one containing %q", err, tt.wantErr)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				if !strings.HasPrefix(out, "Added bookmark '"+tt.want[0]+"'") {
					t.Errorf("output = %q", out)
				}
			}
			if got := names(s); !slices.Equal(got, tt.want) {
				t.Errorf("bookmarks = %v, want %v", got, tt.want)
			}
		})
	}
}
