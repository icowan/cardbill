package financeexportstorage

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/icowan/cardbill/internal/pkg/financeexport"
	"github.com/icowan/cardbill/internal/services/financeexportworker"
)

var _ financeexport.ArchiveStorage = (*Local)(nil)
var _ financeexportworker.ExportStorage = (*Local)(nil)

func TestLocalPutOpenDeleteUsesPrivateAtomicFiles(t *testing.T) {
	root := filepath.Join(t.TempDir(), "export-archives")
	storage, err := NewLocal(root)
	require.NoError(t, err)
	key := "exports/export-1.zip"

	require.NoError(t, storage.Put(context.Background(), key, []byte("first archive")))
	require.NoError(t, storage.Put(context.Background(), key, []byte("replacement archive")))
	reader, err := storage.Open(context.Background(), key)
	require.NoError(t, err)
	content, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.NoError(t, reader.Close())
	require.Equal(t, "replacement archive", string(content))

	rootInfo, err := os.Stat(root)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o700), rootInfo.Mode().Perm())
	directoryInfo, err := os.Stat(filepath.Join(root, "exports"))
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o700), directoryInfo.Mode().Perm())
	fileInfo, err := os.Stat(filepath.Join(root, "exports", "export-1.zip"))
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), fileInfo.Mode().Perm())
	entries, err := os.ReadDir(filepath.Join(root, "exports"))
	require.NoError(t, err)
	require.Len(t, entries, 1)
	require.Equal(t, "export-1.zip", entries[0].Name())

	require.NoError(t, storage.Delete(context.Background(), key))
	require.NoError(t, storage.Delete(context.Background(), key))
	_, err = storage.Open(context.Background(), key)
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestLocalRejectsTraversalAndSymlinks(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "root")
	outside := filepath.Join(base, "outside")
	require.NoError(t, os.MkdirAll(outside, 0o700))
	storage, err := NewLocal(root)
	require.NoError(t, err)

	for _, key := range []string{"", "../outside.zip", "/absolute.zip", "exports/../escape.zip", `exports\escape.zip`} {
		require.ErrorIs(t, storage.Put(context.Background(), key, []byte("archive")), ErrInvalidObjectKey)
	}

	require.NoError(t, os.Symlink(outside, filepath.Join(root, "linked")))
	require.ErrorIs(t, storage.Put(context.Background(), "linked/archive.zip", []byte("archive")), ErrInvalidObjectKey)

	require.NoError(t, os.MkdirAll(filepath.Join(root, "exports"), 0o700))
	outsideFile := filepath.Join(outside, "outside.zip")
	require.NoError(t, os.WriteFile(outsideFile, []byte("outside"), 0o600))
	require.NoError(t, os.Symlink(outsideFile, filepath.Join(root, "exports", "linked.zip")))
	_, err = storage.Open(context.Background(), "exports/linked.zip")
	require.ErrorIs(t, err, ErrInvalidObjectKey)
	require.ErrorIs(t, storage.Delete(context.Background(), "exports/linked.zip"), ErrInvalidObjectKey)
	require.ErrorIs(t, storage.Put(context.Background(), "exports/linked.zip", []byte("replacement")), ErrInvalidObjectKey)
	content, err := os.ReadFile(outsideFile)
	require.NoError(t, err)
	require.Equal(t, "outside", string(content))
}

func TestNewLocalRejectsSymlinkRootWithoutChangingTarget(t *testing.T) {
	base := t.TempDir()
	target := filepath.Join(base, "target")
	require.NoError(t, os.Mkdir(target, 0o755))
	root := filepath.Join(base, "root-link")
	require.NoError(t, os.Symlink(target, root))

	_, err := NewLocal(root)
	require.ErrorContains(t, err, "real directory")
	info, err := os.Stat(target)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o755), info.Mode().Perm())
}

func TestLocalHonorsCanceledContext(t *testing.T) {
	storage, err := NewLocal(filepath.Join(t.TempDir(), "root"))
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	require.ErrorIs(t, storage.Put(ctx, "exports/archive.zip", []byte("archive")), context.Canceled)
	_, err = storage.Open(ctx, "exports/archive.zip")
	require.ErrorIs(t, err, context.Canceled)
	require.True(t, errors.Is(storage.Delete(ctx, "exports/archive.zip"), context.Canceled))
}
