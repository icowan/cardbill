package financeexport

import (
	"context"
	"errors"
	"io"
)

// Enqueuer transfers export processing to an application-owned asynchronous runner.
type Enqueuer interface {
	Enqueue(ctx context.Context, exportID string) error
}

type EnqueuerFunc func(ctx context.Context, exportID string) error

func (f EnqueuerFunc) Enqueue(ctx context.Context, exportID string) error {
	if f == nil {
		return errors.New("export enqueuer is not configured")
	}
	return f(ctx, exportID)
}

type ArchiveStorage interface {
	Open(ctx context.Context, objectKey string) (io.ReadCloser, error)
}

type CreationOption func(*service)

func WithEnqueuer(enqueuer Enqueuer) CreationOption {
	return func(s *service) { s.enqueuer = enqueuer }
}

func WithArchiveStorage(storage ArchiveStorage) CreationOption {
	return func(s *service) { s.storage = storage }
}
