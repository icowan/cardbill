package financeexportstorage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

var ErrInvalidObjectKey = errors.New("invalid export object key")

type Local struct {
	root string
}

func NewLocal(root string) (*Local, error) {
	if root == "" {
		return nil, errors.New("export storage root is required")
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve export storage root: %w", err)
	}
	info, err := os.Lstat(absolute)
	if errors.Is(err, os.ErrNotExist) {
		if err := os.MkdirAll(absolute, 0o700); err != nil {
			return nil, fmt.Errorf("create export storage root: %w", err)
		}
	} else if err != nil {
		return nil, fmt.Errorf("inspect export storage root: %w", err)
	} else if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return nil, errors.New("export storage root must be a real directory")
	}
	if err := os.Chmod(absolute, 0o700); err != nil {
		return nil, fmt.Errorf("secure export storage root: %w", err)
	}
	storage := &Local{root: absolute}
	if err := storage.checkRoot(); err != nil {
		return nil, err
	}
	return storage, nil
}

func New(root string) (*Local, error) {
	return NewLocal(root)
}

func (s *Local) Put(ctx context.Context, objectKey string, content []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	target, err := s.objectPath(objectKey, true)
	if err != nil {
		return err
	}
	if info, statErr := os.Lstat(target); statErr == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return ErrInvalidObjectKey
		}
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return statErr
	}

	temporary, err := os.CreateTemp(filepath.Dir(target), ".export-*.tmp")
	if err != nil {
		return fmt.Errorf("create export archive temporary file: %w", err)
	}
	temporaryName := temporary.Name()
	committed := false
	defer func() {
		_ = temporary.Close()
		if !committed {
			_ = os.Remove(temporaryName)
		}
	}()
	if err := temporary.Chmod(0o600); err != nil {
		return fmt.Errorf("secure export archive temporary file: %w", err)
	}
	if _, err := io.Copy(temporary, bytes.NewReader(content)); err != nil {
		return fmt.Errorf("write export archive: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		return fmt.Errorf("sync export archive: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close export archive: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Rename(temporaryName, target); err != nil {
		return fmt.Errorf("commit export archive: %w", err)
	}
	committed = true
	if err := syncDirectory(filepath.Dir(target)); err != nil {
		return fmt.Errorf("sync export archive directory: %w", err)
	}
	return nil
}

func (s *Local) Open(ctx context.Context, objectKey string) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	target, err := s.objectPath(objectKey, false)
	if err != nil {
		return nil, err
	}
	before, err := os.Lstat(target)
	if err != nil {
		return nil, err
	}
	if before.Mode()&os.ModeSymlink != 0 || !before.Mode().IsRegular() {
		return nil, ErrInvalidObjectKey
	}
	file, err := os.Open(target)
	if err != nil {
		return nil, err
	}
	after, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	if !after.Mode().IsRegular() || !os.SameFile(before, after) {
		_ = file.Close()
		return nil, ErrInvalidObjectKey
	}
	if err := ctx.Err(); err != nil {
		_ = file.Close()
		return nil, err
	}
	return file, nil
}

func (s *Local) Delete(ctx context.Context, objectKey string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	target, err := s.objectPath(objectKey, false)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	info, err := os.Lstat(target)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return ErrInvalidObjectKey
	}
	if err := os.Remove(target); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	return syncDirectory(filepath.Dir(target))
}

func (s *Local) objectPath(objectKey string, createParents bool) (string, error) {
	if err := validateObjectKey(objectKey); err != nil {
		return "", err
	}
	if err := s.checkRoot(); err != nil {
		return "", err
	}
	target := filepath.Join(s.root, filepath.FromSlash(objectKey))
	relative, err := filepath.Rel(s.root, target)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", ErrInvalidObjectKey
	}
	parent := filepath.Dir(target)
	relativeParent, err := filepath.Rel(s.root, parent)
	if err != nil {
		return "", ErrInvalidObjectKey
	}
	current := s.root
	if relativeParent != "." {
		for _, segment := range strings.Split(filepath.ToSlash(relativeParent), "/") {
			current = filepath.Join(current, segment)
			info, statErr := os.Lstat(current)
			if errors.Is(statErr, os.ErrNotExist) && createParents {
				if err := os.Mkdir(current, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
					return "", err
				}
				info, statErr = os.Lstat(current)
			}
			if statErr != nil {
				return "", statErr
			}
			if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
				return "", ErrInvalidObjectKey
			}
			if createParents {
				if err := os.Chmod(current, 0o700); err != nil {
					return "", err
				}
			}
		}
	}
	return target, nil
}

func (s *Local) checkRoot() error {
	info, err := os.Lstat(s.root)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return errors.New("export storage root must be a real directory")
	}
	return nil
}

func validateObjectKey(objectKey string) error {
	if objectKey == "" || strings.ContainsRune(objectKey, '\x00') || strings.Contains(objectKey, "\\") || path.IsAbs(objectKey) || filepath.IsAbs(objectKey) {
		return ErrInvalidObjectKey
	}
	cleaned := path.Clean(objectKey)
	if cleaned == "." || cleaned != objectKey {
		return ErrInvalidObjectKey
	}
	return nil
}

func syncDirectory(directory string) error {
	file, err := os.Open(directory)
	if err != nil {
		return err
	}
	defer file.Close()
	return file.Sync()
}
