package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"github.com/icowan/cardbill/internal/pkg/financeledger"
	recurringrepository "github.com/icowan/cardbill/internal/repository/financerecurring"
)

type recurringCategoryMatcher struct {
	repository recurringrepository.Repository
}

func (m recurringCategoryMatcher) MatchCategory(ctx context.Context, accountID uint, bookPublicID, merchant string) (string, error) {
	match, err := m.repository.MatchMerchantCategory(ctx, accountID, bookPublicID, merchant)
	if err != nil || match == nil {
		return "", err
	}
	return match.CategoryID, nil
}

type recurringLedgerWriter struct {
	ledger financeledger.Service
}

func (w recurringLedgerWriter) Write(ctx context.Context, accountID uint, request recurringrepository.LedgerWriteRequest) (recurringrepository.LedgerWriteResult, error) {
	payload := financeledger.TransactionRequest{
		Merchant:        request.Merchant,
		Kind:            request.Kind,
		AmountFen:       request.AmountFen,
		SourceAccountID: request.AccountID,
		CategoryID:      request.CategoryID,
		OccurredAt:      request.OccurredAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return recurringrepository.LedgerWriteResult{}, err
	}
	hash := sha256.Sum256(encoded)
	transaction, err := w.ledger.CreateTransaction(ctx, accountID, request.BookID, request.IdempotencyKey, hex.EncodeToString(hash[:]), payload)
	if err != nil {
		return recurringrepository.LedgerWriteResult{}, err
	}
	return recurringrepository.LedgerWriteResult{TransactionPublicID: transaction.ID}, nil
}
