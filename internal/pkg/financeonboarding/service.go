package financeonboarding

import (
	"context"

	"github.com/icowan/cardbill/internal/repository/financecore"
)

type Service interface {
	Complete(ctx context.Context, accountID uint, idempotencyKey, bodyHash string, req CompleteRequest) (*CompleteResponse, error)
}

type service struct {
	repository        financecore.Repository
	policyVersion     string
	subscriptionModes map[string]string
}

func NewService(repository financecore.Repository, policyVersion string, subscriptionModes map[string]string) Service {
	modes := make(map[string]string, len(subscriptionModes))
	for key, value := range subscriptionModes {
		modes[key] = value
	}
	return &service{repository: repository, policyVersion: policyVersion, subscriptionModes: modes}
}

func (s *service) Complete(ctx context.Context, accountID uint, idempotencyKey, bodyHash string, req CompleteRequest) (*CompleteResponse, error) {
	accounts := make([]financecore.AccountInput, len(req.Accounts))
	for i, account := range req.Accounts {
		accounts[i] = financecore.AccountInput{Name: account.Name, Type: account.Type, Institution: account.Institution, OpeningBalanceFen: account.OpeningBalanceFen}
	}
	result, err := s.repository.CompleteOnboarding(ctx, accountID, idempotencyKey, bodyHash, s.policyVersion, financecore.OnboardingInput{
		PrimaryGoal:           req.PrimaryGoal,
		BookName:              req.Book.Name,
		BookKind:              req.Book.Kind,
		MonthlyIncomeFen:      req.Baseline.MonthlyIncomeFen,
		MonthlyFixedCostsFen:  req.Baseline.MonthlyFixedCostsFen,
		MonthlyGoalFen:        req.Baseline.MonthlyGoalFen,
		Accounts:              accounts,
		WeeklyReportReminder:  req.Reminders.WeeklyReportReminder,
		CardDueReminder:       req.Reminders.CardDueReminder,
		SubscriptionDecisions: req.Reminders.SubscriptionDecisions,
		SubscriptionModes:     s.subscriptionModes,
	})
	if err != nil {
		return nil, err
	}
	response := &CompleteResponse{Book: BookResponse{ID: result.BookID, Name: result.BookName, Kind: result.BookKind, Role: result.BookRole}, PrimaryGoal: result.PrimaryGoal, Status: "active", Accounts: make([]AccountResponse, len(result.Accounts))}
	for i, account := range result.Accounts {
		response.Accounts[i] = AccountResponse{ID: account.ID, Name: account.Name, Type: account.Type, Institution: account.Institution, OpeningBalanceFen: account.OpeningBalanceFen}
	}
	return response, nil
}
