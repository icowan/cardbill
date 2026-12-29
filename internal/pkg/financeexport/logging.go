package financeexport

import (
	"context"
	"time"

	"github.com/go-kit/log"
)

type loggingService struct {
	Service
	logger log.Logger
}

func NewLogging(logger log.Logger) func(Service) Service {
	return func(next Service) Service {
		return &loggingService{Service: next, logger: log.With(logger, "service", "financeexport")}
	}
}

func (l *loggingService) Create(ctx context.Context, accountID uint, req CreateRequest) (result *CreateResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "Create", "accountId", accountID, "scope", req.Scope, "took", time.Since(begin), "err", err)
	}()
	return l.Service.Create(ctx, accountID, req)
}

func (l *loggingService) Get(ctx context.Context, accountID uint, exportID string) (result *StatusResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "Get", "accountId", accountID, "exportId", exportID, "took", time.Since(begin), "err", err)
	}()
	return l.Service.Get(ctx, accountID, exportID)
}

func (l *loggingService) GenerateDownloadToken(ctx context.Context, accountID uint, exportID string) (result *DownloadTokenResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "GenerateDownloadToken", "accountId", accountID, "exportId", exportID, "took", time.Since(begin), "err", err)
	}()
	return l.Service.GenerateDownloadToken(ctx, accountID, exportID)
}

func (l *loggingService) Download(ctx context.Context, accountID uint, exportID, token string) (result *DownloadArchive, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "Download", "accountId", accountID, "exportId", exportID, "took", time.Since(begin), "err", err)
	}()
	return l.Service.Download(ctx, accountID, exportID, token)
}
