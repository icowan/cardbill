package financeliability

import (
	"context"
	"go.opentelemetry.io/otel/trace"
)

type tracingService struct {
	Service
	tracer trace.Tracer
}

func NewTracing(t trace.Tracer) func(Service) Service {
	return func(n Service) Service { return &tracingService{Service: n, tracer: t} }
}
func (t *tracingService) ListStatements(c context.Context, id uint, b string) ([]StatementResponse, error) {
	c, s := t.tracer.Start(c, "financeliability.ListStatements")
	defer s.End()
	return t.Service.ListStatements(c, id, b)
}

func (t *tracingService) ListLiabilities(c context.Context, id uint, b string) ([]LiabilityResponse, error) {
	c, s := t.tracer.Start(c, "financeliability.ListLiabilities")
	defer s.End()
	return t.Service.ListLiabilities(c, id, b)
}

func (t *tracingService) CreateLiability(c context.Context, id uint, b string, r LiabilityRequest) (*LiabilityResponse, error) {
	c, s := t.tracer.Start(c, "financeliability.CreateLiability")
	defer s.End()
	return t.Service.CreateLiability(c, id, b, r)
}

func (t *tracingService) UpdateLiability(c context.Context, id uint, b, liabilityID string, r LiabilityPatchRequest) (*LiabilityResponse, error) {
	c, s := t.tracer.Start(c, "financeliability.UpdateLiability")
	defer s.End()
	return t.Service.UpdateLiability(c, id, b, liabilityID, r)
}

func (t *tracingService) DeleteLiability(c context.Context, id uint, b, liabilityID string) error {
	c, s := t.tracer.Start(c, "financeliability.DeleteLiability")
	defer s.End()
	return t.Service.DeleteLiability(c, id, b, liabilityID)
}

func (t *tracingService) SaveStatement(c context.Context, id uint, b string, r StatementRequest) (*StatementResponse, error) {
	c, s := t.tracer.Start(c, "financeliability.SaveStatement")
	defer s.End()
	return t.Service.SaveStatement(c, id, b, r)
}

func (t *tracingService) RecordRepayment(c context.Context, id uint, b, statementID string, r RepaymentRequest) (*StatementResponse, error) {
	c, s := t.tracer.Start(c, "financeliability.RecordRepayment")
	defer s.End()
	return t.Service.RecordRepayment(c, id, b, statementID, r)
}
