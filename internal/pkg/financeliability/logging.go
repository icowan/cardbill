package financeliability

import (
	"context"
	"github.com/go-kit/log"
	"time"
)

type loggingService struct {
	Service
	logger log.Logger
}

func NewLogging(l log.Logger) func(Service) Service {
	return func(n Service) Service {
		return &loggingService{Service: n, logger: log.With(l, "service", "financeliability")}
	}
}
func (l *loggingService) ListStatements(c context.Context, id uint, b string) (v []StatementResponse, e error) {
	start := time.Now()
	defer func() {
		_ = l.logger.Log("method", "ListStatements", "accountId", id, "bookId", b, "took", time.Since(start), "err", e)
	}()
	return l.Service.ListStatements(c, id, b)
}

func (l *loggingService) ListLiabilities(c context.Context, id uint, b string) (v []LiabilityResponse, e error) {
	start := time.Now()
	defer func() {
		_ = l.logger.Log("method", "ListLiabilities", "accountId", id, "bookId", b, "took", time.Since(start), "err", e)
	}()
	return l.Service.ListLiabilities(c, id, b)
}

func (l *loggingService) CreateLiability(c context.Context, id uint, b string, r LiabilityRequest) (v *LiabilityResponse, e error) {
	start := time.Now()
	defer func() {
		_ = l.logger.Log("method", "CreateLiability", "accountId", id, "bookId", b, "took", time.Since(start), "err", e)
	}()
	return l.Service.CreateLiability(c, id, b, r)
}

func (l *loggingService) UpdateLiability(c context.Context, id uint, b, liabilityID string, r LiabilityPatchRequest) (v *LiabilityResponse, e error) {
	start := time.Now()
	defer func() {
		_ = l.logger.Log("method", "UpdateLiability", "accountId", id, "bookId", b, "liabilityPublicId", liabilityID, "took", time.Since(start), "err", e)
	}()
	return l.Service.UpdateLiability(c, id, b, liabilityID, r)
}

func (l *loggingService) DeleteLiability(c context.Context, id uint, b, liabilityID string) (e error) {
	start := time.Now()
	defer func() {
		_ = l.logger.Log("method", "DeleteLiability", "accountId", id, "bookId", b, "liabilityPublicId", liabilityID, "took", time.Since(start), "err", e)
	}()
	return l.Service.DeleteLiability(c, id, b, liabilityID)
}

func (l *loggingService) SaveStatement(c context.Context, id uint, b string, r StatementRequest) (v *StatementResponse, e error) {
	start := time.Now()
	defer func() {
		_ = l.logger.Log("method", "SaveStatement", "accountId", id, "bookId", b, "took", time.Since(start), "err", e)
	}()
	return l.Service.SaveStatement(c, id, b, r)
}

func (l *loggingService) RecordRepayment(c context.Context, id uint, b, statementID string, r RepaymentRequest) (v *StatementResponse, e error) {
	start := time.Now()
	defer func() {
		_ = l.logger.Log("method", "RecordRepayment", "accountId", id, "bookId", b, "statementPublicId", statementID, "took", time.Since(start), "err", e)
	}()
	return l.Service.RecordRepayment(c, id, b, statementID, r)
}
