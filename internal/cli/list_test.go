package cli

import (
	"strings"
	"testing"
)

func TestList(t *testing.T) {
	tests := []struct {
		name      string
		bookmarks map[string]string
		want      []string
	}{
		{name: "empty"},
		{name: "plain", bookmarks: map[string]string{"b": "/tmp/b", "a": "/tmp/a"}, want: []string{"a → /tmp/a", "b → /tmp/b"}},
		{name: "spaces in path", bookmarks: map[string]string{"s": "/tmp/with spaces"}, want: []string{"s → /tmp/with spaces"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, diagnostics, err := run(t, seedStore(t, tt.bookmarks), "list")
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Split(strings.TrimSuffix(out, "\n"), "\n"); len(tt.want) > 0 && strings.Join(got, "|") != strings.Join(tt.want, "|") {
				t.Errorf("lines = %q, want %q", got, tt.want)
			}
			if len(tt.want) == 0 && out != "" {
				t.Errorf("output = %q, want none", out)
			}
			if diagnostics != "" || strings.Contains(out, "\x1b[") {
				t.Errorf("want plain stdout only: stdout=%q stderr=%q", out, diagnostics)
			}
		})
	}
}
