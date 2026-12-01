package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCd(t *testing.T) {
	base := t.TempDir()
	dir := mkdir(t, filepath.Join(base, "it's here"))
	file := filepath.Join(base, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatal(err)
	}
	s := seedStore(t, map[string]string{
		"dir":       dir,
		"untidy":    dir + "/./",
		"gone":      filepath.Join(base, "gone"),
		"file":      file,
		"link":      link,
		"bad name!": dir,
	})

	tests := []struct {
		name    string
		want    string
		wantErr string
	}{
		{name: "dir", want: "cd '" + strings.ReplaceAll(dir, "'", `'\''`) + "'\n"},
		{name: "untidy", want: "cd '" + strings.ReplaceAll(dir, "'", `'\''`) + "'\n"},
		{name: "gone", wantErr: "no longer exists"},
		{name: "file", wantErr: "not a directory"},
		{name: "link", wantErr: "symlink"},
		{name: "bad name!", wantErr: "invalid characters"},
		{name: "unknown", wantErr: "does not exist"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, _, err := run(t, s, tt.name)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want one containing %q", err, tt.wantErr)
				}
				if out != "" {
					t.Fatalf("unexpected output %q", out)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if out != tt.want {
				t.Errorf("output = %q, want %q", out, tt.want)
			}
		})
	}
}
