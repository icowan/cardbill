package financerecurring

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/icowan/cardbill/internal/mingzhang/model"
	financeledger "github.com/icowan/cardbill/internal/pkg/financeledger"
	"github.com/icowan/cardbill/internal/repository/types"
	"github.com/stretchr/testify/require"
)

func TestWorkerLeaseConcurrencyGeneratesOnePendingOccurrence(t *testing.T) {
	f := newRecurringFixture(t, 6)
	ctx := context.Background()
	rule, err := f.repo.CreateRecurringRule(ctx, f.owner, f.book.PublicID, recurringRuleInput(f, "2024-01-31"))
	require.NoError(t, err)
	now := time.Date(2024, 1, 31, 2, 0, 0, 0, time.UTC)

	owners := []string{"worker-a", "worker-b"}
	results := make(chan workerResult, len(owners))
	var group sync.WaitGroup
	for _, owner := range owners {
		group.Add(1)
		go func(owner string) {
			defer group.Done()
			generated, runErr := generateDueOccurrences(ctx, f.repo, owner, now)
			results <- workerResult{generated: generated, err: runErr}
		}(owner)
	}
	group.Wait()
	close(results)

	totalGenerated := 0
	for result := range results {
		require.NoError(t, result.err)
		totalGenerated += result.generated
	}
	require.Equal(t, 1, totalGenerated)

	occurrences, err := f.repo.ListOccurrences(ctx, f.viewer, f.book.PublicID, OccurrenceFilter{})
	require.NoError(t, err)
	require.Len(t, occurrences, 1)
	require.Equal(t, "pending", occurrences[0].Status)
	require.Equal(t, int64(1), occurrences[0].Version)
	require.Equal(t, "expense", occurrences[0].Kind)
	require.Equal(t, "周期商户", occurrences[0].Merchant)
	require.EqualValues(t, 1200, occurrences[0].AmountFen)
	require.Equal(t, f.account.ID, occurrences[0].AccountID)
	require.Equal(t, f.expense.PublicID, occurrences[0].CategoryID)
	require.Equal(t, rule.ID+":"+occurrences[0].ScheduledAt.UTC().Format(time.RFC3339Nano), occurrences[0].IdempotencyKey)

	var transactionCount int64
	require.NoError(t, f.db.Gorm.Model(&model.FinanceTransaction{}).Where("book_id = ?", f.book.ID).Count(&transactionCount).Error)
	require.Zero(t, transactionCount)
	accounts, err := f.core.ListAccounts(ctx, f.owner, f.book.PublicID)
	require.NoError(t, err)
	require.Len(t, accounts, 1)
	require.EqualValues(t, 100000, accounts[0].BalanceFen)
}

func TestLeaseOwnershipAndExpiry(t *testing.T) {
	f := newRecurringFixture(t, 3)
	ctx := context.Background()
	_, err := f.repo.CreateRecurringRule(ctx, f.owner, f.book.PublicID, recurringRuleInput(f, "2024-01-31"))
	require.NoError(t, err)
	now := time.Date(2024, 1, 31, 2, 0, 0, 0, time.UTC)

	claimed, err := f.repo.LeaseDueRecurringRules(ctx, "owner-a", now, now.Add(time.Minute), 1)
	require.NoError(t, err)
	require.Len(t, claimed, 1)
	claimed, err = f.repo.LeaseDueRecurringRules(ctx, "owner-b", now, now.Add(time.Minute), 1)
	require.NoError(t, err)
	require.Empty(t, claimed)

	claimed, err = f.repo.LeaseDueRecurringRules(ctx, "owner-b", now.Add(2*time.Minute), now.Add(3*time.Minute), 1)
	require.NoError(t, err)
	require.Len(t, claimed, 1)
}

