package financetimeline

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/mingzhang/model"
	"gorm.io/gorm"
)

const (
	EventTransaction         = "transaction"
	EventCreditCardStatement = "credit_card_statement"
	EventCreditCardRepayment = "credit_card_repayment"
	EventLiability           = "liability"
	EventRecurringOccurrence = "recurring_occurrence"
)

type Event struct {
	ID        string
	SourceID  string
	Type      string
	Kind      string
	Title     string
	Status    string
	Period    string
	AmountFen int64
	At        time.Time
	Actual    bool
	Scheduled bool
}

type Result struct {
	Timezone string
	Events   []Event
}

type Repository interface {
	ListCalendar(ctx context.Context, accountID uint, bookPublicID, month string) (*Result, error)
	ListTimeline(ctx context.Context, accountID uint, bookPublicID, from, to string, types []string) (*Result, error)
}

type repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) ListCalendar(ctx context.Context, accountID uint, bookPublicID, month string) (*Result, error) {
	book, location, err := r.authorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	from, to, err := monthBounds(month, location)
	if err != nil {
		return nil, err
	}
	events, err := r.listEvents(ctx, book.ID, from, to, eventFilter{})
	if err != nil {
		return nil, err
	}
	sortEvents(events, location)
	return &Result{Timezone: book.Timezone, Events: events}, nil
}

func (r *repository) ListTimeline(ctx context.Context, accountID uint, bookPublicID, fromValue, toValue string, types []string) (*Result, error) {
	book, location, err := r.authorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	from, to, err := timelineBounds(fromValue, toValue, location)
	if err != nil {
		return nil, err
	}
	filter, err := newEventFilter(types)
	if err != nil {
		return nil, err
	}
	events, err := r.listEvents(ctx, book.ID, from, to, filter)
	if err != nil {
		return nil, err
	}
	sortEvents(events, location)
	return &Result{Timezone: book.Timezone, Events: events}, nil
}

func (r *repository) authorizedBook(ctx context.Context, accountID uint, bookPublicID string) (*model.FinanceBook, *time.Location, error) {
	var book model.FinanceBook
	err := r.db.WithContext(ctx).
		Select("finance_books.*").
		Joins("JOIN finance_book_members ON finance_book_members.book_id=finance_books.id AND finance_book_members.account_id=?", accountID).
		Where("finance_books.public_id=? AND finance_book_members.role IN ?", bookPublicID, []string{"owner", "editor", "viewer"}).
		First(&book).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil, encode.NewFinanceError(encode.FinanceForbidden, "无权访问该账本")
	}
	if err != nil {
		return nil, nil, err
	}
	location, err := time.LoadLocation(book.Timezone)
	if err != nil {
		return nil, nil, encode.NewFinanceError(encode.FinanceValidation, "账本时区无效")
	}
	return &book, location, nil
}

type eventFilter struct {
	types         map[string]bool
	actualOnly    bool
	scheduledOnly bool
}

func newEventFilter(values []string) (eventFilter, error) {
	filter := eventFilter{}
	for _, value := range values {
		for _, item := range strings.Split(value, ",") {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			switch item {
			case "actual":
				filter.actualOnly = true
			case "scheduled":
				filter.scheduledOnly = true
			case EventTransaction, "transactions":
				filter.addType(EventTransaction)
			case EventCreditCardStatement, "statement", "statements":
				filter.addType(EventCreditCardStatement)
			case EventCreditCardRepayment, "repayment", "repayments":
				filter.addType(EventCreditCardRepayment)
			case EventLiability, "liabilities", "loan", "loans":
				filter.addType(EventLiability)
			case EventRecurringOccurrence, "recurring", "recurring_occurrences":
				filter.addType(EventRecurringOccurrence)
			default:
				return eventFilter{}, encode.NewFinanceError(encode.FinanceValidation, "types 包含不支持的事件类型")
			}
		}
	}
	return filter, nil
}

