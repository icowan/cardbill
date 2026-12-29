package financeprivacy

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
		return &loggingRepository{Repository: next, logger: log.With(logger, "repository", "financeprivacy")}
	}
}

func (l *loggingRepository) Get(ctx context.Context, accountID uint) (result *types.FinancePrivacyPreference, err error) {
	begin := time.Now()
	defer func() { l.log("Get", accountID, begin, err) }()
	return l.Repository.Get(ctx, accountID)
}

func (l *loggingRepository) Upsert(ctx context.Context, accountID uint, originalImageRetention string, analyticsConsent bool) (result *types.FinancePrivacyPreference, err error) {
	begin := time.Now()
	defer func() { l.log("Upsert", accountID, begin, err) }()
	return l.Repository.Upsert(ctx, accountID, originalImageRetention, analyticsConsent)
}

func (l *loggingRepository) log(method string, accountID uint, begin time.Time, err error) {
	_ = l.logger.Log("method", method, "accountId", accountID, "took", time.Since(begin), "err", err)
}
