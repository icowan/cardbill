package financeprivacy

import (
	"context"
	"errors"
	"time"

	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/repository/types"
	"gorm.io/gorm"
)

type Repository interface {
	Get(ctx context.Context, accountID uint) (*types.FinancePrivacyPreference, error)
	Upsert(ctx context.Context, accountID uint, originalImageRetention string, analyticsConsent bool) (*types.FinancePrivacyPreference, error)
}

type repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) Repository { return &repository{db: db} }

func NewRepository(db *gorm.DB) Repository { return New(db) }

func (r *repository) Get(ctx context.Context, accountID uint) (*types.FinancePrivacyPreference, error) {
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	var preference types.FinancePrivacyPreference
	err := r.db.WithContext(ctx).Where("account_id = ?", accountID).First(&preference).Error
	if err == nil {
		return &preference, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	now := time.Now().UTC()
	preference = types.FinancePrivacyPreference{
		AccountID:              accountID,
		OriginalImageRetention: types.PrivacyOriginalImageRetentionDeleteAfterProcessing,
		CreatedAt:              now,
		UpdatedAt:              now,
	}
	if err := r.db.WithContext(ctx).Create(&preference).Error; err != nil {
		var existing types.FinancePrivacyPreference
		if queryErr := r.db.WithContext(ctx).Where("account_id = ?", accountID).First(&existing).Error; queryErr == nil {
			return &existing, nil
		}
		return nil, err
	}
	return &preference, nil
}

func (r *repository) Upsert(ctx context.Context, accountID uint, originalImageRetention string, analyticsConsent bool) (*types.FinancePrivacyPreference, error) {
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	if err := validateRetention(originalImageRetention); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	preference := types.FinancePrivacyPreference{
		AccountID:              accountID,
		OriginalImageRetention: originalImageRetention,
		AnalyticsConsent:       analyticsConsent,
		CreatedAt:              now,
		UpdatedAt:              now,
	}
	if err := r.db.WithContext(ctx).Where("account_id = ?", accountID).Assign(map[string]interface{}{
		"original_image_retention": originalImageRetention,
		"analytics_consent":        analyticsConsent,
		"updated_at":               now,
	}).FirstOrCreate(&preference).Error; err != nil {
		return nil, err
	}
	return &preference, nil
}

func validateAccountID(accountID uint) error {
	if accountID == 0 {
		return encode.NewFinanceError(encode.FinanceValidation, "用户ID无效")
	}
	return nil
}

func validateRetention(value string) error {
	if value != types.PrivacyOriginalImageRetentionDeleteAfterProcessing && value != types.PrivacyOriginalImageRetentionKeep30Days {
		return encode.NewFinanceError(encode.FinanceValidation, "原图保留策略无效")
	}
	return nil
}
