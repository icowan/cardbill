package financefamily

import (
	"context"
	"time"

	"github.com/go-kit/log"
)

type loggingService struct {
	Service
	logger log.Logger
}

func NewLogging(logger log.Logger) func(Service) Service {
	return func(next Service) Service {
		return &loggingService{Service: next, logger: log.With(logger, "service", "financefamily")}
	}
}

func (l *loggingService) timed(method string, accountID uint, bookID string, begin time.Time, err error) {
	_ = l.logger.Log("method", method, "accountId", accountID, "bookId", bookID, "took", time.Since(begin), "err", err)
}
func (l *loggingService) ListMembers(ctx context.Context, accountID uint, bookID string) (result []MemberResponse, err error) {
	begin := time.Now()
	defer func() { l.timed("ListMembers", accountID, bookID, begin, err) }()
	return l.Service.ListMembers(ctx, accountID, bookID)
}
func (l *loggingService) CreateInvitation(ctx context.Context, accountID uint, bookID string, req InvitationRequest) (result *InvitationResponse, err error) {
	begin := time.Now()
	defer func() { l.timed("CreateInvitation", accountID, bookID, begin, err) }()
	return l.Service.CreateInvitation(ctx, accountID, bookID, req)
}
func (l *loggingService) PreviewInvitation(ctx context.Context, accountID uint, req TokenRequest) (result *InvitationPreviewResponse, err error) {
	begin := time.Now()
	defer func() { l.timed("PreviewInvitation", accountID, "", begin, err) }()
	return l.Service.PreviewInvitation(ctx, accountID, req)
}
func (l *loggingService) AcceptInvitation(ctx context.Context, accountID uint, req TokenRequest) (result *BookResponse, err error) {
	begin := time.Now()
	defer func() { l.timed("AcceptInvitation", accountID, "", begin, err) }()
	return l.Service.AcceptInvitation(ctx, accountID, req)
}
func (l *loggingService) UpdateMemberRole(ctx context.Context, accountID uint, bookID, memberID string, req RoleRequest) (err error) {
	begin := time.Now()
	defer func() { l.timed("UpdateMemberRole", accountID, bookID, begin, err) }()
	return l.Service.UpdateMemberRole(ctx, accountID, bookID, memberID, req)
}
func (l *loggingService) RemoveMember(ctx context.Context, accountID uint, bookID, memberID string) (err error) {
	begin := time.Now()
	defer func() { l.timed("RemoveMember", accountID, bookID, begin, err) }()
	return l.Service.RemoveMember(ctx, accountID, bookID, memberID)
}
func (l *loggingService) TransferOwnership(ctx context.Context, accountID uint, bookID, memberID string) (err error) {
	begin := time.Now()
	defer func() { l.timed("TransferOwnership", accountID, bookID, begin, err) }()
	return l.Service.TransferOwnership(ctx, accountID, bookID, memberID)
}
func (l *loggingService) LeaveBook(ctx context.Context, accountID uint, bookID string) (err error) {
	begin := time.Now()
	defer func() { l.timed("LeaveBook", accountID, bookID, begin, err) }()
	return l.Service.LeaveBook(ctx, accountID, bookID)
}
