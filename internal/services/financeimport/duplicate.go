package financeimport

import (
	"context"

	financeimportrepo "github.com/icowan/cardbill/internal/repository/financeimport"
)

type repositoryDuplicateChecker struct {
	repository financeimportrepo.Repository
}

// NewRepositoryDuplicateChecker adapts the bounded transaction query to the
// import service contract. The application should inject this in production.
func NewRepositoryDuplicateChecker(repository financeimportrepo.Repository) DuplicateChecker {
	if repository == nil {
		return nil
	}
	return repositoryDuplicateChecker{repository: repository}
}

func (c repositoryDuplicateChecker) Check(ctx context.Context, request DuplicateRequest) (string, error) {
	return c.repository.FindDuplicate(ctx, financeimportrepo.DuplicateRequest{
		AccountID:   request.AccountID,
		BookID:      request.BookID,
		AmountFen:   request.AmountFen,
		OccurredAt:  request.OccurredAt,
		Description: request.Description,
	})
}
