package financeledger

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/repository/financecore"
	"strings"
	"time"
)

type Service interface {
	ListAccounts(context.Context, uint, string) ([]AccountResponse, error)
	CreateAccount(context.Context, uint, string, AccountRequest) (*AccountResponse, error)
	UpdateAccount(context.Context, uint, string, string, AccountRuleRequest) (*AccountResponse, error)
	PatchAccount(context.Context, uint, string, string, AccountPatchRequest) (*AccountResponse, error)
	ListCategories(context.Context, uint, string) ([]CategoryResponse, error)
	CreateCategory(context.Context, uint, string, CategoryRequest) (*CategoryResponse, error)
	ListTransactions(context.Context, uint, string, string, TransactionQuery) (*TransactionList, error)
	ListTrash(context.Context, uint, string) ([]TransactionResponse, error)
	GetTransaction(context.Context, uint, string, string) (*TransactionResponse, error)
	CreateTransaction(context.Context, uint, string, string, string, TransactionRequest) (*TransactionResponse, error)
	UpdateTransaction(context.Context, uint, string, string, TransactionRequest) (*TransactionResponse, error)
	DeleteTransaction(context.Context, uint, string, string, int64) error
	RestoreTransaction(context.Context, uint, string, string, int64) (*TransactionResponse, error)
}

type CategoryMatcher interface {
	MatchCategory(ctx context.Context, accountID uint, bookPublicID, merchant string) (string, error)
}

type service struct {
	repository      financecore.Repository
	categoryMatcher CategoryMatcher
}

