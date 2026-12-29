package financestorage

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

const MaxObjectSize int64 = 10 * 1024 * 1024

var (
	ErrInvalidNamespace    = errors.New("invalid storage namespace")
	ErrInvalidStorageKey   = errors.New("invalid storage key")
	ErrInvalidContent      = errors.New("invalid stored content")
	ErrUnsupportedMIME     = errors.New("unsupported declared MIME type")
	ErrContentTypeMismatch = errors.New("declared MIME type does not match content")
	ErrObjectTooLarge      = errors.New("stored object exceeds size limit")
	ErrObjectNotFound      = errors.New("stored object not found")
)

type Object struct {
	Key      string
	Size     int64
	SHA256   string
	MIMEType string
}

type Service interface {
	Write(ctx context.Context, accountID, bookID uint, declaredMIME string, src io.Reader) (*Object, error)
	Open(ctx context.Context, accountID, bookID uint, storageKey string) (io.ReadCloser, error)
	Delete(ctx context.Context, accountID, bookID uint, storageKey string) error
}

type localStorage struct {
	root string
}

func NewLocal(root string) (Service, error) {
	root = strings.TrimSpace(root)
	if root == "" {
		return nil, fmt.Errorf("storage root is empty")
	}
	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve storage root: %w", err)
	}
	if err := os.MkdirAll(absoluteRoot, 0o700); err != nil {
		return nil, fmt.Errorf("create storage root: %w", err)
	}
	return &localStorage{root: filepath.Clean(absoluteRoot)}, nil
}

func (s *localStorage) Write(ctx context.Context, accountID, bookID uint, declaredMIME string, src io.Reader) (_ *Object, err error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	namespace, err := s.namespace(accountID, bookID)
	if err != nil {
		return nil, err
	}
	mimeType, err := parseDeclaredMIME(declaredMIME)
	if err != nil {
		return nil, err
	}
	if src == nil {
		return nil, fmt.Errorf("source is nil")
	}
	if err := os.MkdirAll(namespace, 0o700); err != nil {
		return nil, fmt.Errorf("create storage namespace: %w", err)
	}

	temporary, err := os.CreateTemp(namespace, ".upload-*")
	if err != nil {
		return nil, fmt.Errorf("create temporary object: %w", err)
	}
	temporaryName := temporary.Name()
	defer func() {
		_ = os.Remove(temporaryName)
	}()

	hasher := sha256.New()
	size, err := io.Copy(io.MultiWriter(temporary, hasher), io.LimitReader(src, MaxObjectSize+1))
	if err != nil {
		_ = temporary.Close()
		return nil, fmt.Errorf("write temporary object: %w", err)
	}
	if size > MaxObjectSize {
		_ = temporary.Close()
		return nil, ErrObjectTooLarge
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return nil, fmt.Errorf("sync temporary object: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return nil, fmt.Errorf("close temporary object: %w", err)
	}
	if err := validateContent(temporaryName, mimeType, size); err != nil {
		return nil, err
	}

	key, err := newStorageKey()
	if err != nil {
		return nil, fmt.Errorf("generate storage key: %w", err)
	}
	target, err := s.objectPath(accountID, bookID, key)
	if err != nil {
		return nil, err
	}
	if err := os.Rename(temporaryName, target); err != nil {
		return nil, fmt.Errorf("commit stored object: %w", err)
	}
	return &Object{Key: key, Size: size, SHA256: hex.EncodeToString(hasher.Sum(nil)), MIMEType: mimeType}, nil
}

func (s *localStorage) Open(ctx context.Context, accountID, bookID uint, storageKey string) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	path, err := s.objectPath(accountID, bookID, storageKey)
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrObjectNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("stat stored object: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: object is not a regular file", ErrInvalidContent)
	}
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrObjectNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("open stored object: %w", err)
	}
	return file, nil
}

func (s *localStorage) Delete(ctx context.Context, accountID, bookID uint, storageKey string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	path, err := s.objectPath(accountID, bookID, storageKey)
	if err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return ErrObjectNotFound
	}
	if err != nil {
		return fmt.Errorf("stat stored object: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return fmt.Errorf("%w: object is not a regular file", ErrInvalidContent)
	}
	if err := os.Remove(path); errors.Is(err, os.ErrNotExist) {
		return ErrObjectNotFound
	} else if err != nil {
		return fmt.Errorf("delete stored object: %w", err)
	}
	return nil
}

