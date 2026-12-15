// Package config loads cdbm's configuration and resolves its XDG configuration
// and state directories.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

const (
	appName           = "cdbm"
	defaultConfigFile = "config.toml"
	defaultStoreFile  = "store.json"
)

// Config is cdbm's configuration, read from config.toml in Dir.
type Config struct {
	StorePath string `toml:"store-path"`
}

// Load reads config.toml from Dir, defaulting the store to store.json beside it.
func Load() (*Config, error) {
	configPath, err := Dir()
	if err != nil {
		return nil, fmt.Errorf("failed to get configuration directory path: %w", err)
	}

	cfg := &Config{
		StorePath: filepath.Join(configPath, defaultStoreFile),
	}

	data, err := os.ReadFile(filepath.Join(configPath, defaultConfigFile))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return cfg, nil
		}
		return nil, fmt.Errorf("failed to read configuration file: %w", err)
	}

	if err := toml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse configuration TOML: %w", err)
	}

	// Clean turns an empty path into ".", so check before cleaning.
	expanded := ExpandPath(cfg.StorePath)
	if expanded == "" {
		return nil, fmt.Errorf("config field 'store-path' is empty: set a store path in %s", filepath.Join(configPath, defaultConfigFile))
	}
	cfg.StorePath = filepath.Clean(expanded)

	return cfg, nil
}

// Dir returns $XDG_CONFIG_HOME/cdbm, or ~/.config/cdbm when
// XDG_CONFIG_HOME is unset or not absolute.
func Dir() (string, error) {
	return xdgDir("XDG_CONFIG_HOME", ".config")
}

// StateDir returns $XDG_STATE_HOME/cdbm, or ~/.local/state/cdbm when
// XDG_STATE_HOME is unset or not absolute.
func StateDir() (string, error) {
	return xdgDir("XDG_STATE_HOME", filepath.Join(".local", "state"))
}

// xdgDir follows the XDG base directory spec, which says relative values must
// be ignored.
func xdgDir(env, fallback string) (string, error) {
	if dir := os.Getenv(env); filepath.IsAbs(dir) {
		return filepath.Join(dir, appName), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to find home directory: %w", err)
	}
	return filepath.Join(home, fallback, appName), nil
}

// ExpandPath expands $VAR references and a leading ~ in a user-supplied path.
func ExpandPath(path string) string {
	path = os.ExpandEnv(path)
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return filepath.Join(home, path[1:])
}
