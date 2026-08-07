package financeexport

import (
	"context"
	"time"

	"github.com/go-kit/log"
	"github.com/icowan/cardbill/internal/repository/types"
)

type loggingRepository struct {
	Repository
	logger log.Logger
}

func NewLogging(logger log.Logger) func(Repository) Repository {
	return func(next Repository) Repository {
		return &loggingRepository{Repository: next, logger: log.With(logger, "repository", "financeexport")}
	}
}

func (l *loggingRepository) Create(ctx context.Context, accountID uint, input CreateInput, now time.Time) (task *types.FinanceExportTask, err error) {
	begin := time.Now()
	defer func() { l.log("Create", accountID, "", begin, err) }()
	return l.Repository.Create(ctx, accountID, input, now)
}

func (l *loggingRepository) Get(ctx context.Context, accountID uint, publicID string, now time.Time) (task *types.FinanceExportTask, err error) {
	begin := time.Now()
	defer func() { l.log("Get", accountID, publicID, begin, err) }()
	return l.Repository.Get(ctx, accountID, publicID, now)
}

func (l *loggingRepository) GetByID(ctx context.Context, publicID string, now time.Time) (task *types.FinanceExportTask, err error) {
	begin := time.Now()
	defer func() { l.log("GetByID", 0, publicID, begin, err) }()
	return l.Repository.GetByID(ctx, publicID, now)
}

func (l *loggingRepository) ListPreparing(ctx context.Context, now time.Time, limit int) (tasks []types.FinanceExportTask, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "ListPreparing", "limit", limit, "count", len(tasks), "took", time.Since(begin), "err", err)
	}()
	return l.Repository.ListPreparing(ctx, now, limit)
}

func (l *loggingRepository) ListPreparingPage(ctx context.Context, now time.Time, cursor PreparingCursor, limit int) (tasks []types.FinanceExportTask, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "ListPreparingPage", "limit", limit, "count", len(tasks), "took", time.Since(begin), "err", err)
	}()
	return l.Repository.ListPreparingPage(ctx, now, cursor, limit)
}

func (l *loggingRepository) ListExpired(ctx context.Context, now time.Time, limit int) (tasks []types.FinanceExportTask, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "ListExpired", "limit", limit, "count", len(tasks), "took", time.Since(begin), "err", err)
	}()
	return l.Repository.ListExpired(ctx, now, limit)
}

func (l *loggingRepository) MarkReady(ctx context.Context, publicID, objectKey string, readyAt time.Time) (err error) {
	begin := time.Now()
	defer func() { l.log("MarkReady", 0, publicID, begin, err) }()
	return l.Repository.MarkReady(ctx, publicID, objectKey, readyAt)
}

func (l *loggingRepository) MarkFailed(ctx context.Context, publicID, message string, failedAt time.Time) (err error) {
	begin := time.Now()
	defer func() { l.log("MarkFailed", 0, publicID, begin, err) }()
	return l.Repository.MarkFailed(ctx, publicID, message, failedAt)
}

func (l *loggingRepository) MarkExpired(ctx context.Context, publicID string, expiredAt time.Time) (err error) {
	begin := time.Now()
	defer func() { l.log("MarkExpired", 0, publicID, begin, err) }()
	return l.Repository.MarkExpired(ctx, publicID, expiredAt)
}

func (l *loggingRepository) GenerateDownloadToken(ctx context.Context, accountID uint, publicID string, now time.Time) (token string, err error) {
	begin := time.Now()
	defer func() { l.log("GenerateDownloadToken", accountID, publicID, begin, err) }()
	return l.Repository.GenerateDownloadToken(ctx, accountID, publicID, now)
}

func (l *loggingRepository) ConsumeDownloadToken(ctx context.Context, accountID uint, publicID, tokenHash string, now time.Time) (task *types.FinanceExportTask, err error) {
	begin := time.Now()
	defer func() { l.log("ConsumeDownloadToken", accountID, publicID, begin, err) }()
	return l.Repository.ConsumeDownloadToken(ctx, accountID, publicID, tokenHash, now)
}

func (l *loggingRepository) BuildProfile(ctx context.Context, accountID uint) (snapshot *Snapshot, err error) {
	begin := time.Now()
	defer func() { l.log("BuildProfile", accountID, "", begin, err) }()
	return l.Repository.BuildProfile(ctx, accountID)
}

func (l *loggingRepository) BuildBook(ctx context.Context, accountID uint, bookPublicID string) (snapshot *Snapshot, err error) {
	begin := time.Now()
	defer func() { l.log("BuildBook", accountID, bookPublicID, begin, err) }()
	return l.Repository.BuildBook(ctx, accountID, bookPublicID)
}

func (l *loggingRepository) BuildBookByID(ctx context.Context, accountID, bookID uint) (snapshot *Snapshot, err error) {
	begin := time.Now()
	defer func() { l.log("BuildBookByID", accountID, "", begin, err) }()
	return l.Repository.BuildBookByID(ctx, accountID, bookID)
}

func (l *loggingRepository) log(method string, accountID uint, publicID string, begin time.Time, err error) {
	_ = l.logger.Log("method", method, "accountId", accountID, "exportId", publicID, "took", time.Since(begin), "err", err)
}