func NewService(r financecore.Repository, matchers ...CategoryMatcher) Service {
	var matcher CategoryMatcher
	if len(matchers) > 0 {
		matcher = matchers[0]
	}
	return &service{repository: r, categoryMatcher: matcher}
}
func account(v financecore.AccountBalance) AccountResponse {
	return AccountResponse{ID: v.ID, Name: v.Name, Type: v.Type, Institution: v.Institution, BalanceFen: v.BalanceFen, LastFour: v.LastFour, RecognitionAliases: v.RecognitionAliases, IncludeInNetWorth: v.IncludeInNetWorth, TypeEditable: v.TypeEditable}
}
func transaction(v *financecore.TransactionDTO) *TransactionResponse {
	deletedAt := ""
	if v.DeletedAt != nil {
		deletedAt = v.DeletedAt.UTC().Format(time.RFC3339Nano)
	}
	return &TransactionResponse{RepaymentLink: v.RepaymentLink, StatementID: v.StatementID, ID: v.ID, Merchant: v.Merchant, Note: v.Note, Kind: v.Kind, Status: v.Status, AmountFen: v.AmountFen, AccountName: v.AccountName, Category: v.Category, SourceAccountID: v.SourceAccountID, DestinationAccountID: v.DestinationAccountID, CategoryID: v.CategoryID, OccurredAt: v.OccurredAt.UTC().Format(time.RFC3339), CreatedAt: v.CreatedAt.UTC().Format(time.RFC3339), DeletedAt: deletedAt, Version: v.Version}
}
func request(v TransactionRequest) (financecore.TransactionInput, error) {
	occurred, err := time.Parse(time.RFC3339, v.OccurredAt)
	if err != nil {
		return financecore.TransactionInput{}, encode.NewFinanceError(encode.FinanceValidation, "occurredAt 必须是 ISO 8601")
	}
	return financecore.TransactionInput{Merchant: v.Merchant, Note: v.Note, Kind: v.Kind, AmountFen: v.AmountFen, SourceAccountID: v.SourceAccountID, DestinationAccountID: v.DestinationAccountID, CategoryID: v.CategoryID, OccurredAt: occurred}, nil
}
func (s *service) ListAccounts(ctx context.Context, id uint, book string) ([]AccountResponse, error) {
	rows, err := s.repository.ListAccounts(ctx, id, book)
	if err != nil {
		return nil, err
	}
	out := make([]AccountResponse, len(rows))
	for i, v := range rows {
		out[i] = account(v)
	}
	return out, nil
}
func (s *service) CreateAccount(ctx context.Context, id uint, book string, v AccountRequest) (*AccountResponse, error) {
	row, err := s.repository.CreateAccount(ctx, id, book, financecore.AccountInput{Name: v.Name, Type: v.Type, Institution: v.Institution, OpeningBalanceFen: v.OpeningBalanceFen, LastFour: v.LastFour, RecognitionAliases: v.RecognitionAliases})
	if err != nil {
		return nil, err
	}
	out := account(*row)
	return &out, nil
}
func (s *service) UpdateAccount(ctx context.Context, id uint, book, accountID string, v AccountRuleRequest) (*AccountResponse, error) {
	row, err := s.repository.UpdateAccount(ctx, id, book, accountID, v.IncludeInNetWorth)
	if err != nil {
		return nil, err
	}
	out := account(*row)
	return &out, nil
}
func (s *service) PatchAccount(ctx context.Context, id uint, book, accountID string, v AccountPatchRequest) (*AccountResponse, error) {
	row, err := s.repository.UpdateAccountDetails(ctx, id, book, accountID, financecore.AccountPatchInput{Name: v.Name, Type: v.Type, Institution: v.Institution, BalanceFen: v.BalanceFen, LastFour: v.LastFour, RecognitionAliases: v.RecognitionAliases, IncludeInNetWorth: v.IncludeInNetWorth})
	if err != nil {
		return nil, err
	}
	out := account(*row)
	return &out, nil
}
func (s *service) ListCategories(ctx context.Context, id uint, book string) ([]CategoryResponse, error) {
	rows, err := s.repository.ListCategories(ctx, id, book)
	if err != nil {
		return nil, err
	}
	out := make([]CategoryResponse, len(rows))
	for i, v := range rows {
		out[i] = CategoryResponse{ID: v.PublicID, Name: v.Name, Kind: v.Kind}
	}
	return out, nil
}
func (s *service) CreateCategory(ctx context.Context, id uint, book string, v CategoryRequest) (*CategoryResponse, error) {
	row, err := s.repository.CreateCategory(ctx, id, book, financecore.CategoryInput{Name: v.Name, Kind: v.Kind})
	if err != nil {
		return nil, err
	}
	return &CategoryResponse{ID: row.PublicID, Name: row.Name, Kind: row.Kind}, nil
}
func (s *service) ListTransactions(ctx context.Context, id uint, book, cursor string, query TransactionQuery) (*TransactionList, error) {
	filter := financecore.TransactionFilter{Status: query.Status, Category: query.Category, CategoryID: query.CategoryID, Month: query.Month, Limit: 50}
	type cursorToken struct {
		Position string
		Book     string
		TransactionQuery
	}
	if cursor != "" {
		raw, err := base64.RawURLEncoding.DecodeString(cursor)
		if err != nil {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "cursor 无效")
		}
		var token cursorToken
		if err := json.Unmarshal(raw, &token); err != nil || token.Book != book || token.TransactionQuery != query {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "cursor 与当前筛选条件不匹配")
		}
		parts := strings.SplitN(token.Position, "|", 2)
		if len(parts) != 2 || parts[1] == "" {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "cursor 无效")
		}
		occurred, err := time.Parse(time.RFC3339Nano, parts[0])
		if err != nil {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "cursor 无效")
		}
		filter.BeforeOccurredAt = &occurred
		filter.BeforePublicID = parts[1]
	}
	page, err := s.repository.ListTransactions(ctx, id, book, filter)
	if err != nil {
		return nil, err
	}
	rows, next := page.Items, page.Next
	out := &TransactionList{Summary: TransactionSummary{IncomeFen: page.IncomeFen, SpentFen: page.SpentFen}, Items: make([]TransactionResponse, len(rows))}
	for i := range rows {
		out.Items[i] = *transaction(&rows[i])
	}
	if next != "" {
		raw, err := json.Marshal(cursorToken{Position: next, Book: book, TransactionQuery: query})
		if err != nil {
			return nil, err
		}
		out.NextCursor = base64.RawURLEncoding.EncodeToString(raw)
	}
	return out, nil
}
func (s *service) GetTransaction(ctx context.Context, id uint, book, txID string) (*TransactionResponse, error) {
	v, err := s.repository.GetTransaction(ctx, id, book, txID)
	if err != nil {
		return nil, err
	}
	return transaction(v), nil
}
func (s *service) ListTrash(ctx context.Context, id uint, book string) ([]TransactionResponse, error) {
	rows, err := s.repository.ListDeletedTransactions(ctx, id, book)
	if err != nil {
		return nil, err
	}
	out := make([]TransactionResponse, len(rows))
	for i := range rows {
		out[i] = *transaction(&rows[i])
	}
	return out, nil
}
func (s *service) CreateTransaction(ctx context.Context, id uint, book, key, hash string, v TransactionRequest) (*TransactionResponse, error) {
	if v.CategoryID == "" && (v.Kind == "expense" || v.Kind == "income") && s.categoryMatcher != nil {
		categoryID, err := s.categoryMatcher.MatchCategory(ctx, id, book, v.Merchant)
		if err != nil {
			return nil, err
		}
		v.CategoryID = categoryID
	}
	input, err := request(v)
	if err != nil {
		return nil, err
	}
	row, err := s.repository.CreateTransaction(ctx, id, book, key, hash, input)
	if err != nil {
		return nil, err
	}
	return transaction(row), nil
}
func (s *service) UpdateTransaction(ctx context.Context, id uint, book, txID string, v TransactionRequest) (*TransactionResponse, error) {
	input, err := request(v)
	if err != nil {
		return nil, err
	}
	row, err := s.repository.UpdateTransaction(ctx, id, book, txID, input, v.Version)
	if err != nil {
		return nil, err
	}
	return transaction(row), nil
}
func (s *service) DeleteTransaction(ctx context.Context, id uint, book, txID string, version int64) error {
	return s.repository.DeleteTransaction(ctx, id, book, txID, version)
}
func (s *service) RestoreTransaction(ctx context.Context, id uint, book, txID string, version int64) (*TransactionResponse, error) {
	row, err := s.repository.RestoreTransaction(ctx, id, book, txID, version)
	if err != nil {
		return nil, err
	}
	return transaction(row), nil
}
