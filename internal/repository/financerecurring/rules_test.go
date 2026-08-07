package financerecurring

import (
	"context"
	"testing"

	"github.com/icowan/cardbill/internal/repository/types"
	"github.com/stretchr/testify/require"
)

func TestRecurringMigrationCreatesTablesAndOccurrenceVersion(t *testing.T) {
	f := newRecurringFixture(t, 1)
	require.True(t, f.db.Gorm.Migrator().HasTable("finance_merchant_rules"))
	require.True(t, f.db.Gorm.Migrator().HasTable("finance_recurring_rules"))
	require.True(t, f.db.Gorm.Migrator().HasTable("finance_recurring_occurrences"))
	require.True(t, f.db.Gorm.Migrator().HasColumn(&types.FinanceRecurringOccurrence{}, "version"))
}

func TestMerchantRulesPermissionAndPriorityMatching(t *testing.T) {
	f := newRecurringFixture(t, 1)
	ctx := context.Background()

	lowPriority, err := f.repo.CreateMerchantRule(ctx, f.owner, f.book.PublicID, MerchantRuleInput{
		Merchant: "Coffee", CategoryID: f.expense.PublicID, Priority: 5, Enabled: true,
	})
	require.NoError(t, err)
	tieRule, err := f.repo.CreateMerchantRule(ctx, f.owner, f.book.PublicID, MerchantRuleInput{
		Merchant: "Coffee Shop", CategoryID: f.otherCat.PublicID, Priority: 5, Enabled: true,
	})
	require.NoError(t, err)
	highPriority, err := f.repo.CreateMerchantRule(ctx, f.owner, f.book.PublicID, MerchantRuleInput{
		Merchant: "Coffee Shop", CategoryID: f.income.PublicID, Priority: 1, Enabled: true,
	})
	require.NoError(t, err)
	_, err = f.repo.CreateMerchantRule(ctx, f.owner, f.book.PublicID, MerchantRuleInput{
		Merchant: "Disabled", CategoryID: f.expense.PublicID, Priority: 0, Enabled: false,
	})
	require.NoError(t, err)

	matched, err := f.repo.MatchMerchantCategory(ctx, f.owner, f.book.PublicID, "Morning COFFEE SHOP purchase")
	require.NoError(t, err)
	require.Equal(t, highPriority.ID, matched.RuleID)
	require.Equal(t, f.income.PublicID, matched.CategoryID)

	// The lower priority rules still use normalized contains matching when the
	// higher priority rule does not match.
	matched, err = f.repo.MatchMerchantCategory(ctx, f.owner, f.book.PublicID, "coffee at noon")
	require.NoError(t, err)
	require.Equal(t, lowPriority.ID, matched.RuleID)
	require.Equal(t, f.expense.PublicID, matched.CategoryID)
	require.NotEqual(t, tieRule.ID, matched.RuleID)

	listed, err := f.repo.ListMerchantRules(ctx, f.viewer, f.book.PublicID)
	require.NoError(t, err)
	require.Len(t, listed, 4)
	_, err = f.repo.GetMerchantRule(ctx, f.viewer, f.book.PublicID, lowPriority.ID)
	require.NoError(t, err)
	_, err = f.repo.CreateMerchantRule(ctx, f.viewer, f.book.PublicID, MerchantRuleInput{Merchant: "viewer", CategoryID: f.expense.PublicID})
	require.Error(t, err)
	_, err = f.repo.UpdateMerchantRule(ctx, f.viewer, f.book.PublicID, lowPriority.ID, MerchantRuleInput{Merchant: "changed", CategoryID: f.expense.PublicID})
	require.Error(t, err)
	require.Error(t, f.repo.DeleteMerchantRule(ctx, f.viewer, f.book.PublicID, lowPriority.ID))

	updated, err := f.repo.UpdateMerchantRule(ctx, f.editor, f.book.PublicID, lowPriority.ID, MerchantRuleInput{
		Merchant: "Coffee", CategoryID: f.expense.PublicID, Priority: 2, Enabled: false,
	})
	require.NoError(t, err)
	require.False(t, updated.Enabled)
	require.NoError(t, f.repo.DeleteMerchantRule(ctx, f.editor, f.book.PublicID, tieRule.ID))
}

func TestRecurringRulesPermissionAndCRUD(t *testing.T) {
	f := newRecurringFixture(t, 1)
	ctx := context.Background()
	input := recurringRuleInput(f, "2024-01-31")
	rule, err := f.repo.CreateRecurringRule(ctx, f.owner, f.book.PublicID, input)
	require.NoError(t, err)
	require.Equal(t, "2024-01-31T01:00:00Z", rule.NextOccurrenceAt.UTC().Format("2006-01-02T15:04:05Z07:00"))

	listed, err := f.repo.ListRecurringRules(ctx, f.viewer, f.book.PublicID)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	_, err = f.repo.GetRecurringRule(ctx, f.viewer, f.book.PublicID, rule.ID)
	require.NoError(t, err)
	_, err = f.repo.CreateRecurringRule(ctx, f.viewer, f.book.PublicID, input)
	require.Error(t, err)
	_, err = f.repo.UpdateRecurringRule(ctx, f.viewer, f.book.PublicID, rule.ID, input)
	require.Error(t, err)
	require.Error(t, f.repo.DeleteRecurringRule(ctx, f.viewer, f.book.PublicID, rule.ID))

	input.AmountFen = 2400
	updated, err := f.repo.UpdateRecurringRule(ctx, f.editor, f.book.PublicID, rule.ID, input)
	require.NoError(t, err)
	require.EqualValues(t, 2400, updated.AmountFen)
	require.NoError(t, f.repo.DeleteRecurringRule(ctx, f.editor, f.book.PublicID, rule.ID))
}
