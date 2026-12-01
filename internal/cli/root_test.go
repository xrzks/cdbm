package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/urfave/cli/v3"

	"github.com/xrzks/cdbm/internal/logger"
	"github.com/xrzks/cdbm/internal/store"
)

// newTestStore returns an empty store in a temporary directory.
func newTestStore(t *testing.T) *store.Store {
	t.Helper()
	s, err := store.NewStore(filepath.Join(t.TempDir(), "store.json"))
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	return s
}

// seedStore returns a store holding bookmarks (name → directory) as written,
// without the validation Add applies, so tests can seed invalid entries.
func seedStore(t *testing.T, bookmarks map[string]string) *store.Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "store.json")
	entries := make(map[string]*store.Bookmark, len(bookmarks))
	for name, dir := range bookmarks {
		entries[name] = &store.Bookmark{Name: name, Directory: dir}
	}
	data, err := json.Marshal(entries)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := store.NewStore(path)
	if err != nil {
		t.Fatalf("failed to load store: %v", err)
	}
	return s
}

// names returns the sorted names of the bookmarks in s.
func names(s *store.Store) []string {
	var out []string
	for _, b := range s.GetAll() {
		out = append(out, b.Name)
	}
	slices.Sort(out)
	return out
}

// mkdir creates dir and its parents and returns it.
func mkdir(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// run executes the command against s with captured output, as main would.
func run(t *testing.T, s *store.Store, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, diagnostics bytes.Buffer
	cmd := New("test", s)
	cmd.Writer, cmd.ErrWriter = &out, &diagnostics
	err = cmd.Run(context.Background(), append([]string{"cdbm"}, args...))
	return out.String(), diagnostics.String(), err
}

func TestHelp(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"-h"}, {"help"}, {}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			out, diagnostics, err := run(t, newTestStore(t), args...)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"cdbm", "manage directory bookmarks", "add", "clean", "--help", "--version"} {
				if !strings.Contains(out, want) {
					t.Errorf("help missing %q: %s", want, out)
				}
			}
			if diagnostics != "" {
				t.Fatalf("unexpected diagnostics: %s", diagnostics)
			}
		})
	}
}

func TestHelpForCommand(t *testing.T) {
	out, _, err := run(t, newTestStore(t), "help", "add")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "bookmark a directory") {
		t.Fatalf("help for add missing its usage: %s", out)
	}
}

func TestVersion(t *testing.T) {
	out, diagnostics, err := run(t, newTestStore(t), "--version")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "test") {
		t.Fatalf("version output %q does not contain the version", out)
	}
	if diagnostics != "" {
		t.Fatalf("unexpected diagnostics: %s", diagnostics)
	}
}

// Every subcommand must report usage errors on one line through main rather
// than printing help.
func TestUsageErrorsAreReturned(t *testing.T) {
	for _, args := range [][]string{
		{"--unknown"},
		{"a", "b"},
		{"help", "nosuch"},
		{"add", "--unknown"},
		{"add", "stray"},
		{"list", "stray"},
		{"edit"},
		{"edit", "a"},
		{"edit", "a", "b", "--name", "c"},
		{"remove"},
		{"remove", "a", "b"},
		{"clean", "stray"},
		{"clean", "--unknown"},
		{"init"},
		{"init", "tcsh"},
		{"init", "bash", "stray"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			out, diagnostics, err := run(t, newTestStore(t), args...)
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), "--help)") {
				t.Fatalf("error does not point at --help: %v", err)
			}
			if out != "" || diagnostics != "" {
				t.Fatalf("returned error should be reported only by main: stdout=%q stderr=%q", out, diagnostics)
			}
		})
	}
}

func TestSetupLogger(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantLog bool
	}{
		{name: "without debug", args: []string{"cdbm", "list"}},
		{name: "with debug", args: []string{"cdbm", "--debug", "list"}, wantLog: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stateDir := t.TempDir()
			t.Setenv("XDG_STATE_HOME", stateDir)
			cmd := New("test", newTestStore(t))
			cmd.Writer, cmd.ErrWriter = io.Discard, io.Discard
			if err := cmd.Run(context.Background(), tt.args); err != nil {
				t.Fatal(err)
			}
			_, err := os.Stat(filepath.Join(stateDir, "cdbm", "logs.jsonl"))
			if gotLog := err == nil; gotLog != tt.wantLog {
				t.Fatalf("log file exists = %v, want %v (stat: %v)", gotLog, tt.wantLog, err)
			}
		})
	}
}

func TestCloseLogger(t *testing.T) {
	fileLogger, err := logger.NewFileLogger(filepath.Join(t.TempDir(), "test.log"))
	if err != nil {
		t.Fatalf("failed to create file logger: %v", err)
	}
	tests := []struct {
		name   string
		logger logger.Logger
	}{
		{name: "no logger"},
		{name: "file logger", logger: fileLogger},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &CLI{store: newTestStore(t), logger: tt.logger}
			if err := c.closeLogger(context.Background(), testCommand()); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestLogDebug(t *testing.T) {
	fileLogger, err := logger.NewFileLogger(filepath.Join(t.TempDir(), "test.log"))
	if err != nil {
		t.Fatalf("failed to create file logger: %v", err)
	}
	t.Cleanup(func() {
		if err := fileLogger.Close(); err != nil {
			t.Error(err)
		}
	})
	tests := []struct {
		name        string
		logger      logger.Logger
		wantWarning bool
	}{
		{name: "no logger"},
		{name: "file logger", logger: fileLogger},
		{name: "failing logger", logger: &mockErrorLogger{}, wantWarning: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stderr bytes.Buffer
			c := &CLI{store: newTestStore(t), logger: tt.logger, errOut: &stderr}
			c.logDebug("test", map[string]any{"key": "value"})
			gotWarning := strings.Contains(stderr.String(), "warning: failed to write debug log entry")
			if gotWarning != tt.wantWarning {
				t.Fatalf("warning = %v, want %v: %q", gotWarning, tt.wantWarning, stderr.String())
			}
		})
	}
}

// testCommand returns a command whose output is discarded, for calling the Run
// functions directly.
func testCommand() *cli.Command {
	return &cli.Command{Writer: io.Discard, ErrWriter: io.Discard}
}

// mockErrorLogger is a logger that always fails.
type mockErrorLogger struct{}

func (m *mockErrorLogger) Log(action string, details map[string]any) error {
	return errors.New("mock logger error")
}
