package service

import (
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type Storage struct{ dir string }

func New(dir string) *Storage { return &Storage{dir: dir} }

// validKey keeps object keys relative and canonical on every supported platform.
func validKey(key string) bool {
	return filepath.IsLocal(key) && path.Clean(key) == key && key != "." && !strings.ContainsAny(key, "\\\x00")
}

func (s *Storage) Save(_ context.Context, key string, data []byte) error {
	if !validKey(key) {
		return fmt.Errorf("invalid file key")
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}
	root, err := os.OpenRoot(s.dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	if err := root.MkdirAll(path.Dir(key), 0o700); err != nil {
		return err
	}
	file, err := root.OpenFile(key, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if writeErr != nil {
		_ = root.Remove(key)
		return writeErr
	}
	if closeErr != nil {
		_ = root.Remove(key)
		return closeErr
	}
	return nil
}

// Open confines file access to the upload root, including symlink resolution.
func (s *Storage) Open(_ context.Context, key string) (*os.File, error) {
	if !validKey(key) {
		return nil, fmt.Errorf("invalid file key")
	}
	root, err := os.OpenRoot(s.dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	return root.Open(key)
}

func (s *Storage) Read(ctx context.Context, key string) ([]byte, error) {
	file, err := s.Open(ctx, key)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	return io.ReadAll(file)
}

func (s *Storage) Delete(_ context.Context, key string) error {
	if !validKey(key) {
		return fmt.Errorf("invalid file key")
	}
	root, err := os.OpenRoot(s.dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	return root.Remove(key)
}