func TestConfirmRetriesStableLedgerIdempotencyAfterResponseLoss(t *testing.T) {
	f := newRecurringFixture(t, 1)
	ctx := context.Background()
	rule, err := f.repo.CreateRecurringRule(ctx, f.owner, f.book.PublicID, recurringRuleInput(f, "2024-01-31"))
	require.NoError(t, err)
	now := time.Date(2024, 1, 31, 2, 0, 0, 0, time.UTC)
	generated, err := generateDueOccurrences(ctx, f.repo, "worker", now)
	require.NoError(t, err)
	require.Equal(t, 1, generated)
	occurrences, err := f.repo.ListOccurrences(ctx, f.owner, f.book.PublicID, OccurrenceFilter{Status: "pending"})
	require.NoError(t, err)
	require.Len(t, occurrences, 1)

	writer := newRetryingLedgerWriter()
	writer.failFirst = true
	_, err = f.repo.ConfirmOccurrence(ctx, f.owner, f.book.PublicID, occurrences[0].ID, writer)
	require.ErrorIs(t, err, errLedgerResponseLost)
	pending, err := f.repo.GetOccurrence(ctx, f.owner, f.book.PublicID, occurrences[0].ID)
	require.NoError(t, err)
	require.Equal(t, OccurrenceStatusPending, pending.Status)
	require.Equal(t, int64(3), pending.Version)

	confirmed, err := f.repo.ConfirmOccurrence(ctx, f.owner, f.book.PublicID, occurrences[0].ID, writer)
	require.NoError(t, err)
	require.Equal(t, OccurrenceStatusConfirmed, confirmed.Status)
	require.Equal(t, int64(5), confirmed.Version)
	require.NotNil(t, confirmed.TransactionPublicID)
	require.Equal(t, "tx-1", *confirmed.TransactionPublicID)

	_, err = f.repo.ConfirmOccurrence(ctx, f.owner, f.book.PublicID, occurrences[0].ID, writer)
	require.NoError(t, err)
	require.Equal(t, 2, writer.callCount())
	require.Equal(t, 1, writer.durableWriteCount())
	require.Len(t, writer.requests(), 2)
	require.Equal(t, []uint{f.owner, f.owner}, writer.accountIDs())
	require.Equal(t, writer.requests()[0].IdempotencyKey, writer.requests()[1].IdempotencyKey)
	require.Equal(t, rule.ID+":"+occurrences[0].ScheduledAt.UTC().Format(time.RFC3339Nano), writer.requests()[0].IdempotencyKey)
}

