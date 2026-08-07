package financeprivacy

import (
	"context"

	"github.com/icowan/cardbill/internal/encode"
	privacyrepo "github.com/icowan/cardbill/internal/repository/financeprivacy"
	"github.com/icowan/cardbill/internal/repository/types"
)

type Service interface {
	Get(ctx context.Context, accountID uint) (*Preferences, error)
	Update(ctx context.Context, accountID uint, req UpdateRequest) (*Preferences, error)
}

type service struct {
	repository privacyrepo.Repository
}

func NewService(repository privacyrepo.Repository) Service { return &service{repository: repository} }

func New(repository privacyrepo.Repository) Service { return NewService(repository) }

func (s *service) Get(ctx context.Context, accountID uint) (*Preferences, error) {
	preference, err := s.repository.Get(ctx, accountID)
	if err != nil {
		return nil, err
	}
	return project(preference), nil
}

func (s *service) Update(ctx context.Context, accountID uint, req UpdateRequest) (*Preferences, error) {
	if req.OriginalImageRetention == nil && req.AnalyticsConsent == nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "至少提供一个隐私偏好")
	}
	current, err := s.repository.Get(ctx, accountID)
	if err != nil {
		return nil, err
	}
	retention := current.OriginalImageRetention
	analyticsConsent := current.AnalyticsConsent
	if req.OriginalImageRetention != nil {
		retention = *req.OriginalImageRetention
	}
	if req.AnalyticsConsent != nil {
		analyticsConsent = *req.AnalyticsConsent
	}
	updated, err := s.repository.Upsert(ctx, accountID, retention, analyticsConsent)
	if err != nil {
		return nil, err
	}
	return project(updated), nil
}

func project(preference *types.FinancePrivacyPreference) *Preferences {
	return &Preferences{
		OriginalImageRetention: preference.OriginalImageRetention,
		AnalyticsConsent:       preference.AnalyticsConsent,
	}
}