func (f *eventFilter) addType(value string) {
	if f.types == nil {
		f.types = make(map[string]bool)
	}
	f.types[value] = true
}

func (f eventFilter) includes(event Event) bool {
	if f.actualOnly && !event.Actual {
		return false
	}
	if f.scheduledOnly && !event.Scheduled {
		return false
	}
	return len(f.types) == 0 || f.types[event.Type]
}

func (r *repository) listEvents(ctx context.Context, bookID uint, from, to time.Time, filter eventFilter) ([]Event, error) {
	events := make([]Event, 0)

	var transactions []model.FinanceTransaction
	if err := r.db.WithContext(ctx).
		Where("book_id=? AND deleted_at IS NULL AND occurred_at>=? AND occurred_at<?", bookID, from.UTC(), to.UTC()).
		Order("occurred_at, public_id").Find(&transactions).Error; err != nil {
		return nil, err
	}
	for _, transaction := range transactions {
		event := Event{ID: eventID(EventTransaction, transaction.PublicID), SourceID: transaction.PublicID, Type: EventTransaction, Kind: transaction.Kind, Title: transaction.Merchant, Status: transaction.Status, AmountFen: transaction.AmountFen, At: transaction.OccurredAt.UTC(), Actual: true}
		if filter.includes(event) {
			events = append(events, event)
		}
	}

	var statements []model.FinanceCreditCardStatement
	if err := r.db.WithContext(ctx).
		Where("book_id=? AND due_at>=? AND due_at<?", bookID, from.UTC(), to.UTC()).
		Order("due_at, public_id").Find(&statements).Error; err != nil {
		return nil, err
	}
	for _, statement := range statements {
		remaining := statement.TotalFen - statement.PaidFen
		if remaining < 0 {
			remaining = 0
		}
		event := Event{ID: eventID(EventCreditCardStatement, statement.PublicID), SourceID: statement.PublicID, Type: EventCreditCardStatement, Title: "信用卡账单", Status: statement.Status, Period: statement.Period, AmountFen: remaining, At: statement.DueAt.UTC(), Scheduled: true}
		if filter.includes(event) {
			events = append(events, event)
		}
	}

	// Prefer the live transaction when both event types are requested.
	// Repayment-only filters still expose the original repayment event.
	includeTransactions := filter.includes(Event{Type: EventTransaction, Actual: true})
	var repayments []model.FinanceStatementRepayment
	if err := r.db.WithContext(ctx).
		Where("book_id=? AND occurred_at>=? AND occurred_at<?", bookID, from.UTC(), to.UTC()).
		Where(`NOT EXISTS (SELECT 1 FROM finance_repayment_links l
 JOIN finance_transactions t ON t.id=l.transaction_id AND t.book_id=l.book_id
 WHERE l.book_id=finance_statement_repayments.book_id AND l.statement_repayment_id=finance_statement_repayments.id
 AND (? OR t.deleted_at IS NOT NULL))`, includeTransactions).
		Order("occurred_at, public_id").Find(&repayments).Error; err != nil {
		return nil, err
	}
	for _, repayment := range repayments {
		event := Event{ID: eventID(EventCreditCardRepayment, repayment.PublicID), SourceID: repayment.PublicID, Type: EventCreditCardRepayment, Title: "信用卡还款", AmountFen: repayment.AmountFen, At: repayment.OccurredAt.UTC(), Actual: true}
		if filter.includes(event) {
			events = append(events, event)
		}
	}

	var liabilities []model.FinanceLiability
	if err := r.db.WithContext(ctx).
		Where("book_id=? AND next_due_at>=? AND next_due_at<?", bookID, from.UTC(), to.UTC()).
		Order("next_due_at, public_id").Find(&liabilities).Error; err != nil {
		return nil, err
	}
	for _, liability := range liabilities {
		event := Event{ID: eventID(EventLiability, liability.PublicID), SourceID: liability.PublicID, Type: EventLiability, Title: liability.Name, AmountFen: liability.MonthlyPaymentFen, At: liability.NextDueAt.UTC(), Scheduled: true}
		if filter.includes(event) {
			events = append(events, event)
		}
	}

	type recurringOccurrence struct {
		PublicID    string
		Kind        string
		Merchant    string
		AmountFen   int64
		ScheduledAt time.Time
		Status      string
	}
	var occurrences []recurringOccurrence
	if err := r.db.WithContext(ctx).
		Table("finance_recurring_occurrences AS occurrence").
		Select("occurrence.public_id, occurrence.scheduled_at, occurrence.status, rule.kind, rule.merchant, rule.amount_fen").
		Joins("JOIN finance_recurring_rules AS rule ON rule.id = occurrence.rule_id").
		Where("occurrence.book_id = ? AND occurrence.status = ? AND occurrence.scheduled_at >= ? AND occurrence.scheduled_at < ?", bookID, "pending", from.UTC(), to.UTC()).
		Order("occurrence.scheduled_at, occurrence.public_id").
		Find(&occurrences).Error; err != nil {
		return nil, err
	}
	for _, occurrence := range occurrences {
		event := Event{
			ID:        eventID(EventRecurringOccurrence, occurrence.PublicID),
			SourceID:  occurrence.PublicID,
			Type:      EventRecurringOccurrence,
			Kind:      occurrence.Kind,
			Title:     occurrence.Merchant,
			Status:    occurrence.Status,
			AmountFen: occurrence.AmountFen,
			At:        occurrence.ScheduledAt.UTC(),
			Scheduled: true,
		}
		if filter.includes(event) {
			events = append(events, event)
		}
	}
	return events, nil
}