func (s *localStorage) namespace(accountID, bookID uint) (string, error) {
	if accountID == 0 || bookID == 0 {
		return "", ErrInvalidNamespace
	}
	path := filepath.Join(s.root, "account", strconv.FormatUint(uint64(accountID), 10), "book", strconv.FormatUint(uint64(bookID), 10))
	if !isWithin(s.root, path) {
		return "", ErrInvalidNamespace
	}
	return path, nil
}

func (s *localStorage) objectPath(accountID, bookID uint, storageKey string) (string, error) {
	namespace, err := s.namespace(accountID, bookID)
	if err != nil {
		return "", err
	}
	if !validStorageKey(storageKey) {
		return "", ErrInvalidStorageKey
	}
	path := filepath.Join(namespace, storageKey)
	if !isWithin(namespace, path) {
		return "", ErrInvalidStorageKey
	}
	return path, nil
}

func isWithin(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	if err != nil || relative == ".." {
		return false
	}
	return !strings.HasPrefix(relative, ".."+string(os.PathSeparator)) && !filepath.IsAbs(relative)
}

func parseDeclaredMIME(declared string) (string, error) {
	mediaType, _, err := mime.ParseMediaType(strings.TrimSpace(declared))
	if err != nil || mediaType == "" {
		return "", fmt.Errorf("%w: %q", ErrUnsupportedMIME, declared)
	}
	mediaType = strings.ToLower(mediaType)
	switch mediaType {
	case "image/png", "image/jpeg", "application/pdf", "text/plain", "text/csv", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":
		return mediaType, nil
	default:
		return "", fmt.Errorf("%w: %s", ErrUnsupportedMIME, mediaType)
	}
}

func validateContent(path, mimeType string, size int64) error {
	if size <= 0 {
		return fmt.Errorf("%w: empty object", ErrInvalidContent)
	}
	switch mimeType {
	case "image/png":
		return validateMagic(path, []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a})
	case "image/jpeg":
		return validateMagic(path, []byte{0xff, 0xd8, 0xff})
	case "application/pdf":
		return validateMagic(path, []byte("%PDF-"))
	case "text/plain":
		return validatePlainText(path)
	case "text/csv":
		return validateCSV(path)
	case "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":
		return validateXLSX(path, size)
	default:
		return fmt.Errorf("%w: %s", ErrUnsupportedMIME, mimeType)
	}
}

func validatePlainText(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read plain text content: %w", err)
	}
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return fmt.Errorf("%w: plain text is not valid UTF-8 text", ErrContentTypeMismatch)
	}
	return nil
}

func validateMagic(path string, magic []byte) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("read stored content: %w", err)
	}
	defer file.Close()
	actual := make([]byte, len(magic))
	if _, err := io.ReadFull(file, actual); err != nil || !bytes.Equal(actual, magic) {
		return ErrContentTypeMismatch
	}
	return nil
}

func validateCSV(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read CSV content: %w", err)
	}
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return fmt.Errorf("%w: CSV is not valid UTF-8 text", ErrContentTypeMismatch)
	}
	reader := csv.NewReader(bytes.NewReader(data))
	reader.FieldsPerRecord = -1
	records := 0
	for {
		_, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("%w: invalid CSV record", ErrContentTypeMismatch)
		}
		records++
	}
	if records == 0 {
		return fmt.Errorf("%w: CSV has no records", ErrContentTypeMismatch)
	}
	return nil
}

func validateXLSX(path string, size int64) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("read XLSX content: %w", err)
	}
	defer file.Close()
	magic := make([]byte, 4)
	if _, err := io.ReadFull(file, magic); err != nil || !bytes.Equal(magic, []byte{'P', 'K', 0x03, 0x04}) {
		return ErrContentTypeMismatch
	}
	archive, err := zip.NewReader(file, size)
	if err != nil {
		return fmt.Errorf("%w: invalid XLSX archive", ErrContentTypeMismatch)
	}
	var contentTypes, workbook bool
	for _, entry := range archive.File {
		switch entry.Name {
		case "[Content_Types].xml":
			contentTypes = true
		case "xl/workbook.xml":
			workbook = true
		}
	}
	if !contentTypes || !workbook {
		return fmt.Errorf("%w: missing XLSX workbook parts", ErrContentTypeMismatch)
	}
	return nil
}

func newStorageKey() (string, error) {
	randomBytes := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, randomBytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(randomBytes), nil
}

func validStorageKey(key string) bool {
	if len(key) != 64 {
		return false
	}
	_, err := hex.DecodeString(key)
	return err == nil && key == strings.ToLower(key)
}
