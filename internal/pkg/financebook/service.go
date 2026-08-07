package financebook

import (
	"context"

	"github.com/icowan/cardbill/internal/repository/financecore"
)

type Service interface {
	List(ctx context.Context, accountID uint) ([]BookResponse, error)
	Create(ctx context.Context, accountID uint, req CreateRequest) (*BookResponse, error)
	Get(ctx context.Context, accountID uint, bookID string) (*BookResponse, error)
}
type service struct{ repository financecore.Repository }

func NewService(r financecore.Repository) Service { return &service{repository: r} }
func project(id, name, kind, role, timezone, currency string, version int64) *BookResponse {
	return &BookResponse{ID: id, Name: name, Kind: kind, Role: role, Timezone: timezone, Currency: currency, Version: version}
}
func (s *service) List(ctx context.Context, accountID uint) ([]BookResponse, error) {
	rows, err := s.repository.ListBooks(ctx, accountID)
	if err != nil {
		return nil, err
	}
	out := make([]BookResponse, len(rows))
	for i, v := range rows {
		out[i] = *project(v.PublicID, v.Name, v.Kind, v.Role, v.Timezone, v.Currency, v.Version)
	}
	return out, nil
}
func (s *service) Create(ctx context.Context, accountID uint, req CreateRequest) (*BookResponse, error) {
	kind := req.Kind
	if kind == "" {
		kind = "personal"
	}
	v, err := s.repository.CreateBookWithKind(ctx, accountID, req.Name, kind)
	if err != nil {
		return nil, err
	}
	return project(v.PublicID, v.Name, v.Kind, v.Role, v.Timezone, v.Currency, v.Version), nil
}
func (s *service) Get(ctx context.Context, accountID uint, bookID string) (*BookResponse, error) {
	v, err := s.repository.GetAuthorizedBook(ctx, accountID, bookID)
	if err != nil {
		return nil, err
	}
	return project(v.PublicID, v.Name, v.Kind, v.Role, v.Timezone, v.Currency, v.Version), nil
}
