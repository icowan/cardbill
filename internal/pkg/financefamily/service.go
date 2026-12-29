package financefamily

import (
	"context"
	"time"

	"github.com/icowan/cardbill/internal/repository/financecore"
)

type Service interface {
	ListMembers(ctx context.Context, accountID uint, bookID string) ([]MemberResponse, error)
	CreateInvitation(ctx context.Context, accountID uint, bookID string, req InvitationRequest) (*InvitationResponse, error)
	PreviewInvitation(ctx context.Context, accountID uint, req TokenRequest) (*InvitationPreviewResponse, error)
	AcceptInvitation(ctx context.Context, accountID uint, req TokenRequest) (*BookResponse, error)
	UpdateMemberRole(ctx context.Context, accountID uint, bookID, memberID string, req RoleRequest) error
	RemoveMember(ctx context.Context, accountID uint, bookID, memberID string) error
	TransferOwnership(ctx context.Context, accountID uint, bookID, memberID string) error
	LeaveBook(ctx context.Context, accountID uint, bookID string) error
}

type service struct{ repository financecore.Repository }

func NewService(repository financecore.Repository) Service { return &service{repository: repository} }

func (s *service) ListMembers(ctx context.Context, accountID uint, bookID string) ([]MemberResponse, error) {
	rows, err := s.repository.ListBookMembers(ctx, accountID, bookID)
	if err != nil {
		return nil, err
	}
	out := make([]MemberResponse, len(rows))
	for i, row := range rows {
		out[i] = MemberResponse{ID: row.ID, AccountID: row.AccountID, Name: row.Name, Role: row.Role, Status: "active"}
	}
	return out, nil
}

func (s *service) CreateInvitation(ctx context.Context, accountID uint, bookID string, req InvitationRequest) (*InvitationResponse, error) {
	row, err := s.repository.CreateBookInvitation(ctx, accountID, bookID, req.Role)
	if err != nil {
		return nil, err
	}
	expiresAt := row.ExpiresAt.UTC().Format(time.RFC3339)
	return &InvitationResponse{ID: row.ID, BookID: row.BookID, Role: row.Role, Token: row.Token, ExpiresAt: expiresAt, SharePath: "/flows/pages/family/index?token=" + row.Token}, nil
}

func (s *service) PreviewInvitation(ctx context.Context, accountID uint, req TokenRequest) (*InvitationPreviewResponse, error) {
	row, err := s.repository.PreviewInvitation(ctx, accountID, req.Token)
	if err != nil {
		return nil, err
	}
	return &InvitationPreviewResponse{BookID: row.BookID, BookName: row.BookName, Role: row.Role, ExpiresAt: row.ExpiresAt.UTC().Format(time.RFC3339)}, nil
}

func (s *service) AcceptInvitation(ctx context.Context, accountID uint, req TokenRequest) (*BookResponse, error) {
	row, err := s.repository.AcceptInvitation(ctx, accountID, req.Token)
	if err != nil {
		return nil, err
	}
	return &BookResponse{ID: row.PublicID, Name: row.Name, Kind: row.Kind, Role: row.Role, Timezone: row.Timezone, Currency: row.Currency, Version: row.Version}, nil
}

func (s *service) UpdateMemberRole(ctx context.Context, accountID uint, bookID, memberID string, req RoleRequest) error {
	return s.repository.UpdateBookMemberRole(ctx, accountID, bookID, memberID, req.Role)
}

func (s *service) RemoveMember(ctx context.Context, accountID uint, bookID, memberID string) error {
	return s.repository.RemoveBookMember(ctx, accountID, bookID, memberID)
}

func (s *service) TransferOwnership(ctx context.Context, accountID uint, bookID, memberID string) error {
	return s.repository.TransferBookOwnership(ctx, accountID, bookID, memberID)
}

func (s *service) LeaveBook(ctx context.Context, accountID uint, bookID string) error {
	return s.repository.LeaveBook(ctx, accountID, bookID)
}