func eventID(eventType, sourceID string) string {
	return eventType + ":" + sourceID
}

func sortEvents(events []Event, location *time.Location) {
	sort.SliceStable(events, func(i, j int) bool {
		left, right := events[i], events[j]
		leftDate := left.At.In(location).Format("2006-01-02")
		rightDate := right.At.In(location).Format("2006-01-02")
		if leftDate != rightDate {
			return leftDate < rightDate
		}
		if !left.At.Equal(right.At) {
			return left.At.Before(right.At)
		}
		if left.Type != right.Type {
			return left.Type < right.Type
		}
		return left.SourceID < right.SourceID
	})
}

func monthBounds(value string, location *time.Location) (time.Time, time.Time, error) {
	parsed, err := time.ParseInLocation("2006-01", value, location)
	if err != nil || parsed.Format("2006-01") != value {
		return time.Time{}, time.Time{}, encode.NewFinanceError(encode.FinanceValidation, "month 必须是 YYYY-MM")
	}
	start := time.Date(parsed.Year(), parsed.Month(), 1, 0, 0, 0, 0, location)
	return start, start.AddDate(0, 1, 0), nil
}

func timelineBounds(fromValue, toValue string, location *time.Location) (time.Time, time.Time, error) {
	from, err := parseTimelineBound(fromValue, location, false)
	if err != nil {
		return time.Time{}, time.Time{}, encode.NewFinanceError(encode.FinanceValidation, "from 必须是日期或 ISO 8601")
	}
	to, err := parseTimelineBound(toValue, location, true)
	if err != nil {
		return time.Time{}, time.Time{}, encode.NewFinanceError(encode.FinanceValidation, "to 必须是日期或 ISO 8601")
	}
	if !from.Before(to) {
		return time.Time{}, time.Time{}, encode.NewFinanceError(encode.FinanceValidation, "from 必须早于 to")
	}
	return from, to, nil
}

func parseTimelineBound(value string, location *time.Location, end bool) (time.Time, error) {
	if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return parsed, nil
	}
	parsed, err := time.ParseInLocation("2006-01-02", value, location)
	if err != nil {
		return time.Time{}, err
	}
	if end {
		return parsed.AddDate(0, 0, 1), nil
	}
	return parsed, nil
}
