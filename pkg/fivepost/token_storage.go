package fivepost

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type TokenStorage interface {
	Load(ctx context.Context) (token string, err error)
	Save(ctx context.Context, token string) error
}

var ErrNoToken = errors.New("fivepost: token not found in storage")

type FileTokenStorage struct {
	Path string

	mu sync.Mutex
}

func (f *FileTokenStorage) Load(ctx context.Context) (string, error) {
	_ = ctx
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.Path == "" {
		return "", ErrNoToken
	}
	b, err := os.ReadFile(f.Path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", ErrNoToken
		}
		return "", err
	}
	if len(b) == 0 {
		return "", ErrNoToken
	}
	return string(b), nil
}

func (f *FileTokenStorage) Save(ctx context.Context, token string) error {
	_ = ctx
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.Path == "" {
		return errors.New("fivepost: FileTokenStorage.Path is empty")
	}
	dir := filepath.Dir(f.Path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	return os.WriteFile(f.Path, []byte(token), 0o600)
}
