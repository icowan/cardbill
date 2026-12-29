package financeexportworker

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	repexport "github.com/icowan/cardbill/internal/repository/financeexport"
)

type ExportStorage interface {
	Put(ctx context.Context, objectKey string, content []byte) error
	Delete(ctx context.Context, objectKey string) error
}

const ArchiveFormatVersion = 2

type Worker struct {
	repository repexport.Repository
	storage    ExportStorage
	now        func() time.Time
}

type Option func(*Worker)

func WithClock(now func() time.Time) Option {
	return func(worker *Worker) {
		worker.now = now
	}
}

func New(repository repexport.Repository, storage ExportStorage, options ...Option) *Worker {
	worker := &Worker{repository: repository, storage: storage, now: time.Now}
	for _, option := range options {
		option(worker)
	}
	return worker
}

func NewWorker(repository repexport.Repository, storage ExportStorage, options ...Option) *Worker {
	return New(repository, storage, options...)
}

func (w *Worker) Process(ctx context.Context, exportID string) error {
	if exportID == "" {
		return errors.New("export id is required")
	}
	if w.repository == nil || w.storage == nil {
		return errors.New("export worker dependencies are required")
	}
	now := w.clockNow()
	task, err := w.repository.GetByID(ctx, exportID, now)
	if err != nil {
		return w.fail(ctx, exportID, now)
	}
	if task.Status != repexport.StatusPreparing {
		return nil
	}

	var snapshot *repexport.Snapshot
	switch task.Scope {
	case repexport.ScopeProfile:
		snapshot, err = w.repository.BuildProfile(ctx, task.AccountID)
	case repexport.ScopeBook:
		if task.BookID == nil {
			err = errors.New("book export task has no book")
		} else {
			snapshot, err = w.repository.BuildBookByID(ctx, task.AccountID, *task.BookID)
		}
	default:
		err = errors.New("unsupported export scope")
	}
	if err != nil {
		return w.fail(ctx, task.PublicID, now)
	}
	archive, err := BuildArchive(snapshot)
	if err != nil {
		return w.fail(ctx, task.PublicID, now)
	}
	objectKey := "exports/" + task.PublicID + ".zip"
	if err := w.storage.Put(ctx, objectKey, archive); err != nil {
		return w.fail(ctx, task.PublicID, now)
	}
	if err := w.repository.MarkReady(ctx, task.PublicID, objectKey, now); err != nil {
		return w.resolveReadyConflict(ctx, task.PublicID, objectKey, now)
	}
	return nil
}

func (w *Worker) resolveReadyConflict(ctx context.Context, exportID, objectKey string, now time.Time) error {
	current, err := w.repository.GetByID(ctx, exportID, now)
	if err != nil {
		return errors.New("export processing failed")
	}
	if current.Status == repexport.StatusReady {
		return nil
	}
	if current.Status != repexport.StatusPreparing {
		_ = w.storage.Delete(ctx, objectKey)
		return nil
	}

	failureErr := w.fail(ctx, exportID, now)
	current, err = w.repository.GetByID(ctx, exportID, now)
	if err != nil {
		return failureErr
	}
	if current.Status == repexport.StatusReady {
		return nil
	}
	if current.Status == repexport.StatusFailed || current.Status == repexport.StatusExpired {
		_ = w.storage.Delete(ctx, objectKey)
	}
	return failureErr
}

func (w *Worker) fail(ctx context.Context, exportID string, now time.Time) error {
	markErr := w.repository.MarkFailed(ctx, exportID, "导出归档生成失败", now)
	if markErr != nil {
		current, getErr := w.repository.GetByID(ctx, exportID, now)
		if getErr == nil && current.Status != repexport.StatusPreparing {
			return nil
		}
		return errors.New("export processing failed and status update failed")
	}
	return errors.New("export processing failed")
}

func (w *Worker) clockNow() time.Time {
	if w.now == nil {
		return time.Now().UTC()
	}
	return w.now().UTC()
}

