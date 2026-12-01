package store

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// newTestStore returns a store in a temporary directory holding a bookmark
// for each name, all pointing at dir.
func newTestStore(t *testing.T, dir string, names ...string) *Store {
	t.Helper()
	s, err := NewStore(filepath.Join(t.TempDir(), "store.json"))
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	for _, name := range names {
		if err := s.Add(name, dir); err != nil {
			t.Fatalf("Add(%q) error = %v", name, err)
		}
	}
	return s
}

// storeNames returns the sorted bookmark names in s.
func storeNames(s *Store) []string {
	var names []string
	for _, b := range s.GetAll() {
		names = append(names, b.Name)
	}
	slices.Sort(names)
	return names
}

func TestNewStore(t *testing.T) {
	tests := []struct {
		name     string
		path     func(dir string) string
		existing string
		want     []string
	}{
		{name: "new file", path: func(d string) string { return filepath.Join(d, "store.json") }},
		{name: "nested directories", path: func(d string) string { return filepath.Join(d, "nested", "dir", "store.json") }},
		{name: "existing file", path: func(d string) string { return filepath.Join(d, "store.json") }, existing: `{"test":{"name":"test","directory":"/tmp"}}`, want: []string{"test"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.path(t.TempDir())
			if tt.existing != "" {
				if err := os.WriteFile(path, []byte(tt.existing), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			s, err := NewStore(path)
			if err != nil {
				t.Fatalf("NewStore() error = %v", err)
			}
			if s.path != path {
				t.Errorf("path = %v, want %v", s.path, path)
			}
			if _, err := os.Stat(filepath.Dir(path)); err != nil {
				t.Errorf("store directory: %v", err)
			}
			if got := storeNames(s); !slices.Equal(got, tt.want) {
				t.Errorf("bookmarks = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAdd(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name    string
		add     string
		dir     string
		wantErr bool
		want    []string
	}{
		{name: "new", add: "new", dir: dir, want: []string{"existing", "new"}},
		{name: "duplicate", add: "existing", dir: dir, wantErr: true, want: []string{"existing"}},
		{name: "invalid name", add: "test name", dir: dir, wantErr: true, want: []string{"existing"}},
		{name: "missing directory", add: "new", dir: "/non/existent/path", wantErr: true, want: []string{"existing"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t, dir, "existing")
			if err := s.Add(tt.add, tt.dir); (err != nil) != tt.wantErr {
				t.Fatalf("Add() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got := storeNames(s); !slices.Equal(got, tt.want) {
				t.Errorf("bookmarks = %v, want %v", got, tt.want)
			}
			data, err := os.ReadFile(s.path)
			if err != nil || len(data) == 0 {
				t.Errorf("store file not written: %q, %v", data, err)
			}
		})
	}
}

func TestGetOne(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name    string
		get     string
		wantErr bool
	}{
		{name: "found", get: "test"},
		{name: "not found", get: "nonexistent", wantErr: true},
		{name: "invalid name", get: "test name", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bm, err := newTestStore(t, dir, "test").GetOne(tt.get)
			if (err != nil) != tt.wantErr {
				t.Fatalf("GetOne() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && (bm == nil || bm.Name != tt.get || bm.Directory != dir) {
				t.Errorf("GetOne() = %+v", bm)
			}
		})
	}
}

func TestGetAll(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name  string
		names []string
	}{
		{name: "empty"},
		{name: "sorted", names: []string{"b", "a", "c"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, b := range newTestStore(t, dir, tt.names...).GetAll() {
				got = append(got, b.Name)
			}
			want := slices.Sorted(slices.Values(tt.names))
			if !slices.Equal(got, want) {
				t.Errorf("GetAll() = %v, want %v", got, want)
			}
		})
	}
}

func TestDelete(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name    string
		delete  string
		wantErr bool
		want    []string
	}{
		{name: "existing", delete: "a", want: []string{"b"}},
		{name: "not found", delete: "nonexistent", wantErr: true, want: []string{"a", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t, dir, "a", "b")
			if err := s.Delete(tt.delete); (err != nil) != tt.wantErr {
				t.Fatalf("Delete() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got := storeNames(s); !slices.Equal(got, tt.want) {
				t.Errorf("bookmarks = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEdit(t *testing.T) {
	oldDir, newDir := t.TempDir(), t.TempDir()
	tests := []struct {
		name     string
		target   string
		newName  string
		newDir   string
		wantErr  bool
		want     []string
		wantName string
		wantDir  string
	}{
		{name: "rename", target: "test1", newName: "renamed", want: []string{"renamed", "test2"}, wantName: "renamed", wantDir: oldDir},
		{name: "move", target: "test1", newDir: newDir, want: []string{"test1", "test2"}, wantName: "test1", wantDir: newDir},
		{name: "rename and move", target: "test1", newName: "renamed", newDir: newDir, want: []string{"renamed", "test2"}, wantName: "renamed", wantDir: newDir},
		{name: "duplicate name", target: "test1", newName: "test2", wantErr: true, want: []string{"test1", "test2"}},
		{name: "not found", target: "nonexistent", newName: "x", wantErr: true, want: []string{"test1", "test2"}},
		{name: "invalid name", target: "test1", newName: "test name", wantErr: true, want: []string{"test1", "test2"}},
		{name: "missing directory", target: "test1", newDir: "/non/existent/path", wantErr: true, want: []string{"test1", "test2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t, oldDir, "test1", "test2")
			if err := s.Edit(tt.target, tt.newName, tt.newDir); (err != nil) != tt.wantErr {
				t.Fatalf("Edit() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got := storeNames(s); !slices.Equal(got, tt.want) {
				t.Errorf("bookmarks = %v, want %v", got, tt.want)
			}
			if tt.wantErr {
				return
			}
			if bm := s.bookmarks[tt.wantName]; bm == nil || bm.Directory != tt.wantDir {
				t.Errorf("bookmark %q = %+v, want directory %q", tt.wantName, bm, tt.wantDir)
			}
		})
	}
}

func TestLoadFileNotExist(t *testing.T) {
	s := &Store{path: filepath.Join(t.TempDir(), "store.json"), bookmarks: make(map[string]*Bookmark)}
	data, err := s.loadFile()
	if err != nil {
		t.Fatalf("loadFile() error = %v", err)
	}
	if string(data) != "{}" {
		t.Errorf("loadFile() returned %q, want {}", data)
	}
}
