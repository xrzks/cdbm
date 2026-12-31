package cli

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestClean(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantLeft   []string
		wantOutput string
	}{
		{name: "both", wantLeft: []string{"valid"}, wantOutput: "Removed 3 bookmark(s)"},
		{name: "invalid names only", args: []string{"--invalid-names"}, wantLeft: []string{"missing", "valid"}, wantOutput: "Removed 2 bookmark(s)"},
		{name: "missing dirs only", args: []string{"--missing-dirs"}, wantLeft: []string{"invalid space", "invalid@symbol", "valid"}, wantOutput: "Removed 1 bookmark(s)"},
		{name: "dry run", args: []string{"--dry-run"}, wantLeft: []string{"invalid space", "invalid@symbol", "missing", "valid"}, wantOutput: "Would remove 3 bookmark(s)"},
		{name: "dry run alias", args: []string{"-n"}, wantLeft: []string{"invalid space", "invalid@symbol", "missing", "valid"}, wantOutput: "Would remove 3 bookmark(s)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base := t.TempDir()
			existing := mkdir(t, filepath.Join(base, "existing"))
			s := seedStore(t, map[string]string{
				"valid":          existing,
				"missing":        filepath.Join(base, "does-not-exist"),
				"invalid space":  existing,
				"invalid@symbol": existing,
			})
			out, _, err := run(t, s, append([]string{"clean"}, tt.args...)...)
			if err != nil {
				t.Fatal(err)
			}
			if got := names(s); !slices.Equal(got, tt.wantLeft) {
				t.Errorf("bookmarks left = %v, want %v", got, tt.wantLeft)
			}
			if !strings.Contains(out, tt.wantOutput) {
				t.Errorf("output %q does not contain %q", out, tt.wantOutput)
			}
		})
	}
}

func TestCleanNothingToDo(t *testing.T) {
	tests := []struct {
		name      string
		bookmarks map[string]string
		want      string
	}{
		{name: "empty store", want: "No bookmarks to clean\n"},
		{name: "all valid", bookmarks: map[string]string{"a": "", "b": ""}, want: "All bookmarks point to valid directories\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for name := range tt.bookmarks {
				tt.bookmarks[name] = mkdir(t, filepath.Join(t.TempDir(), name))
			}
			s := seedStore(t, tt.bookmarks)
			out, _, err := run(t, s, "clean")
			if err != nil {
				t.Fatal(err)
			}
			if out != tt.want {
				t.Errorf("output = %q, want %q", out, tt.want)
			}
			if got := len(s.GetAll()); got != len(tt.bookmarks) {
				t.Errorf("%d bookmarks left, want %d", got, len(tt.bookmarks))
			}
		})
	}
}
