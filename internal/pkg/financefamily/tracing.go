package financefamily

import (
	"context"

	"go.opentelemetry.io/otel/trace"
)

type tracingService struct {
	Service
	tracer trace.Tracer
}

func NewTracing(tracer trace.Tracer) func(Service) Service {
	return func(next Service) Service { return &tracingService{Service: next, tracer: tracer} }
}

func (t *tracingService) span(ctx context.Context, name string) (context.Context, func()) {
	ctx, span := t.tracer.Start(ctx, "financefamily."+name)
	return ctx, func() { span.End() }
}
func (t *tracingService) ListMembers(ctx context.Context, accountID uint, bookID string) ([]MemberResponse, error) {
	ctx, done := t.span(ctx, "ListMembers")
	defer done()
	return t.Service.ListMembers(ctx, accountID, bookID)
}
func (t *tracingService) CreateInvitation(ctx context.Context, accountID uint, bookID string, req InvitationRequest) (*InvitationResponse, error) {
	ctx, done := t.span(ctx, "CreateInvitation")
	defer done()
	return t.Service.CreateInvitation(ctx, accountID, bookID, req)
}
func (t *tracingService) PreviewInvitation(ctx context.Context, accountID uint, req TokenRequest) (*InvitationPreviewResponse, error) {
	ctx, done := t.span(ctx, "PreviewInvitation")
	defer done()
	return t.Service.PreviewInvitation(ctx, accountID, req)
}
func (t *tracingService) AcceptInvitation(ctx context.Context, accountID uint, req TokenRequest) (*BookResponse, error) {
	ctx, done := t.span(ctx, "AcceptInvitation")
	defer done()
	return t.Service.AcceptInvitation(ctx, accountID, req)
}
func (t *tracingService) UpdateMemberRole(ctx context.Context, accountID uint, bookID, memberID string, req RoleRequest) error {
	ctx, done := t.span(ctx, "UpdateMemberRole")
	defer done()
	return t.Service.UpdateMemberRole(ctx, accountID, bookID, memberID, req)
}
func (t *tracingService) RemoveMember(ctx context.Context, accountID uint, bookID, memberID string) error {
	ctx, done := t.span(ctx, "RemoveMember")
	defer done()
	return t.Service.RemoveMember(ctx, accountID, bookID, memberID)
}
func (t *tracingService) TransferOwnership(ctx context.Context, accountID uint, bookID, memberID string) error {
	ctx, done := t.span(ctx, "TransferOwnership")
	defer done()
	return t.Service.TransferOwnership(ctx, accountID, bookID, memberID)
}
func (t *tracingService) LeaveBook(ctx context.Context, accountID uint, bookID string) error {
	ctx, done := t.span(ctx, "LeaveBook")
	defer done()
	return t.Service.LeaveBook(ctx, accountID, bookID)
}
