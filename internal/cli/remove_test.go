package cli

import (
	"slices"
	"strings"
	"testing"
)

func TestRemove(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantLeft []string
		wantErr  string
	}{
		{name: "remove", args: []string{"remove", "a"}, wantLeft: []string{"b", "c"}},
		{name: "alias", args: []string{"rm", "b"}, wantLeft: []string{"a", "c"}},
		{name: "unknown", args: []string{"remove", "nosuch"}, wantLeft: []string{"a", "b", "c"}, wantErr: "does not exist"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			s := seedStore(t, map[string]string{"a": dir, "b": dir, "c": dir})
			out, _, err := run(t, s, tt.args...)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want one containing %q", err, tt.wantErr)
				}
			} else if err != nil {
				t.Fatal(err)
			} else if !strings.HasPrefix(out, "Removed bookmark") {
				t.Errorf("output = %q", out)
			}
			if got := names(s); !slices.Equal(got, tt.wantLeft) {
				t.Errorf("bookmarks left = %v, want %v", got, tt.wantLeft)
			}
		})
	}
}
