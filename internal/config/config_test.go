package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		config  string // config.json contents; empty means no file
		env     map[string]string
		want    func(home, configHome string) string
		wantErr bool
	}{
		{
			name: "default",
			want: func(_, c string) string { return filepath.Join(c, "cdbm", "store.json") },
		},
		{
			name:   "custom path",
			config: `{"store_path": "/custom/store/path.json"}`,
			want:   func(_, _ string) string { return "/custom/store/path.json" },
		},
		{
			name:   "env var",
			config: `{"store_path": "$CUSTOM_DIR/store.json"}`,
			env:    map[string]string{"CUSTOM_DIR": "/custom"},
			want:   func(_, _ string) string { return "/custom/store.json" },
		},
		{
			name:   "tilde",
			config: `{"store_path": "~/custom/store.json"}`,
			want:   func(h, _ string) string { return filepath.Join(h, "custom", "store.json") },
		},
		{name: "invalid json", config: `invalid json`, wantErr: true},
		{name: "empty store path", config: `{"store_path": ""}`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home, configHome := t.TempDir(), t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("XDG_CONFIG_HOME", configHome)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			if tt.config != "" {
				dir := filepath.Join(configHome, "cdbm")
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(tt.config), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			cfg, err := Load()
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Load() = %+v, want error", cfg)
				}
				return
			}
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if want := tt.want(home, configHome); cfg.StorePath != want {
				t.Errorf("StorePath = %v, want %v", cfg.StorePath, want)
			}
		})
	}
}

func TestPaths(t *testing.T) {
	tests := []struct {
		name string
		fn   func() (string, error)
		env  string
		want func(home, xdg string) string
	}{
		{name: "config from xdg", fn: Dir, env: "XDG_CONFIG_HOME", want: func(_, x string) string { return filepath.Join(x, "cdbm") }},
		{name: "config from home", fn: Dir, want: func(h, _ string) string { return filepath.Join(h, ".config", "cdbm") }},
		{name: "state from xdg", fn: StateDir, env: "XDG_STATE_HOME", want: func(_, x string) string { return filepath.Join(x, "cdbm") }},
		{name: "state from home", fn: StateDir, want: func(h, _ string) string { return filepath.Join(h, ".local", "state", "cdbm") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home, xdg := t.TempDir(), t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("XDG_CONFIG_HOME", "")
			t.Setenv("XDG_STATE_HOME", "")
			if tt.env != "" {
				t.Setenv(tt.env, xdg)
			}
			got, err := tt.fn()
			if err != nil {
				t.Fatal(err)
			}
			if want := tt.want(home, xdg); got != want {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}

func TestExpandPath(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		envVars  map[string]string
		expected string
	}{
		{name: "simple path", input: "/simple/path", expected: "/simple/path"},
		{name: "env var", input: "$TEST_VAR/path", envVars: map[string]string{"TEST_VAR": "/test"}, expected: "/test/path"},
		{name: "env var with braces", input: "${TEST_VAR}/path", envVars: map[string]string{"TEST_VAR": "/test"}, expected: "/test/path"},
		{name: "tilde alone", input: "~", expected: "/home/user"},
		{name: "tilde with path", input: "~/path", expected: "/home/user/path"},
		{name: "tilde in a name", input: "~user/path", expected: "~user/path"},
		{name: "empty string", input: "", expected: ""},
		{name: "no expansion", input: "no/special/chars", expected: "no/special/chars"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("HOME", "/home/user")
			for k, v := range tt.envVars {
				t.Setenv(k, v)
			}
			if result := ExpandPath(tt.input); result != tt.expected {
				t.Errorf("ExpandPath() = %v, want %v", result, tt.expected)
			}
		})
	}
}
