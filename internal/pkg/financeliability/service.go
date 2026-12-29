package financeliability

import (
	"context"
	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/mingzhang/model"
	"github.com/icowan/cardbill/internal/repository/financecore"
	"time"
)

type Service interface {
	ListStatements(context.Context, uint, string) ([]StatementResponse, error)
	ListLiabilities(context.Context, uint, string) ([]LiabilityResponse, error)
	CreateLiability(context.Context, uint, string, LiabilityRequest) (*LiabilityResponse, error)
	UpdateLiability(context.Context, uint, string, string, LiabilityPatchRequest) (*LiabilityResponse, error)
	DeleteLiability(context.Context, uint, string, string) error
	SaveStatement(context.Context, uint, string, StatementRequest) (*StatementResponse, error)
	RecordRepayment(context.Context, uint, string, string, RepaymentRequest) (*StatementResponse, error)
}

func (s *service) ListLiabilities(c context.Context, id uint, b string) ([]LiabilityResponse, error) {
	rows, e := s.repository.ListLiabilities(c, id, b)
	if e != nil {
		return nil, e
	}
	out := make([]LiabilityResponse, len(rows))
	for i, v := range rows {
		out[i] = *liability(&v)
	}
	return out, nil
}

func liability(v *model.FinanceLiability) *LiabilityResponse {
	return &LiabilityResponse{ID: v.PublicID, Name: v.Name, BalanceFen: v.BalanceFen, MonthlyPaymentFen: v.MonthlyPaymentFen, NextDueAt: v.NextDueAt.UTC().Format(time.RFC3339)}
}

type service struct{ repository financecore.Repository }

func NewService(r financecore.Repository) Service { return &service{repository: r} }

func parseNextDueAt(value string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, encode.NewFinanceError(encode.FinanceValidation, "nextDueAt 必须是 ISO 8601")
	}
	return parsed, nil
}

func (s *service) CreateLiability(c context.Context, id uint, b string, r LiabilityRequest) (*LiabilityResponse, error) {
	due, err := parseNextDueAt(r.NextDueAt)
	if err != nil {
		return nil, err
	}
	v, err := s.repository.CreateLiability(c, id, b, financecore.LiabilityInput{Name: r.Name, BalanceFen: r.BalanceFen, MonthlyPaymentFen: r.MonthlyPaymentFen, NextDueAt: due})
	if err != nil {
		return nil, err
	}
	return liability(v), nil
}

func (s *service) UpdateLiability(c context.Context, id uint, b, liabilityID string, r LiabilityPatchRequest) (*LiabilityResponse, error) {
	patch := financecore.LiabilityPatchInput{Name: r.Name, BalanceFen: r.BalanceFen, MonthlyPaymentFen: r.MonthlyPaymentFen}
	if r.NextDueAt != nil {
		due, err := parseNextDueAt(*r.NextDueAt)
		if err != nil {
			return nil, err
		}
		patch.NextDueAt = &due
	}
	v, err := s.repository.UpdateLiability(c, id, b, liabilityID, patch)
	if err != nil {
		return nil, err
	}
	return liability(v), nil
}

func (s *service) DeleteLiability(c context.Context, id uint, b, liabilityID string) error {
	return s.repository.DeleteLiability(c, id, b, liabilityID)
}

func statement(v *model.FinanceCreditCardStatement) *StatementResponse {
	return &StatementResponse{ID: v.PublicID, CardID: "", Period: v.Period, DueAt: v.DueAt.UTC().Format(time.RFC3339), TotalFen: v.TotalFen, PaidFen: v.PaidFen, Status: v.Status, Version: v.Version}
}
func (s *service) ListStatements(c context.Context, id uint, b string) ([]StatementResponse, error) {
	rows, e := s.repository.ListStatements(c, id, b)
	if e != nil {
		return nil, e
	}
	out := make([]StatementResponse, len(rows))
	accounts, e := s.repository.ListAccounts(c, id, b)
	if e != nil {
		return nil, e
	}
	accountIDs := map[uint]string{}
	for _, account := range accounts {
		accountIDs[account.InternalID] = account.ID
	}
	for i := range rows {
		out[i] = *statement(&rows[i])
		out[i].CardID = accountIDs[rows[i].AccountID]
	}
	return out, nil
}
func (s *service) SaveStatement(c context.Context, id uint, b string, r StatementRequest) (*StatementResponse, error) {
	due, e := time.Parse(time.RFC3339, r.DueAt)
	if e != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "dueAt 必须是 ISO 8601")
	}
	v, e := s.repository.SaveStatement(c, id, b, financecore.StatementInput{ID: r.ID, AccountID: r.AccountID, Period: r.Period, DueAt: due, OpeningAmountFen: r.OpeningAmountFen, TotalFen: r.TotalFen})
	if e != nil {
		return nil, e
	}
	out := statement(v)
	out.CardID = r.AccountID
	return out, nil
}
func (s *service) RecordRepayment(c context.Context, id uint, b, statementID string, r RepaymentRequest) (*StatementResponse, error) {
	at, e := time.Parse(time.RFC3339, r.OccurredAt)
	if e != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "occurredAt 必须是 ISO 8601")
	}
	v, e := s.repository.RecordRepayment(c, id, b, statementID, financecore.RepaymentInput{AmountFen: r.AmountFen, OccurredAt: at, SourceAccountID: r.SourceAccountID, Version: r.Version, IdempotencyKey: r.IdempotencyKey})
	if e != nil {
		return nil, e
	}
	out := statement(&v.FinanceCreditCardStatement)
	out.TransactionID = v.TransactionID
	out.CardID = v.CardID
	return out, nil
}
