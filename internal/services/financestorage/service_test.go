package financestorage

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLocalStorageWritesAndIsolatesObjects(t *testing.T) {
	root := t.TempDir()
	service, err := NewLocal(root)
	require.NoError(t, err)

	png := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 1, 2, 3}
	first, err := service.Write(context.Background(), 7, 9, "image/png", bytes.NewReader(png))
	require.NoError(t, err)
	second, err := service.Write(context.Background(), 7, 9, "image/png", bytes.NewReader(png))
	require.NoError(t, err)
	require.NotEqual(t, first.Key, second.Key)
	require.Len(t, first.Key, 64)
	require.Equal(t, int64(len(png)), first.Size)

	file, err := service.Open(context.Background(), 7, 9, first.Key)
	require.NoError(t, err)
	content, err := io.ReadAll(file)
	require.NoError(t, err)
	require.NoError(t, file.Close())
	require.Equal(t, png, content)

	_, err = service.Open(context.Background(), 8, 9, first.Key)
	require.ErrorIs(t, err, ErrObjectNotFound)
	require.ErrorIs(t, service.Delete(context.Background(), 8, 9, first.Key), ErrObjectNotFound)
	require.NoError(t, service.Delete(context.Background(), 7, 9, first.Key))
	require.ErrorIs(t, service.Delete(context.Background(), 7, 9, first.Key), ErrObjectNotFound)

	_, err = os.Stat(filepath.Join(root, "account", "7", "book", "9", second.Key))
	require.NoError(t, err)
}

func TestLocalStorageRejectsPathTraversalAndInvalidInputs(t *testing.T) {
	service, err := NewLocal(t.TempDir())
	require.NoError(t, err)

	_, err = service.Open(context.Background(), 1, 1, "../outside")
	require.ErrorIs(t, err, ErrInvalidStorageKey)
	require.ErrorIs(t, service.Delete(context.Background(), 1, 1, "../../outside"), ErrInvalidStorageKey)
	_, err = service.Open(context.Background(), 0, 1, "")
	require.ErrorIs(t, err, ErrInvalidNamespace)

	_, err = service.Write(context.Background(), 1, 1, "application/octet-stream", bytes.NewReader([]byte("data")))
	require.ErrorIs(t, err, ErrUnsupportedMIME)
	_, err = service.Write(context.Background(), 1, 1, "image/png", bytes.NewReader([]byte("not a PNG")))
	require.ErrorIs(t, err, ErrContentTypeMismatch)

	tooLarge := bytes.NewReader(make([]byte, MaxObjectSize+1))
	_, err = service.Write(context.Background(), 1, 1, "text/csv", tooLarge)
	require.ErrorIs(t, err, ErrObjectTooLarge)
}

func TestLocalStorageValidatesSupportedFormats(t *testing.T) {
	service, err := NewLocal(t.TempDir())
	require.NoError(t, err)

	tests := []struct {
		name string
		mime string
		data []byte
	}{
		{name: "png", mime: "image/png; charset=binary", data: []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}},
		{name: "jpeg", mime: "image/jpeg", data: []byte{0xff, 0xd8, 0xff, 0xd9}},
		{name: "pdf", mime: "application/pdf", data: []byte("%PDF-1.7\n")},
		{name: "plain text", mime: "text/plain", data: []byte("支付宝消费通知：星巴克 32.50 元")},
		{name: "csv", mime: "text/csv", data: []byte("merchant,amount\nshop,12\n")},
		{name: "xlsx", mime: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data: xlsxFixture(t)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			object, err := service.Write(context.Background(), 2, 3, test.mime, bytes.NewReader(test.data))
			require.NoError(t, err)
			require.Equal(t, int64(len(test.data)), object.Size)
			require.NotEmpty(t, object.SHA256)
		})
	}
}

func TestLocalStorageHonorsContextCancellation(t *testing.T) {
	service, err := NewLocal(t.TempDir())
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = service.Write(ctx, 1, 1, "text/csv", bytes.NewReader([]byte("a,b\n1,2\n")))
	require.ErrorIs(t, err, context.Canceled)
	_, err = service.Open(ctx, 1, 1, "0000000000000000000000000000000000000000000000000000000000000000")
	require.ErrorIs(t, err, context.Canceled)
}

func xlsxFixture(t *testing.T) []byte {
	t.Helper()
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	for name, content := range map[string]string{
		"[Content_Types].xml": "<Types xmlns=\"http://schemas.openxmlformats.org/package/2006/content-types\"/>",
		"xl/workbook.xml":     "<workbook xmlns=\"http://schemas.openxmlformats.org/spreadsheetml/2006/main\"/>",
	} {
		entry, err := archive.Create(name)
		require.NoError(t, err)
		_, err = entry.Write([]byte(content))
		require.NoError(t, err)
	}
	require.NoError(t, archive.Close())
	return buffer.Bytes()
}