func BuildArchive(snapshot *repexport.Snapshot) ([]byte, error) {
	if snapshot == nil {
		return nil, errors.New("export snapshot is required")
	}
	var files []archiveFile
	switch snapshot.Scope {
	case repexport.ScopeProfile:
		if snapshot.Profile == nil {
			return nil, errors.New("profile export snapshot is empty")
		}
		files = append(files,
			jsonFile("profile.json", snapshot.Profile),
			csvFile("profile.csv", profileCSV(snapshot.Profile)),
		)
	case repexport.ScopeBook:
		if snapshot.Book == nil {
			return nil, errors.New("book export snapshot is empty")
		}
		files = append(files,
			jsonFile("book.json", snapshot.Book),
			csvFile("accounts.csv", accountsCSV(snapshot.Book.Accounts)),
			csvFile("categories.csv", categoriesCSV(snapshot.Book.Categories)),
			jsonFile("merchant-rules.json", snapshot.Book.MerchantRules),
			csvFile("merchant-rules.csv", merchantRulesCSV(snapshot.Book.MerchantRules)),
			csvFile("transactions.csv", transactionsCSV(snapshot.Book.Transactions)),
			csvFile("budgets.csv", budgetsCSV(snapshot.Book.Budgets)),
			csvFile("goals.csv", goalsCSV(snapshot.Book.Goals)),
			csvFile("statements.csv", statementsCSV(snapshot.Book.Statements)),
			csvFile("liabilities.csv", liabilitiesCSV(snapshot.Book.Liabilities)),
			jsonFile("recurring-rules.json", snapshot.Book.RecurringRules),
			csvFile("recurring-rules.csv", recurringRulesCSV(snapshot.Book.RecurringRules)),
			jsonFile("recurring-occurrences.json", snapshot.Book.RecurringOccurrences),
			csvFile("recurring-occurrences.csv", recurringOccurrencesCSV(snapshot.Book.RecurringOccurrences)),
		)
	default:
		return nil, errors.New("unsupported export scope")
	}
	manifest := struct {
		FormatVersion int      `json:"formatVersion"`
		Scope         string   `json:"scope"`
		Files         []string `json:"files"`
	}{FormatVersion: ArchiveFormatVersion, Scope: snapshot.Scope, Files: make([]string, 0, len(files)+1)}
	manifest.Files = append(manifest.Files, "manifest.json")
	for _, file := range files {
		manifest.Files = append(manifest.Files, file.name)
	}
	files = append([]archiveFile{jsonFile("manifest.json", manifest)}, files...)

	var output bytes.Buffer
	archive := zip.NewWriter(&output)
	for _, file := range files {
		if err := file.write(archive); err != nil {
			_ = archive.Close()
			return nil, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

type archiveFile struct {
	name string
	data []byte
	err  error
}

func (f archiveFile) write(archive *zip.Writer) error {
	if f.err != nil {
		return f.err
	}
	header := &zip.FileHeader{Name: f.name, Method: zip.Deflate}
	header.SetModTime(time.Unix(0, 0).UTC())
	writer, err := archive.CreateHeader(header)
	if err != nil {
		return err
	}
	_, err = writer.Write(f.data)
	return err
}

func jsonFile(name string, value interface{}) archiveFile {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return archiveFile{name: name, err: err}
	}
	data = append(data, '\n')
	return archiveFile{name: name, data: data}
}

func csvFile(name string, rows [][]string) archiveFile {
	var output bytes.Buffer
	writer := csv.NewWriter(&output)
	for _, row := range rows {
		if err := writer.Write(row); err != nil {
			return archiveFile{name: name, err: err}
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return archiveFile{name: name, err: err}
	}
	return archiveFile{name: name, data: output.Bytes()}
}

func profileCSV(value *repexport.ProfileData) [][]string {
	return [][]string{
		{"id", "display_name", "status", "privacy_policy_version", "privacy_consented_at", "primary_goal", "onboarding_completed_at", "onboarding_path", "original_image_retention", "analytics_consent"},
		{value.ID, value.DisplayName, value.Status, value.PrivacyPolicyVersion, value.PrivacyConsentedAt, value.PrimaryGoal, value.OnboardingCompletedAt, value.OnboardingPath, value.Preferences.OriginalImageRetention, strconv.FormatBool(value.Preferences.AnalyticsConsent)},
	}
}

func accountsCSV(values []repexport.AccountData) [][]string {
	rows := [][]string{{"id", "name", "type", "institution", "include_in_net_worth", "balance_fen"}}
	for _, value := range values {
		rows = append(rows, []string{value.ID, value.Name, value.Type, value.Institution, strconv.FormatBool(value.IncludeInNetWorth), strconv.FormatInt(value.BalanceFen, 10)})
	}
	return rows
}

func categoriesCSV(values []repexport.CategoryData) [][]string {
	rows := [][]string{{"id", "name", "kind"}}
	for _, value := range values {
		rows = append(rows, []string{value.ID, value.Name, value.Kind})
	}
	return rows
}

func merchantRulesCSV(values []repexport.MerchantRuleData) [][]string {
	rows := [][]string{{"id", "merchant", "category_id", "priority", "enabled", "created_at", "updated_at"}}
	for _, value := range values {
		rows = append(rows, []string{value.ID, value.Merchant, value.CategoryID, strconv.Itoa(value.Priority), strconv.FormatBool(value.Enabled), value.CreatedAt, value.UpdatedAt})
	}
	return rows
}

func transactionsCSV(values []repexport.TransactionData) [][]string {
	rows := [][]string{{"id", "merchant", "note", "kind", "status", "amount_fen", "source_account_id", "destination_account_id", "category_id", "occurred_at", "created_at", "version"}}
	for _, value := range values {
		destination, category := "", ""
		if value.DestinationAccountID != nil {
			destination = *value.DestinationAccountID
		}
		if value.CategoryID != nil {
			category = *value.CategoryID
		}
		rows = append(rows, []string{value.ID, value.Merchant, value.Note, value.Kind, value.Status, strconv.FormatInt(value.AmountFen, 10), value.SourceAccountID, destination, category, value.OccurredAt, value.CreatedAt, strconv.FormatInt(value.Version, 10)})
	}
	return rows
}

func budgetsCSV(values []repexport.BudgetData) [][]string {
	rows := [][]string{{"id", "category", "period", "limit_fen"}}
	for _, value := range values {
		rows = append(rows, []string{value.ID, value.Category, value.Period, strconv.FormatInt(value.LimitFen, 10)})
	}
	return rows
}

func goalsCSV(values []repexport.GoalData) [][]string {
	rows := [][]string{{"id", "name", "target_fen", "saved_fen", "due_at"}}
	for _, value := range values {
		rows = append(rows, []string{value.ID, value.Name, strconv.FormatInt(value.TargetFen, 10), strconv.FormatInt(value.SavedFen, 10), value.DueAt})
	}
	return rows
}

func statementsCSV(values []repexport.StatementData) [][]string {
	rows := [][]string{{"id", "account_id", "period", "due_at", "opening_amount_fen", "total_fen", "paid_fen", "status", "version"}}
	for _, value := range values {
		rows = append(rows, []string{value.ID, value.AccountID, value.Period, value.DueAt, strconv.FormatInt(value.OpeningAmountFen, 10), strconv.FormatInt(value.TotalFen, 10), strconv.FormatInt(value.PaidFen, 10), value.Status, strconv.FormatInt(value.Version, 10)})
	}
	return rows
}

func liabilitiesCSV(values []repexport.LiabilityData) [][]string {
	rows := [][]string{{"id", "name", "balance_fen", "monthly_payment_fen", "next_due_at"}}
	for _, value := range values {
		rows = append(rows, []string{value.ID, value.Name, strconv.FormatInt(value.BalanceFen, 10), strconv.FormatInt(value.MonthlyPaymentFen, 10), value.NextDueAt})
	}
	return rows
}

func recurringRulesCSV(values []repexport.RecurringRuleData) [][]string {
	rows := [][]string{{"id", "kind", "frequency", "interval", "local_time", "weekday", "monthday", "timezone", "merchant", "amount_fen", "account_id", "category_id", "start_date", "end_date", "enabled", "next_occurrence_at", "created_at", "updated_at"}}
	for _, value := range values {
		weekday, monthday := "", ""
		if value.Weekday != nil {
			weekday = strconv.Itoa(*value.Weekday)
		}
		if value.Monthday != nil {
			monthday = strconv.Itoa(*value.Monthday)
		}
		rows = append(rows, []string{
			value.ID, value.Kind, value.Frequency, strconv.Itoa(value.Interval), value.LocalTime, weekday, monthday, value.Timezone,
			value.Merchant, strconv.FormatInt(value.AmountFen, 10), value.AccountID, value.CategoryID, value.StartDate, value.EndDate,
			strconv.FormatBool(value.Enabled), value.NextOccurrenceAt, value.CreatedAt, value.UpdatedAt,
		})
	}
	return rows
}

func recurringOccurrencesCSV(values []repexport.RecurringOccurrenceData) [][]string {
	rows := [][]string{{"id", "rule_id", "scheduled_at", "idempotency_key", "status", "version", "transaction_id", "confirmed_at", "skipped_at", "created_at", "updated_at"}}
	for _, value := range values {
		transactionID := ""
		if value.TransactionPublicID != nil {
			transactionID = *value.TransactionPublicID
		}
		rows = append(rows, []string{value.ID, value.RuleID, value.ScheduledAt, value.IdempotencyKey, value.Status, strconv.FormatInt(value.Version, 10), transactionID, value.ConfirmedAt, value.SkippedAt, value.CreatedAt, value.UpdatedAt})
	}
	return rows
}
