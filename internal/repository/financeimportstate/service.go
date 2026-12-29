package financeimportstate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/icowan/cardbill/internal/repository/types"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const MaxPayloadBytes = 8 << 20

var (
	ErrNotFound   = errors.New("finance import state not found")
	ErrForbidden  = errors.New("finance import state access forbidden")
	ErrValidation = errors.New("finance import state validation failed")
)

type State struct {
	BookID  uint
	Payload []byte
}

type Repository interface {
	Load(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) (State, error)
	Save(ctx context.Context, accountID uint, bookPublicID, jobPublicID string, state State) error
	Delete(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) error
}

type repository struct{ db *gorm.DB }

func New(db *gorm.DB) Repository {
	if db == nil {
		return nil
	}
	return &repository{db: db}
}

func NewRepository(db *gorm.DB) Repository { return New(db) }

func (r *repository) Load(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) (State, error) {
	bookID, err := r.authorize(ctx, accountID, bookPublicID, jobPublicID, false)
	if err != nil {
		return State{}, err
	}
	var row types.FinanceImportJobState
	err = r.db.WithContext(ctx).Where("account_id = ? AND book_id = ? AND job_public_id = ?", accountID, bookID, jobPublicID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return State{}, ErrNotFound
	}
	if err != nil {
		return State{}, err
	}
	if err := validatePayload([]byte(row.PayloadJSON)); err != nil {
		return State{}, err
	}
	return State{BookID: row.BookID, Payload: []byte(row.PayloadJSON)}, nil
}

func (r *repository) Save(ctx context.Context, accountID uint, bookPublicID, jobPublicID string, state State) error {
	if err := validateState(accountID, bookPublicID, jobPublicID, state); err != nil {
		return err
	}
	bookID, err := r.authorize(ctx, accountID, bookPublicID, jobPublicID, true)
	if err != nil {
		return err
	}
	if state.BookID != bookID {
		return ErrForbidden
	}
	now := time.Now().UTC()
	row := types.FinanceImportJobState{
		AccountID:   accountID,
		BookID:      bookID,
		JobPublicID: jobPublicID,
		PayloadJSON: string(state.Payload),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "account_id"}, {Name: "book_id"}, {Name: "job_public_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"payload_json": string(state.Payload),
			"updated_at":   now,
		}),
	}).Create(&row).Error
}

func (r *repository) Delete(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) error {
	bookID, err := r.authorize(ctx, accountID, bookPublicID, jobPublicID, true)
	if err != nil {
		return err
	}
	result := r.db.WithContext(ctx).Where("account_id = ? AND book_id = ? AND job_public_id = ?", accountID, bookID, jobPublicID).Delete(&types.FinanceImportJobState{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *repository) authorize(ctx context.Context, accountID uint, bookPublicID, jobPublicID string, write bool) (uint, error) {
	if accountID == 0 || strings.TrimSpace(bookPublicID) == "" || strings.TrimSpace(jobPublicID) == "" {
		return 0, ErrValidation
	}
	roles := []string{"owner", "editor", "viewer"}
	if write {
		roles = []string{"owner", "editor"}
	}
	var book struct{ ID uint }
	err := r.db.WithContext(ctx).Table("finance_books AS b").Select("b.id").
		Joins("JOIN finance_book_members AS m ON m.book_id = b.id AND m.account_id = ?", accountID).
		Where("b.public_id = ? AND m.role IN ?", bookPublicID, roles).First(&book).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, ErrForbidden
	}
	if err != nil {
		return 0, err
	}
	var job struct{ ID uint }
	err = r.db.WithContext(ctx).Table("finance_ingestion_jobs").Select("id").
		Where("account_id = ? AND book_id = ? AND public_id = ? AND kind = ?", accountID, book.ID, jobPublicID, types.FinanceIngestionJobKindImport).First(&job).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, err
	}
	return book.ID, nil
}

func validateState(accountID uint, bookPublicID, jobPublicID string, state State) error {
	if accountID == 0 || strings.TrimSpace(bookPublicID) == "" || strings.TrimSpace(jobPublicID) == "" || state.BookID == 0 {
		return fmt.Errorf("%w: namespace is required", ErrValidation)
	}
	return validatePayload(state.Payload)
}

func validatePayload(payload []byte) error {
	if len(payload) == 0 || len(payload) > MaxPayloadBytes {
		return fmt.Errorf("%w: payload size is invalid", ErrValidation)
	}
	var object map[string]any
	if err := json.Unmarshal(payload, &object); err != nil || object == nil {
		return fmt.Errorf("%w: payload must be a JSON object", ErrValidation)
	}
	return nil
}
