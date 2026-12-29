package financeimport

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"

	"gorm.io/gorm"
)

const (
	DuplicateWindow         = 24 * time.Hour
	DuplicateCandidateLimit = 200
)

var (
	ErrForbidden  = errors.New("finance import duplicate access forbidden")
	ErrValidation = errors.New("finance import duplicate request invalid")
)

type DuplicateRequest struct {
	AccountID   uint
	BookID      string
	AmountFen   int64
	OccurredAt  time.Time
	Description string
}

type Repository interface {
	FindDuplicate(ctx context.Context, request DuplicateRequest) (string, error)
}

type repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) Repository {
	if db == nil {
		return nil
	}
	return &repository{db: db}
}

func NewRepository(db *gorm.DB) Repository { return New(db) }

type duplicateCandidate struct {
	PublicID   string    `gorm:"column:public_id"`
	Merchant   string    `gorm:"column:merchant"`
	Note       string    `gorm:"column:note"`
	OccurredAt time.Time `gorm:"column:occurred_at"`
}

func (r *repository) FindDuplicate(ctx context.Context, request DuplicateRequest) (string, error) {
	if request.AccountID == 0 || strings.TrimSpace(request.BookID) == "" || request.AmountFen <= 0 || request.OccurredAt.IsZero() {
		return "", ErrValidation
	}
	bookID, err := r.authorizeBook(ctx, request.AccountID, request.BookID)
	if err != nil {
		return "", err
	}
	target := normalizeDescription(request.Description)
	if target == "" {
		return "", nil
	}
	occurredAt := request.OccurredAt.UTC()
	from := occurredAt.Add(-DuplicateWindow)
	to := occurredAt.Add(DuplicateWindow)
	var candidates []duplicateCandidate
	err = r.db.WithContext(ctx).
		Table("finance_transactions AS t").
		Select("t.public_id, t.merchant, t.note, t.occurred_at").
		Where("t.book_id = ? AND t.deleted_at IS NULL AND t.amount_fen = ? AND t.occurred_at >= ? AND t.occurred_at < ?", bookID, request.AmountFen, from, to).
		Order("t.occurred_at, t.id").
		Limit(DuplicateCandidateLimit).
		Find(&candidates).Error
	if err != nil {
		return "", err
	}
	for _, candidate := range candidates {
		if normalizeDescription(candidate.Merchant+" "+candidate.Note) == target {
			return candidate.PublicID, nil
		}
	}
	return "", nil
}

func (r *repository) authorizeBook(ctx context.Context, accountID uint, bookPublicID string) (uint, error) {
	var book struct {
		ID uint
	}
	err := r.db.WithContext(ctx).Table("finance_books AS b").
		Select("b.id").
		Joins("JOIN finance_book_members AS m ON m.book_id = b.id AND m.account_id = ?", accountID).
		Where("b.public_id = ? AND m.role IN ?", bookPublicID, []string{"owner", "editor", "viewer"}).
		First(&book).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, ErrForbidden
	}
	if err != nil {
		return 0, err
	}
	return book.ID, nil
}

func normalizeDescription(value string) string {
	var builder strings.Builder
	space := false
	for _, char := range strings.ToLower(strings.TrimSpace(value)) {
		if unicode.IsSpace(char) || unicode.IsPunct(char) {
			space = builder.Len() > 0
			continue
		}
		if space {
			builder.WriteByte(' ')
			space = false
		}
		builder.WriteRune(char)
	}
	return strings.TrimSpace(builder.String())
}
