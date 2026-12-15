package store

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// The store file is TOML with one key per bookmark: name = "directory".

func (s *Store) loadFile() (map[string]string, error) {
	dirs := map[string]string{}
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return dirs, nil
		}
		return nil, fmt.Errorf("failed to read bookmarks store file: %w", err)
	}
	if err := toml.Unmarshal(data, &dirs); err != nil {
		return nil, fmt.Errorf("failed to parse bookmarks. The store file may be corrupted: %w", err)
	}
	return dirs, nil
}

func (s *Store) writeFile() error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create bookmarks store directory: %w", err)
	}

	dirs := make(map[string]string, len(s.bookmarks))
	for name, bm := range s.bookmarks {
		dirs[name] = bm.Directory
	}
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(dirs); err != nil {
		return fmt.Errorf("failed to encode bookmarks: %w", err)
	}
	if err := os.WriteFile(s.path, buf.Bytes(), 0o600); err != nil {
		return fmt.Errorf("failed to write bookmarks to store file: %w", err)
	}
	return nil
}
