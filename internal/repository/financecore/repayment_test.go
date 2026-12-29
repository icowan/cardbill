package financecore

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLinkedRepaymentReversalAndReplay(t *testing.T) {
	repo := testRepository(t)
	id, book, _, credit, _ := seedLedger(t, repo)
	checkLinkedRepayment(t, repo, id, book, credit)
}

func checkLinkedRepayment(t *testing.T, repo Repository, id uint, book string, credit AccountBalance) {
	t.Helper()
	ctx := t.Context()
	cash, err := repo.CreateAccount(ctx, id, book, AccountInput{Name: "指定付款", Type: "cash", OpeningBalanceFen: 10000})
	require.NoError(t, err)
	now := time.Now().UTC().Truncate(time.Second)
	st, err := repo.SaveStatement(ctx, id, book, StatementInput{AccountID: credit.ID, TotalFen: 5000, Period: "2026-12", DueAt: now})
	require.NoError(t, err)
	input := RepaymentInput{SourceAccountID: cash.ID, AmountFen: 3000, OccurredAt: now, IdempotencyKey: "payment-1", Version: 1}
	var wg sync.WaitGroup
	var results [3]*RepaymentResult
	var errs [3]error
	for i := range results {
		wg.Go(func() { results[i], errs[i] = repo.RecordRepayment(ctx, id, book, st.PublicID, input) })
	}
	wg.Wait()
	for i := range results {
		require.NoError(t, errs[i])
		require.Equal(t, results[0].TransactionID, results[i].TransactionID)
	}
	first := results[0]
	require.Equal(t, credit.ID, first.CardID)
	require.Equal(t, int64(2), first.Version)
	require.Equal(t, int64(3000), first.PaidFen)
	tx, err := repo.GetTransaction(ctx, id, book, first.TransactionID)
	require.NoError(t, err)
	require.Equal(t, cash.ID, tx.SourceAccountID)
	require.Equal(t, "linked", tx.RepaymentLink)
	require.Equal(t, st.PublicID, tx.StatementID)
	input.AmountFen = 1000
	_, err = repo.RecordRepayment(ctx, id, book, st.PublicID, input)
	require.ErrorContains(t, err, "幂等")
	input.IdempotencyKey = "payment-2"
	_, err = repo.RecordRepayment(ctx, id, book, st.PublicID, input)
	require.ErrorContains(t, err, "版本")
	edit := TransactionInput{Kind: "repayment", SourceAccountID: cash.ID, DestinationAccountID: credit.ID, Merchant: "信用卡还款", Note: "新备注", AmountFen: 4000, OccurredAt: now}
	_, err = repo.UpdateTransaction(ctx, id, book, tx.ID, edit, tx.Version)
	require.Error(t, err)
	edit.AmountFen = 3000
	tx, err = repo.UpdateTransaction(ctx, id, book, tx.ID, edit, tx.Version)
	require.NoError(t, err)
	require.Equal(t, "新备注", tx.Note)
	check := func(paid, version int64, status string) {
		rows, err := repo.ListStatements(ctx, id, book)
		require.NoError(t, err)
		require.Len(t, rows, 1)
		require.Equal(t, paid, rows[0].PaidFen)
		require.Equal(t, version, rows[0].Version)
		require.Equal(t, status, rows[0].Status)
		accounts, err := repo.ListAccounts(ctx, id, book)
		require.NoError(t, err)
		for _, a := range accounts {
			if a.ID == cash.ID {
				require.Equal(t, 10000-paid, a.BalanceFen)
			}
		}
	}
	var deletions [2]error
	for i := range deletions {
		wg.Go(func() { deletions[i] = repo.DeleteTransaction(ctx, id, book, tx.ID, tx.Version) })
	}
	wg.Wait()
	require.NotEqual(t, deletions[0] == nil, deletions[1] == nil)
	for _, err := range deletions {
		if err != nil {
			require.ErrorContains(t, err, "版本冲突")
		}
	}
	check(0, 3, "open")
	tx, err = repo.RestoreTransaction(ctx, id, book, tx.ID, tx.Version+1)
	require.NoError(t, err)
	check(3000, 4, "partial")
	require.NoError(t, repo.DeleteTransaction(ctx, id, book, tx.ID, tx.Version))
	input.Version = 5
	input.AmountFen = 5000
	_, err = repo.RecordRepayment(ctx, id, book, st.PublicID, input)
	require.NoError(t, err)
	_, err = repo.RestoreTransaction(ctx, id, book, tx.ID, tx.Version+1)
	require.ErrorContains(t, err, "超过")
	check(5000, 6, "paid")
	trash, err := repo.ListDeletedTransactions(ctx, id, book)
	require.NoError(t, err)
	require.Len(t, trash, 1)
	require.Equal(t, "linked", trash[0].RepaymentLink)
}

func TestStandaloneAndLegacyRepayment(t *testing.T) {
	repo := testRepository(t)
	ctx := t.Context()
	id, book, cash, credit, _ := seedLedger(t, repo)
	input := TransactionInput{Merchant: "还款", Kind: "repayment", SourceAccountID: cash.ID, DestinationAccountID: credit.ID, AmountFen: 1000, OccurredAt: time.Now().UTC()}
	tx, err := repo.CreateTransaction(ctx, id, book, "repay", "repay", input)
	require.NoError(t, err)
	require.Equal(t, "standalone", tx.RepaymentLink)
	require.NoError(t, repo.DeleteTransaction(ctx, id, book, tx.ID, 1))
	_, err = repo.RestoreTransaction(ctx, id, book, tx.ID, 2)
	require.NoError(t, err)
	require.NoError(t, repo.(*repository).db.Exec("DELETE FROM finance_repayment_links WHERE transaction_id=(SELECT id FROM finance_transactions WHERE public_id=?)", tx.ID).Error)
	tx, err = repo.GetTransaction(ctx, id, book, tx.ID)
	require.NoError(t, err)
	require.Equal(t, "legacy", tx.RepaymentLink)
	require.Error(t, repo.DeleteTransaction(ctx, id, book, tx.ID, tx.Version))
	input.AmountFen++
	_, err = repo.UpdateTransaction(ctx, id, book, tx.ID, input, tx.Version)
	require.Error(t, err)
}
