package app

import (
	"net/http"
	"testing"
	"time"

	"github.com/icowan/cardbill/internal/pkg/financebook"
	"github.com/icowan/cardbill/internal/pkg/financefamily"
	"github.com/icowan/cardbill/internal/pkg/financeledger"
	"github.com/icowan/cardbill/internal/pkg/financeliability"
	"github.com/icowan/cardbill/internal/pkg/financesession"
	"github.com/stretchr/testify/require"
)

func TestMiniProgramUpdateRoutes(t *testing.T) {
	var session financesession.SessionResponse
	call := newLedgerHTTPClient(t, &session)
	call(http.MethodPost, "/session/wechat", "", map[string]string{"code": "owner", "displayName": "创建者"}, &session, 200)
	owner := session
	var family financebook.BookResponse
	call(http.MethodPost, "/books", "", map[string]string{"name": "家庭", "kind": "family"}, &family, 200)
	book := "/books/" + family.ID
	var invite financefamily.InvitationResponse
	call(http.MethodPost, book+"/invitations", "", map[string]string{"role": "viewer"}, &invite, 200)
	session = financesession.SessionResponse{}
	call(http.MethodPost, "/session/wechat", "", map[string]string{"code": "viewer", "displayName": "成员"}, &session, 200)
	call(http.MethodPost, "/invitations/accept", "", map[string]string{"token": invite.Token}, nil, 200)
	viewer := session
	session = owner
	var members []financefamily.MemberResponse
	call(http.MethodGet, book+"/members", "", nil, &members, 200)
	require.Len(t, members, 2)
	var memberID string
	for _, m := range members {
		if m.Role == "viewer" {
			memberID = m.ID
		}
	}
	require.NotEmpty(t, memberID)
	var category financeledger.CategoryResponse
	call(http.MethodPost, book+"/categories", "", map[string]string{"kind": "expense", "name": "订阅"}, &category, 200)
	var account financeledger.AccountResponse
	call(http.MethodPost, book+"/accounts", "", map[string]string{"type": "cash", "name": "现金"}, &account, 200)
	type rule struct {
		ID, Merchant, CategoryID string
		Enabled                  bool
	}
	var merchant, recurring rule
	call(http.MethodPost, book+"/category-rules", "", map[string]string{"merchant": "书店", "categoryId": category.ID}, &merchant, 200)
	call(http.MethodPost, book+"/recurring-rules", "", map[string]any{"kind": "expense", "merchant": "订阅费", "frequency": "daily", "interval": 1, "localTime": "09:00", "accountId": account.ID, "categoryId": category.ID, "amountFen": 300, "startDate": "2026-12-01"}, &recurring, 200)
	var loan financeliability.LiabilityResponse
	call(http.MethodPost, book+"/liabilities", "", map[string]any{"name": "房贷", "balanceFen": 100000, "monthlyPaymentFen": 500, "nextDueAt": "2027-01-01T00:00:00Z"}, &loan, 200)

	for _, method := range []string{http.MethodPut, http.MethodPatch} {
		enabled := method == http.MethodPatch
		role := "editor"
		balance := int64(0)
		if enabled {
			role = "viewer"
			balance = 90000
		}
		call(method, book+"/members/"+memberID, "", map[string]string{"role": role}, nil, 200)
		call(http.MethodGet, book+"/members", "", nil, &members, 200)
		require.Len(t, members, 2)
		var savedRole string
		for _, m := range members {
			if m.ID == memberID {
				savedRole = m.Role
			}
		}
		require.Equal(t, role, savedRole)
		for path, original := range map[string]rule{"/category-rules/": merchant, "/recurring-rules/": recurring} {
			endpoint := book + path + original.ID
			call(method, endpoint, "", map[string]bool{"enabled": enabled}, nil, 200)
			var saved rule
			call(http.MethodGet, endpoint, "", nil, &saved, 200)
			require.Equal(t, original.Merchant, saved.Merchant)
			require.Equal(t, category.ID, saved.CategoryID)
			require.Equal(t, enabled, saved.Enabled)
		}
		call(method, book+"/liabilities/"+loan.ID, "", map[string]int64{"balanceFen": balance}, nil, 200)
		var loans []financeliability.LiabilityResponse
		call(http.MethodGet, book+"/liabilities", "", nil, &loans, 200)
		require.Len(t, loans, 1)
		require.Equal(t, balance, loans[0].BalanceFen)
		require.Equal(t, loan.MonthlyPaymentFen, loans[0].MonthlyPaymentFen)
	}
	session = viewer
	for _, path := range []string{"/members/" + memberID, "/category-rules/" + merchant.ID, "/recurring-rules/" + recurring.ID, "/liabilities/" + loan.ID} {
		call(http.MethodPut, book+path, "", map[string]any{"role": "editor", "enabled": false, "balanceFen": 10}, nil, 403)
	}
}

func TestWeeklyHTTPIncomeAndPreviousSpent(t *testing.T) {
	var session financesession.SessionResponse
	call := newLedgerHTTPClient(t, &session)
	call(http.MethodPost, "/session/wechat", "", map[string]string{"code": "weekly", "displayName": "周报"}, &session, 200)
	var books []financebook.BookResponse
	call(http.MethodGet, "/books", "", nil, &books, 200)
	require.Len(t, books, 1)
	book := "/books/" + books[0].ID
	var account financeledger.AccountResponse
	call(http.MethodPost, book+"/accounts", "", map[string]string{"type": "cash", "name": "现金"}, &account, 200)
	var categories []financeledger.CategoryResponse
	call(http.MethodGet, book+"/categories", "", nil, &categories, 200)
	byKind := map[string]string{}
	for _, category := range categories {
		byKind[category.Kind] = category.ID
	}
	now := time.Now().UTC().Truncate(time.Second)
	for _, entry := range []struct {
		kind   string
		amount int64
		days   int
	}{{"expense", 3000, -7}, {"refund", 500, -7}, {"income", 8000, 0}, {"expense", 700, 0}} {
		category := byKind[entry.kind]
		if entry.kind == "refund" {
			category = byKind["expense"]
		}
		call(http.MethodPost, book+"/transactions", entry.kind+now.AddDate(0, 0, entry.days).Format(time.DateOnly), financeledger.TransactionRequest{Merchant: "周报", Kind: entry.kind, AmountFen: entry.amount, SourceAccountID: account.ID, CategoryID: category, OccurredAt: now.AddDate(0, 0, entry.days).Format(time.RFC3339)}, nil, 200)
	}
	var weekly struct {
		IncomeFen        int64 `json:"incomeFen"`
		PreviousSpentFen int64 `json:"previousSpentFen"`
		SpentFen         int64 `json:"spentFen"`
	}
	call(http.MethodGet, book+"/reports/weekly/current", "", nil, &weekly, 200)
	require.Equal(t, int64(8000), weekly.IncomeFen)
	require.Equal(t, int64(2500), weekly.PreviousSpentFen)
	require.Equal(t, int64(700), weekly.SpentFen)
}
