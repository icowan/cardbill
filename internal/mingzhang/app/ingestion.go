package app

import (
	"context"
	"errors"
	"time"

	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/pkg/financeledger"
	"github.com/icowan/cardbill/internal/pkg/financerecognition"
	"github.com/icowan/cardbill/internal/repository/financecore"
	"github.com/icowan/cardbill/internal/repository/financeingestion"
	financeprivacyrepository "github.com/icowan/cardbill/internal/repository/financeprivacy"
	financeimportservice "github.com/icowan/cardbill/internal/services/financeimport"
	financerecognitionservice "github.com/icowan/cardbill/internal/services/financerecognition"
)

type recognitionBookResolver struct {
	repository financecore.Repository
}

func (r recognitionBookResolver) ResolveBookID(ctx context.Context, accountID uint, bookPublicID string, write bool) (uint, error) {
	if write {
		resolved, resolveErr := r.repository.GetWritableBook(ctx, accountID, bookPublicID)
		if resolveErr != nil {
			return 0, resolveErr
		}
		return resolved.ID, nil
	}
	resolved, err := r.repository.GetAuthorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return 0, err
	}
	return resolved.ID, nil
}

func (r recognitionBookResolver) ResolveBookPublicID(ctx context.Context, accountID, bookID uint) (string, error) {
	books, err := r.repository.ListBooks(ctx, accountID)
	if err != nil {
		return "", err
	}
	for _, book := range books {
		if book.ID == bookID {
			return book.PublicID, nil
		}
	}
	return "", financeingestion.ErrForbidden
}

type recognitionLedgerWriter struct {
	ledger     financeledger.Service
	repository financecore.Repository
}

func (w recognitionLedgerWriter) ValidateTransactions(ctx context.Context, accountID uint, bookPublicID string, inputs []financerecognition.LedgerTransactionValidation, requireExisting bool) error {
	transactions := make([]financecore.RecognitionTransactionInput, len(inputs))
	for i, validation := range inputs {
		input := validation.Transaction
		transactions[i] = financecore.RecognitionTransactionInput{
			TransactionInput: financecore.TransactionInput{
				Merchant:             input.Merchant,
				Note:                 input.Note,
				Kind:                 input.Kind,
				AmountFen:            input.AmountFen,
				SourceAccountID:      input.SourceAccountID,
				DestinationAccountID: input.DestinationAccountID,
				CategoryID:           input.CategoryID,
				OccurredAt:           input.OccurredAt,
			},
			StatementPublicID: input.StatementID,
			IdempotencyKey:    validation.IdempotencyKey,
			BodyHash:          validation.BodyHash,
		}
	}
	return w.repository.ValidateRecognitionTransactions(ctx, accountID, bookPublicID, transactions, requireExisting)
}

func (w recognitionLedgerWriter) RecordStatementRepayment(ctx context.Context, accountID uint, bookPublicID, idempotencyKey, bodyHash string, input financerecognition.LedgerTransaction) (*financerecognition.LedgerTransactionResult, error) {
	transaction, err := w.repository.RecordRecognitionRepayment(ctx, accountID, bookPublicID, financecore.RecognitionRepaymentInput{
		StatementPublicID:    input.StatementID,
		SourceAccountID:      input.SourceAccountID,
		DestinationAccountID: input.DestinationAccountID,
		IdempotencyKey:       idempotencyKey,
		BodyHash:             bodyHash,
		Merchant:             input.Merchant,
		Note:                 input.Note,
		AmountFen:            input.AmountFen,
		OccurredAt:           input.OccurredAt,
	})
	if err != nil {
		return nil, err
	}
	return &financerecognition.LedgerTransactionResult{
		RepaymentLink: transaction.RepaymentLink, StatementID: transaction.StatementID,
		ID: transaction.ID, Merchant: transaction.Merchant, AmountFen: transaction.AmountFen, OccurredAt: transaction.OccurredAt, Status: transaction.Status}, nil
}

func (w recognitionLedgerWriter) CreateTransaction(ctx context.Context, accountID uint, bookPublicID, idempotencyKey, bodyHash string, input financerecognition.LedgerTransaction) (*financerecognition.LedgerTransactionResult, error) {
	transaction, err := w.ledger.CreateTransaction(ctx, accountID, bookPublicID, idempotencyKey, bodyHash, financeledger.TransactionRequest{
		Merchant:             input.Merchant,
		Note:                 input.Note,
		Kind:                 input.Kind,
		AmountFen:            input.AmountFen,
		SourceAccountID:      input.SourceAccountID,
		DestinationAccountID: input.DestinationAccountID,
		CategoryID:           input.CategoryID,
		OccurredAt:           input.OccurredAt.UTC().Format(time.RFC3339),
	})
	if err != nil {
		return nil, err
	}
	return &financerecognition.LedgerTransactionResult{
		RepaymentLink: transaction.RepaymentLink, StatementID: transaction.StatementID,

		ID:         transaction.ID,
		Merchant:   transaction.Merchant,
		AmountFen:  transaction.AmountFen,
		OccurredAt: input.OccurredAt.UTC(),
		Status:     transaction.Status,
	}, nil
}

type recognitionRetentionResolver struct {
	repository financeprivacyrepository.Repository
}

func (r recognitionRetentionResolver) ResolveOriginalImageRetention(ctx context.Context, accountID uint) (financerecognitionservice.RetentionPreference, error) {
	preference, err := r.repository.Get(ctx, accountID)
	if err != nil {
		return "", err
	}
	retention := financerecognitionservice.RetentionPreference(preference.OriginalImageRetention)
	if !retention.Valid() {
		return "", encode.NewFinanceError(encode.FinanceInternal, "隐私偏好无效")
	}
	return retention, nil
}

type importRecognitionParser struct {
	provider financerecognitionservice.Provider
}

func (p importRecognitionParser) Parse(ctx context.Context, input financeimportservice.RecognitionInput) (*financeimportservice.ParseResult, error) {
	if p.provider == nil {
		return nil, financeimportservice.ErrFeatureUnavailable
	}
	result, err := p.provider.Recognize(ctx, financerecognitionservice.Input{MIMEType: input.MIMEType, Data: input.Data})
	if err != nil {
		var providerErr *financerecognitionservice.ProviderError
		if errors.As(err, &providerErr) && !providerErr.Retryable {
			return nil, financeimportservice.ErrUnsupportedFormat
		}
		return nil, err
	}
	if result == nil {
		return nil, financeimportservice.ErrUnsupportedFormat
	}
	rows := make([]financeimportservice.ParsedRow, 0, len(result.Candidates))
	errorsFound := make([]financeimportservice.RowError, 0)
	for i, candidate := range result.Candidates {
		if candidate.Kind != financeimportservice.KindExpense && candidate.Kind != financeimportservice.KindIncome {
			errorsFound = append(errorsFound, financeimportservice.RowError{Row: i + 1, Field: "kind", Code: "unsupported_kind", Message: "账单导入仅支持支出和收入"})
			continue
		}
		rows = append(rows, financeimportservice.ParsedRow{
			RowNumber:   i + 1,
			Source:      financeimportservice.SourceGeneric,
			Merchant:    candidate.Merchant,
			Description: candidate.Note,
			AmountFen:   candidate.AmountFen,
			Kind:        candidate.Kind,
			OccurredAt:  candidate.OccurredAt,
			Currency:    input.Book.Currency,
		})
	}
	return &financeimportservice.ParseResult{
		Rows:           rows,
		Errors:         errorsFound,
		TotalRows:      len(result.Candidates),
		DetectedSource: financeimportservice.SourceGeneric,
	}, nil
}