func TestConfirmWithRealLedgerDoesNotDeadlockOnSingleSQLiteConnection(t *testing.T) {
	f := newRecurringFixture(t, 1)
	ctx := context.Background()
	_, err := f.repo.CreateRecurringRule(ctx, f.owner, f.book.PublicID, recurringRuleInput(f, "2024-01-31"))
	require.NoError(t, err)
	_, err = generateDueOccurrences(ctx, f.repo, "worker", time.Date(2024, 1, 31, 2, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	occurrences, err := f.repo.ListOccurrences(ctx, f.owner, f.book.PublicID, OccurrenceFilter{Status: "pending"})
	require.NoError(t, err)
	require.Len(t, occurrences, 1)

	writer := &financeLedgerWriter{ledger: financeledger.NewService(f.core)}
	confirmContext, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	type confirmResult struct {
		occurrence *Occurrence
		err        error
	}
	done := make(chan confirmResult, 1)
	go func() {
		confirmed, confirmErr := f.repo.ConfirmOccurrence(confirmContext, f.owner, f.book.PublicID, occurrences[0].ID, writer)
		done <- confirmResult{occurrence: confirmed, err: confirmErr}
	}()

	var first confirmResult
	select {
	case first = <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("confirm did not complete with one SQLite connection")
	}
	require.NoError(t, first.err)
	require.Equal(t, OccurrenceStatusConfirmed, first.occurrence.Status)
	require.NotNil(t, first.occurrence.TransactionPublicID)

	var transactionCount int64
	require.NoError(t, f.db.Gorm.Model(&model.FinanceTransaction{}).Where("book_id = ?", f.book.ID).Count(&transactionCount).Error)
	require.EqualValues(t, 1, transactionCount)
	accounts, err := f.core.ListAccounts(ctx, f.owner, f.book.PublicID)
	require.NoError(t, err)
	require.Len(t, accounts, 1)
	require.EqualValues(t, 98800, accounts[0].BalanceFen)

	repeated, err := f.repo.ConfirmOccurrence(ctx, f.owner, f.book.PublicID, occurrences[0].ID, writer)
	require.NoError(t, err)
	require.Equal(t, *first.occurrence.TransactionPublicID, *repeated.TransactionPublicID)
	require.Equal(t, 1, writer.calls)
	require.NoError(t, f.db.Gorm.Model(&model.FinanceTransaction{}).Where("book_id = ?", f.book.ID).Count(&transactionCount).Error)
	require.EqualValues(t, 1, transactionCount)
}

func TestConcurrentConfirmAndSkipKeepsLedgerLinked(t *testing.T) {
	f := newRecurringFixture(t, 1)
	ctx := context.Background()
	_, err := f.repo.CreateRecurringRule(ctx, f.owner, f.book.PublicID, recurringRuleInput(f, "2024-01-31"))
	require.NoError(t, err)
	_, err = generateDueOccurrences(ctx, f.repo, "worker", time.Date(2024, 1, 31, 2, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	occurrences, err := f.repo.ListOccurrences(ctx, f.owner, f.book.PublicID, OccurrenceFilter{Status: "pending"})
	require.NoError(t, err)
	require.Len(t, occurrences, 1)

	writer := newBlockingLedgerWriter(financeledger.NewService(f.core))
	defer writer.releaseWrite()
	type confirmResult struct {
		occurrence *Occurrence
		err        error
	}
	confirmDone := make(chan confirmResult, 1)
	go func() {
		confirmed, confirmErr := f.repo.ConfirmOccurrence(ctx, f.owner, f.book.PublicID, occurrences[0].ID, writer)
		confirmDone <- confirmResult{occurrence: confirmed, err: confirmErr}
	}()
	select {
	case <-writer.started:
	case <-time.After(time.Second):
		t.Fatal("ledger writer was not called")
	}
	confirming, err := f.repo.GetOccurrence(ctx, f.owner, f.book.PublicID, occurrences[0].ID)
	require.NoError(t, err)
	require.Equal(t, OccurrenceStatusConfirming, confirming.Status)
	second, err := f.repo.ConfirmOccurrence(ctx, f.editor, f.book.PublicID, occurrences[0].ID, writer)
	require.Error(t, err)
	require.Nil(t, second)
	require.Equal(t, 1, writer.calls)

	skipDone := make(chan struct {
		occurrence *Occurrence
		err        error
	}, 1)
	go func() {
		skipped, skipErr := f.repo.SkipOccurrence(ctx, f.editor, f.book.PublicID, occurrences[0].ID)
		skipDone <- struct {
			occurrence *Occurrence
			err        error
		}{occurrence: skipped, err: skipErr}
	}()
	var skipped struct {
		occurrence *Occurrence
		err        error
	}
	select {
	case skipped = <-skipDone:
	case <-time.After(time.Second):
		t.Fatal("skip did not complete while ledger write was outside the DB transaction")
	}
	require.Error(t, skipped.err)
	require.Nil(t, skipped.occurrence)
	writer.releaseWrite()

	confirmed := <-confirmDone
	require.NoError(t, confirmed.err)
	require.Equal(t, OccurrenceStatusConfirmed, confirmed.occurrence.Status)
	require.NotNil(t, confirmed.occurrence.TransactionPublicID)
	require.Equal(t, 1, writer.calls)

	var transactionCount int64
	require.NoError(t, f.db.Gorm.Model(&model.FinanceTransaction{}).Where("book_id = ?", f.book.ID).Count(&transactionCount).Error)
	require.EqualValues(t, 1, transactionCount)
	var transaction model.FinanceTransaction
	require.NoError(t, f.db.Gorm.Where("book_id = ?", f.book.ID).First(&transaction).Error)
	require.Equal(t, transaction.PublicID, *confirmed.occurrence.TransactionPublicID)
}

func TestConfirmRecoversPersistedConfirmingReservation(t *testing.T) {
	f := newRecurringFixture(t, 1)
	ctx := context.Background()
	_, err := f.repo.CreateRecurringRule(ctx, f.owner, f.book.PublicID, recurringRuleInput(f, "2024-01-31"))
	require.NoError(t, err)
	_, err = generateDueOccurrences(ctx, f.repo, "worker", time.Date(2024, 1, 31, 2, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	occurrences, err := f.repo.ListOccurrences(ctx, f.owner, f.book.PublicID, OccurrenceFilter{Status: OccurrenceStatusPending})
	require.NoError(t, err)
	require.Len(t, occurrences, 1)

	writer := newRetryingLedgerWriter()
	repo := f.repo.(*repository)
	reserved, err := repo.reserveConfirmCandidate(ctx, f.owner, f.book.PublicID, occurrences[0].ID, writer)
	require.NoError(t, err)
	require.Equal(t, OccurrenceStatusConfirming, reserved.occurrence.Status)
	stored, err := f.repo.GetOccurrence(ctx, f.owner, f.book.PublicID, occurrences[0].ID)
	require.NoError(t, err)
	require.Equal(t, OccurrenceStatusConfirming, stored.Status)
	require.Equal(t, int64(2), stored.Version)
	require.NoError(t, f.db.Gorm.Model(&types.FinanceRecurringOccurrence{}).
		Where("public_id = ?", occurrences[0].ID).
		Update("updated_at", time.Now().UTC().Add(-confirmationLeaseDuration-time.Second)).Error)

	confirmed, err := f.repo.ConfirmOccurrence(ctx, f.owner, f.book.PublicID, occurrences[0].ID, writer)
	require.NoError(t, err)
	require.Equal(t, OccurrenceStatusConfirmed, confirmed.Status)
	require.Equal(t, int64(4), confirmed.Version)
	require.NotNil(t, confirmed.TransactionPublicID)
	require.Equal(t, 1, writer.callCount())
}

func TestSkipIsIdempotentAndCannotConfirm(t *testing.T) {
	f := newRecurringFixture(t, 1)
	ctx := context.Background()
	_, err := f.repo.CreateRecurringRule(ctx, f.owner, f.book.PublicID, recurringRuleInput(f, "2024-01-31"))
	require.NoError(t, err)
	_, err = generateDueOccurrences(ctx, f.repo, "worker", time.Date(2024, 1, 31, 2, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	occurrences, err := f.repo.ListOccurrences(ctx, f.viewer, f.book.PublicID, OccurrenceFilter{})
	require.NoError(t, err)
	require.Len(t, occurrences, 1)

	skipped, err := f.repo.SkipOccurrence(ctx, f.editor, f.book.PublicID, occurrences[0].ID)
	require.NoError(t, err)
	require.Equal(t, "skipped", skipped.Status)
	require.Equal(t, int64(2), skipped.Version)
	repeated, err := f.repo.SkipOccurrence(ctx, f.editor, f.book.PublicID, occurrences[0].ID)
	require.NoError(t, err)
	require.Equal(t, skipped.ID, repeated.ID)
	require.Equal(t, int64(2), repeated.Version)
	_, err = f.repo.ConfirmOccurrence(ctx, f.owner, f.book.PublicID, occurrences[0].ID, newRetryingLedgerWriter())
	require.Error(t, err)
	_, err = f.repo.SkipOccurrence(ctx, f.viewer, f.book.PublicID, occurrences[0].ID)
	require.Error(t, err)
}

type workerResult struct {
	generated int
	err       error
}

func generateDueOccurrences(ctx context.Context, repo Repository, owner string, now time.Time) (int, error) {
	rules, err := repo.LeaseDueRecurringRules(ctx, owner, now, now.Add(time.Minute), 10)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, rule := range rules {
		generated, err := repo.GeneratePendingOccurrences(ctx, owner, rule.ID, now)
		total += generated
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

var errLedgerResponseLost = errors.New("ledger response lost after durable write")

type financeLedgerWriter struct {
	ledger financeledger.Service
	calls  int
}

func (w *financeLedgerWriter) Write(ctx context.Context, accountID uint, request LedgerWriteRequest) (LedgerWriteResult, error) {
	w.calls++
	body := request.IdempotencyKey + "|" + request.Kind + "|" + request.AccountID + "|" + request.CategoryID
	hash := sha256.Sum256([]byte(body))
	transaction, err := w.ledger.CreateTransaction(ctx, accountID, request.BookID, request.IdempotencyKey, hex.EncodeToString(hash[:]), financeledger.TransactionRequest{
		Merchant:        request.Merchant,
		Kind:            request.Kind,
		AmountFen:       request.AmountFen,
		SourceAccountID: request.AccountID,
		CategoryID:      request.CategoryID,
		OccurredAt:      request.OccurredAt.UTC().Format(time.RFC3339),
	})
	if err != nil {
		return LedgerWriteResult{}, err
	}
	return LedgerWriteResult{TransactionPublicID: transaction.ID}, nil
}

type blockingLedgerWriter struct {
	ledger  financeledger.Service
	started chan struct{}
	release chan struct{}
	once    sync.Once
	calls   int
}

func newBlockingLedgerWriter(ledger financeledger.Service) *blockingLedgerWriter {
	return &blockingLedgerWriter{ledger: ledger, started: make(chan struct{}), release: make(chan struct{})}
}

func (w *blockingLedgerWriter) Write(ctx context.Context, accountID uint, request LedgerWriteRequest) (LedgerWriteResult, error) {
	w.calls++
	body := request.IdempotencyKey + "|" + request.Kind + "|" + request.AccountID + "|" + request.CategoryID
	hash := sha256.Sum256([]byte(body))
	transaction, err := w.ledger.CreateTransaction(ctx, accountID, request.BookID, request.IdempotencyKey, hex.EncodeToString(hash[:]), financeledger.TransactionRequest{
		Merchant:        request.Merchant,
		Kind:            request.Kind,
		AmountFen:       request.AmountFen,
		SourceAccountID: request.AccountID,
		CategoryID:      request.CategoryID,
		OccurredAt:      request.OccurredAt.UTC().Format(time.RFC3339),
	})
	if err != nil {
		return LedgerWriteResult{}, err
	}
	close(w.started)
	<-w.release
	return LedgerWriteResult{TransactionPublicID: transaction.ID}, nil
}

func (w *blockingLedgerWriter) releaseWrite() {
	w.once.Do(func() { close(w.release) })
}

type retryingLedgerWriter struct {
	mu        sync.Mutex
	failFirst bool
	records   map[string]string
	seen      []LedgerWriteRequest
	accounts  []uint
}

func newRetryingLedgerWriter() *retryingLedgerWriter {
	return &retryingLedgerWriter{records: make(map[string]string)}
}

func (w *retryingLedgerWriter) Write(_ context.Context, accountID uint, request LedgerWriteRequest) (LedgerWriteResult, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.seen = append(w.seen, request)
	w.accounts = append(w.accounts, accountID)
	transactionID, exists := w.records[request.IdempotencyKey]
	if !exists {
		transactionID = "tx-1"
		w.records[request.IdempotencyKey] = transactionID
		if w.failFirst {
			w.failFirst = false
			return LedgerWriteResult{TransactionPublicID: transactionID}, errLedgerResponseLost
		}
	}
	return LedgerWriteResult{TransactionPublicID: transactionID}, nil
}

func (w *retryingLedgerWriter) callCount() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.seen)
}

func (w *retryingLedgerWriter) durableWriteCount() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.records)
}

func (w *retryingLedgerWriter) requests() []LedgerWriteRequest {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]LedgerWriteRequest(nil), w.seen...)
}

func (w *retryingLedgerWriter) accountIDs() []uint {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]uint(nil), w.accounts...)
}
