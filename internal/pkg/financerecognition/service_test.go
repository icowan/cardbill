package financerecognition

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/go-kit/log"
	"github.com/gorilla/mux"
	"github.com/icowan/cardbill/internal/encode"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
	"github.com/icowan/cardbill/internal/repository/financeingestion"
	"github.com/icowan/cardbill/internal/repository/types"
	recognitionservice "github.com/icowan/cardbill/internal/services/financerecognition"
	"github.com/icowan/cardbill/internal/services/financestorage"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const (
	testRouteBookID  = "11111111-1111-7111-8111-111111111111"
	testRouteJobID   = "22222222-2222-7222-8222-222222222222"
	testRouteDraftID = "33333333-3333-7333-8333-333333333333"
)

func TestServiceCreateJobAcceptsChineseClipboardTextAndUsesPreferenceRetention(t *testing.T) {
	for _, test := range []struct {
		name      string
		retention recognitionservice.RetentionPreference
		duration  time.Duration
	}{
		{name: "delete after processing", retention: recognitionservice.RetentionDeleteAfterProcessing, duration: recognitionservice.RetentionFailureDuration},
		{name: "keep 30 days", retention: recognitionservice.RetentionKeep30Days, duration: recognitionservice.RetentionKeepDuration},
	} {
		t.Run(test.name, func(t *testing.T) {
			world := newRecognitionServiceWorld(t, test.retention)
			text := "支付宝消费通知：星巴克 32.50 元，时间 2026-08-05 09:30"
			createdAt := time.Now().UTC()
			response, err := world.service.CreateJob(context.Background(), 1, "book-a", CreateInput{Source: "clipboard", Text: text, MIMEType: "text/csv"})
			require.NoError(t, err)
			require.Equal(t, string(types.FinanceIngestionJobKindRecognition), response.Kind)
			require.Equal(t, "clipboard", response.Source)
			require.NotEmpty(t, response.CreatedAt)
			require.NotEmpty(t, response.UpdatedAt)

			job, err := world.repository.GetJob(context.Background(), 1, "book-a", response.ID)
			require.NoError(t, err)
			file, err := world.storage.Open(context.Background(), 1, 1, job.StorageKey)
			require.NoError(t, err)
			content, err := io.ReadAll(file)
			require.NoError(t, err)
			require.NoError(t, file.Close())
			require.Equal(t, text, string(content))

			var object types.FinanceIngestionObject
			require.NoError(t, world.db.Where("storage_key = ?", job.StorageKey).First(&object).Error)
			require.Equal(t, "text/plain", object.MIMEType)
			require.NotNil(t, object.ExpiresAt)
			require.WithinDuration(t, createdAt.Add(test.duration), *object.ExpiresAt, 3*time.Second)
		})
	}
}

func TestServiceListsOnlyRecognitionJobsByStatusesAndLimit(t *testing.T) {
	world := newRecognitionServiceWorld(t, recognitionservice.RetentionDeleteAfterProcessing)
	first, err := world.repository.CreateJob(context.Background(), 1, "book-a", financeingestion.CreateJobInput{Kind: types.FinanceIngestionJobKindRecognition, Source: types.FinanceIngestionJobSourceClipboard})
	require.NoError(t, err)
	second, err := world.repository.CreateJob(context.Background(), 1, "book-a", financeingestion.CreateJobInput{Kind: types.FinanceIngestionJobKindRecognition, Source: types.FinanceIngestionJobSourceCamera})
	require.NoError(t, err)
	_, err = world.repository.CreateJob(context.Background(), 1, "book-a", financeingestion.CreateJobInput{Kind: types.FinanceIngestionJobKindImport})
	require.NoError(t, err)
	require.NoError(t, world.db.Model(&types.FinanceIngestionJob{}).Where("public_id = ?", first.PublicID).Updates(map[string]any{"status": types.FinanceIngestionJobStatusFailed, "error_code": "provider_timeout", "error_message": "识别超时"}).Error)

	failed, err := world.service.ListJobs(context.Background(), 1, "book-a", ListJobsRequest{Statuses: []string{"failed"}, Limit: 50})
	require.NoError(t, err)
	require.Len(t, failed, 1)
	require.Equal(t, first.PublicID, failed[0].ID)
	require.Equal(t, "clipboard", failed[0].Source)
	require.Equal(t, &JobErrorResponse{Code: "provider_timeout", Message: "识别超时"}, failed[0].Error)

	latest, err := world.service.ListJobs(context.Background(), 1, "book-a", ListJobsRequest{Limit: 1})
	require.NoError(t, err)
	require.Len(t, latest, 1)
	require.Equal(t, second.PublicID, latest[0].ID)
	_, err = world.service.ListJobs(context.Background(), 1, "book-a", ListJobsRequest{Statuses: []string{"unknown"}, Limit: 20})
	require.Equal(t, encode.FinanceValidation, encode.AsFinanceError(err).Code)
	_, err = world.service.ListJobs(context.Background(), 2, "book-a", ListJobsRequest{Limit: 20})
	require.Equal(t, encode.FinanceForbidden, encode.AsFinanceError(err).Code)
}

func TestServiceRejectsMismatchedRecognitionSource(t *testing.T) {
	world := newRecognitionServiceWorld(t, recognitionservice.RetentionDeleteAfterProcessing)
	_, err := world.service.CreateJob(context.Background(), 1, "book-a", CreateInput{Source: "camera", Text: "消费通知"})
	require.Equal(t, encode.FinanceValidation, encode.AsFinanceError(err).Code)
	_, err = world.service.CreateJob(context.Background(), 1, "book-a", CreateInput{Source: "clipboard", MIMEType: "image/png", Data: minimalPNGFixture(t)})
	require.Equal(t, encode.FinanceValidation, encode.AsFinanceError(err).Code)
}

func TestServiceAcceptsCameraMIMEParameters(t *testing.T) {
	world := newRecognitionServiceWorld(t, recognitionservice.RetentionDeleteAfterProcessing)

	created, err := world.service.CreateJob(context.Background(), 1, "book-a", CreateInput{
		Source:   "camera",
		MIMEType: "Image/JPEG; charset=binary",
		Data:     []byte{0xff, 0xd8, 0xff, 0xd9},
	})

	require.NoError(t, err)
	require.Equal(t, string(types.FinanceIngestionJobSourceCamera), created.Source)
}

func TestServiceDefaultsRecognitionSourceForLegacyClients(t *testing.T) {
	world := newRecognitionServiceWorld(t, recognitionservice.RetentionDeleteAfterProcessing)

	clipboard, err := world.service.CreateJob(context.Background(), 1, "book-a", CreateInput{Text: "支付宝消费通知"})
	require.NoError(t, err)
	require.Equal(t, string(types.FinanceIngestionJobSourceClipboard), clipboard.Source)

	screenshot, err := world.service.CreateJob(context.Background(), 1, "book-a", CreateInput{MIMEType: "image/png", Data: minimalPNGFixture(t)})
	require.NoError(t, err)
	require.Equal(t, string(types.FinanceIngestionJobSourceScreenshot), screenshot.Source)
}

func TestServiceRejectsUnauthorizedCreateAndCancel(t *testing.T) {
	world := newRecognitionServiceWorld(t, recognitionservice.RetentionDeleteAfterProcessing)
	_, err := world.service.CreateJob(context.Background(), 2, "book-a", CreateInput{Text: "消费通知"})
	financeErr := encode.AsFinanceError(err)
	require.Equal(t, encode.FinanceForbidden, financeErr.Code)

	created, err := world.service.CreateJob(context.Background(), 1, "book-a", CreateInput{Text: "消费通知"})
	require.NoError(t, err)
	_, err = world.service.CancelJob(context.Background(), 2, "book-a", created.ID)
	financeErr = encode.AsFinanceError(err)
	require.Equal(t, encode.FinanceForbidden, financeErr.Code)
	current, err := world.repository.GetJob(context.Background(), 1, "book-a", created.ID)
	require.NoError(t, err)
	require.Equal(t, types.FinanceIngestionJobStatusQueued, current.Status)

	cancelled, err := world.service.CancelJob(context.Background(), 1, "book-a", created.ID)
	require.NoError(t, err)
	require.Equal(t, string(types.FinanceIngestionJobStatusCancelled), cancelled.Status)
}

func TestServiceConfirmUsesSelectedDraftsAndIdempotencyKey(t *testing.T) {
	world := newRecognitionServiceWorld(t, recognitionservice.RetentionDeleteAfterProcessing)
	job, err := world.repository.CreateJob(context.Background(), 1, "book-a", financeingestion.CreateJobInput{Kind: types.FinanceIngestionJobKindRecognition})
	require.NoError(t, err)
	now := time.Now().UTC()
	leased, err := world.repository.LeaseJobsByKind(context.Background(), types.FinanceIngestionJobKindRecognition, "worker-1", now, now.Add(time.Minute), 1)
	require.NoError(t, err)
	require.Len(t, leased, 1)
	selected, err := world.repository.CreateDraft(context.Background(), 1, "book-a", job.PublicID, "worker-1", financeingestion.DraftInput{
		Kind:             types.FinanceTransactionKindExpense,
		Merchant:         "咖啡店",
		AmountFen:        1250,
		OccurredAt:       &now,
		AccountPublicID:  "account-a",
		CategoryPublicID: "category-a",
		ConfidenceBPS:    4200,
		DuplicateOf:      stringPointer("existing-transaction"),
		Selected:         true,
	})
	require.NoError(t, err)
	_, err = world.repository.CreateDraft(context.Background(), 1, "book-a", job.PublicID, "worker-1", financeingestion.DraftInput{
		Kind:             types.FinanceTransactionKindExpense,
		Merchant:         "另一商户",
		AmountFen:        900,
		OccurredAt:       &now,
		AccountPublicID:  "account-a",
		CategoryPublicID: "category-a",
		ConfidenceBPS:    1000,
		Selected:         false,
	})
	require.NoError(t, err)
	require.NoError(t, world.repository.MarkJobNeedsReview(context.Background(), 1, "book-a", job.PublicID, "worker-1", now.Add(30*time.Second)))

	first, err := world.service.Confirm(context.Background(), 1, "book-a", job.PublicID, ConfirmRequest{DraftIDs: []string{selected.PublicID}})
	require.NoError(t, err)
	require.Equal(t, string(types.FinanceIngestionJobStatusCompleted), first.Job.Status)
	require.Len(t, first.Transactions, 1)
	require.Equal(t, selected.Merchant, first.Transactions[0].Merchant)

	second, err := world.service.Confirm(context.Background(), 1, "book-a", job.PublicID, ConfirmRequest{DraftIDs: []string{selected.PublicID}})
	require.NoError(t, err)
	require.Equal(t, first.Transactions, second.Transactions)
	require.Len(t, world.ledger.created, 1)
	require.Equal(t, []string{job.PublicID + ":" + selected.PublicID, job.PublicID + ":" + selected.PublicID}, world.ledger.calls)
	require.Equal(t, []bool{false, true}, world.ledger.validationModes)
	require.Equal(t, "category-a", world.ledger.inputs[job.PublicID+":"+selected.PublicID].CategoryID)
	require.Equal(t, "expense", world.ledger.inputs[job.PublicID+":"+selected.PublicID].Kind)

	_, err = world.service.Confirm(context.Background(), 2, "book-a", job.PublicID, ConfirmRequest{DraftIDs: []string{selected.PublicID}})
	financeErr := encode.AsFinanceError(err)
	require.Equal(t, encode.FinanceForbidden, financeErr.Code)
	require.Len(t, world.ledger.created, 1)
}

func TestLedgerInputValidatesFieldsForEveryTransactionKind(t *testing.T) {
	now := time.Date(2026, 8, 5, 1, 0, 0, 0, time.UTC)
	tests := []struct {
		name  string
		draft types.FinanceIngestionDraft
	}{
		{name: "expense", draft: types.FinanceIngestionDraft{Kind: types.FinanceTransactionKindExpense, Merchant: "商户", AmountFen: 100, OccurredAt: &now, AccountPublicID: "account-a", CategoryPublicID: "category-a"}},
		{name: "income", draft: types.FinanceIngestionDraft{Kind: types.FinanceTransactionKindIncome, Merchant: "工资", AmountFen: 100, OccurredAt: &now, AccountPublicID: "account-a", CategoryPublicID: "category-income"}},
		{name: "refund", draft: types.FinanceIngestionDraft{Kind: types.FinanceTransactionKindRefund, Merchant: "退款", AmountFen: 100, OccurredAt: &now, AccountPublicID: "account-a", CategoryPublicID: "category-a"}},
		{name: "transfer", draft: types.FinanceIngestionDraft{Kind: types.FinanceTransactionKindTransfer, Merchant: "转账", AmountFen: 100, OccurredAt: &now, AccountPublicID: "account-a", DestinationAccountPublicID: "account-b"}},
		{name: "repayment", draft: types.FinanceIngestionDraft{Kind: types.FinanceTransactionKindRepayment, Merchant: "还款", AmountFen: 100, OccurredAt: &now, AccountPublicID: "account-a", DestinationAccountPublicID: "account-credit", StatementPublicID: "statement-a"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input, err := ledgerInput(test.draft)
			require.NoError(t, err)
			require.Equal(t, string(test.draft.Kind), input.Kind)
			require.Equal(t, test.draft.StatementPublicID, input.StatementID)
		})
	}

	invalid := []types.FinanceIngestionDraft{
		{Kind: types.FinanceTransactionKindExpense, Merchant: "商户", AmountFen: 100, OccurredAt: &now, AccountPublicID: "account-a"},
		{Kind: types.FinanceTransactionKindIncome, Merchant: "工资", AmountFen: 100, OccurredAt: &now, CategoryPublicID: "category-income"},
		{Kind: types.FinanceTransactionKindRefund, Merchant: "退款", AmountFen: 100, OccurredAt: &now, AccountPublicID: "account-a"},
		{Kind: types.FinanceTransactionKindTransfer, Merchant: "转账", AmountFen: 100, OccurredAt: &now, AccountPublicID: "account-a", DestinationAccountPublicID: "account-a"},
		{Kind: types.FinanceTransactionKindRepayment, Merchant: "还款", AmountFen: 100, OccurredAt: &now, AccountPublicID: "account-a"},
	}
	for _, draft := range invalid {
		_, err := ledgerInput(draft)
		financeErr := encode.AsFinanceError(err)
		require.Equal(t, encode.FinanceValidation, financeErr.Code)
	}
}

func TestServiceConfirmValidatesAllSelectedDraftsBeforeWriting(t *testing.T) {
	world := newRecognitionServiceWorld(t, recognitionservice.RetentionDeleteAfterProcessing)
	job, err := world.repository.CreateJob(context.Background(), 1, "book-a", financeingestion.CreateJobInput{Kind: types.FinanceIngestionJobKindRecognition})
	require.NoError(t, err)
	now := time.Now().UTC()
	leased, err := world.repository.LeaseJobsByKind(context.Background(), types.FinanceIngestionJobKindRecognition, "worker-1", now, now.Add(time.Minute), 1)
	require.NoError(t, err)
	require.Len(t, leased, 1)
	_, err = world.repository.CreateDraft(context.Background(), 1, "book-a", job.PublicID, "worker-1", financeingestion.DraftInput{Kind: types.FinanceTransactionKindExpense, Merchant: "有效草稿", AmountFen: 100, OccurredAt: &now, AccountPublicID: "account-a", CategoryPublicID: "category-a", Selected: true})
	require.NoError(t, err)
	_, err = world.repository.CreateDraft(context.Background(), 1, "book-a", job.PublicID, "worker-1", financeingestion.DraftInput{Kind: types.FinanceTransactionKindExpense, Merchant: "缺分类草稿", AmountFen: 200, OccurredAt: &now, AccountPublicID: "account-a", Selected: true})
	require.NoError(t, err)
	require.NoError(t, world.repository.MarkJobNeedsReview(context.Background(), 1, "book-a", job.PublicID, "worker-1", now.Add(30*time.Second)))

	_, err = world.service.Confirm(context.Background(), 1, "book-a", job.PublicID, ConfirmRequest{})
	require.Equal(t, encode.FinanceValidation, encode.AsFinanceError(err).Code)
	require.Empty(t, world.ledger.calls)
	require.Empty(t, world.ledger.validationModes)
}

func TestServiceRunsBatchLedgerValidationBeforeAnyWrite(t *testing.T) {
	world := newRecognitionServiceWorld(t, recognitionservice.RetentionDeleteAfterProcessing)
	job, err := world.repository.CreateJob(context.Background(), 1, "book-a", financeingestion.CreateJobInput{Kind: types.FinanceIngestionJobKindRecognition})
	require.NoError(t, err)
	now := time.Now().UTC()
	_, err = world.repository.LeaseJobsByKind(context.Background(), types.FinanceIngestionJobKindRecognition, "worker-1", now, now.Add(time.Minute), 1)
	require.NoError(t, err)
	for _, merchant := range []string{"第一笔", "第二笔"} {
		_, err = world.repository.CreateDraft(context.Background(), 1, "book-a", job.PublicID, "worker-1", financeingestion.DraftInput{Kind: types.FinanceTransactionKindExpense, Merchant: merchant, AmountFen: 100, OccurredAt: &now, AccountPublicID: "account-a", CategoryPublicID: "category-a", Selected: true})
		require.NoError(t, err)
	}
	require.NoError(t, world.repository.MarkJobNeedsReview(context.Background(), 1, "book-a", job.PublicID, "worker-1", now.Add(30*time.Second)))
	world.ledger.validationError = encode.NewFinanceError(encode.FinanceValidation, "第二笔分类类型无效")

	_, err = world.service.Confirm(context.Background(), 1, "book-a", job.PublicID, ConfirmRequest{})
	require.Equal(t, encode.FinanceValidation, encode.AsFinanceError(err).Code)
	require.Equal(t, []bool{false}, world.ledger.validationModes)
	require.Empty(t, world.ledger.calls)
}

func TestServiceDisabledReturnsFeatureUnavailable(t *testing.T) {
	service := NewService(nil, nil, nil, nil, nil, WithEnabled(false))
	_, err := service.CreateJob(context.Background(), 1, "book-a", CreateInput{Text: "消费通知"})
	financeErr := encode.AsFinanceError(err)
	require.Equal(t, encode.FinanceFeatureUnavailable, financeErr.Code)
}

func TestRecognitionHTTPPreservesBookResolverForbidden(t *testing.T) {
	world := newRecognitionServiceWorldWithResolver(t, recognitionservice.RetentionDeleteAfterProcessing, forbiddenBookResolver{})
	router := mux.NewRouter()
	RegisterRoutes(router, MakeEndpoints(world.service), withTestAccount(1))
	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{name: "create", method: http.MethodPost, path: "/books/" + testRouteBookID + "/recognition/jobs", body: `{"text":"消费通知"}`},
		{name: "get", method: http.MethodGet, path: "/books/" + testRouteBookID + "/recognition/jobs/" + testRouteJobID},
		{name: "update draft with mini program compatible put", method: http.MethodPut, path: "/books/" + testRouteBookID + "/recognition/jobs/" + testRouteJobID + "/drafts/" + testRouteDraftID, body: `{"version":1}`},
		{name: "confirm", method: http.MethodPost, path: "/books/" + testRouteBookID + "/recognition/jobs/" + testRouteJobID + "/confirm", body: `{}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			if test.body != "" {
				request.Header.Set("Content-Type", "application/json")
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			require.Equal(t, http.StatusForbidden, response.Code)
			var envelope struct {
				ErrorCode string `json:"errorCode"`
			}
			require.NoError(t, json.NewDecoder(response.Body).Decode(&envelope))
			require.Equal(t, string(encode.FinanceForbidden), envelope.ErrorCode)
		})
	}
}

func TestRecognitionHTTPUsesExplicitAccountAndPlainClipboardText(t *testing.T) {
	world := newRecognitionServiceWorld(t, recognitionservice.RetentionDeleteAfterProcessing)
	router := mux.NewRouter()
	RegisterRoutes(router, MakeEndpoints(world.service), withTestAccount(1))
	request := httptest.NewRequest(http.MethodPost, "/books/"+testRouteBookID+"/recognition/jobs", strings.NewReader(`{"source":"clipboard","clipboardText":"微信支付：便利店 12.00 元"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	require.Equal(t, http.StatusOK, response.Code)
	var envelope struct {
		Success bool `json:"success"`
		Data    struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&envelope))
	require.True(t, envelope.Success)
	require.NotEmpty(t, envelope.Data.ID)

	job, err := world.repository.GetJob(context.Background(), 1, testRouteBookID, envelope.Data.ID)
	require.NoError(t, err)
	require.Equal(t, types.FinanceIngestionJobSourceClipboard, job.Source)
	var object types.FinanceIngestionObject
	require.NoError(t, world.db.Where("storage_key = ?", job.StorageKey).First(&object).Error)
	require.Equal(t, "text/plain", object.MIMEType)

	unauthenticatedRouter := mux.NewRouter()
	RegisterRoutes(unauthenticatedRouter, MakeEndpoints(world.service), func(next http.Handler) http.Handler { return next })
	unauthenticatedResponse := httptest.NewRecorder()
	unauthenticatedRouter.ServeHTTP(unauthenticatedResponse, httptest.NewRequest(http.MethodGet, "/books/"+testRouteBookID+"/recognition/jobs/"+testRouteJobID, nil))
	require.Equal(t, http.StatusUnauthorized, unauthenticatedResponse.Code)
}

func TestRecognitionHTTPListsJobsWithCommaSeparatedStatuses(t *testing.T) {
	world := newRecognitionServiceWorld(t, recognitionservice.RetentionDeleteAfterProcessing)
	created, err := world.service.CreateJob(context.Background(), 1, testRouteBookID, CreateInput{Source: "clipboard", Text: "消费通知"})
	require.NoError(t, err)
	router := mux.NewRouter()
	RegisterRoutes(router, MakeEndpoints(world.service), withTestAccount(1))
	request := httptest.NewRequest(http.MethodGet, "/books/"+testRouteBookID+"/recognition/jobs?statuses=queued,failed&limit=1", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	require.Equal(t, http.StatusOK, response.Code)
	var envelope struct {
		Data []JobSummaryResponse `json:"data"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&envelope))
	require.Len(t, envelope.Data, 1)
	require.Equal(t, created.ID, envelope.Data[0].ID)
	require.Equal(t, "clipboard", envelope.Data[0].Source)

	invalid := httptest.NewRecorder()
	router.ServeHTTP(invalid, httptest.NewRequest(http.MethodGet, "/books/"+testRouteBookID+"/recognition/jobs?limit=51", nil))
	require.Equal(t, http.StatusBadRequest, invalid.Code)
}

func TestRecognitionHTTPAcceptsMultipartReceipt(t *testing.T) {
	world := newRecognitionServiceWorld(t, recognitionservice.RetentionDeleteAfterProcessing)
	router := mux.NewRouter()
	RegisterRoutes(router, MakeEndpoints(world.service), withTestAccount(1))
	for _, test := range []struct {
		name     string
		filename string
		data     []byte
	}{
		{name: "jpeg", filename: "receipt.jpg", data: []byte{0xff, 0xd8, 0xff, 0xd9}},
		{name: "png", filename: "receipt.png", data: minimalPNGFixture(t)},
		{name: "pdf", filename: "receipt.pdf", data: []byte("%PDF-1.7\n")},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := postGenericMultipartReceipt(t, router, test.filename, test.data)
			require.Equal(t, http.StatusOK, response.Code)
			var envelope struct {
				Success bool `json:"success"`
				Data    struct {
					ID string `json:"id"`
				} `json:"data"`
			}
			require.NoError(t, json.NewDecoder(response.Body).Decode(&envelope))
			require.True(t, envelope.Success)
			require.NotEmpty(t, envelope.Data.ID)
		})
	}
	require.Equal(t, http.StatusBadRequest, postGenericMultipartReceipt(t, router, "receipt.bin", []byte("not a supported receipt")).Code)
	require.Equal(t, http.StatusBadRequest, postMultipartWithDeclaredMIME(t, router, "receipt.bin", "image/png", minimalPNGFixture(t)).Code)
}

func postGenericMultipartReceipt(t *testing.T, router http.Handler, filename string, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	file, err := writer.CreateFormFile("file", filename)
	require.NoError(t, err)
	_, err = file.Write(data)
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	request := httptest.NewRequest(http.MethodPost, "/books/"+testRouteBookID+"/recognition/jobs", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func postMultipartWithDeclaredMIME(t *testing.T, router http.Handler, filename, declaredMIME string, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", `form-data; name="file"; filename="`+filename+`"`)
	header.Set("Content-Type", declaredMIME)
	file, err := writer.CreatePart(header)
	require.NoError(t, err)
	_, err = file.Write(data)
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	request := httptest.NewRequest(http.MethodPost, "/books/"+testRouteBookID+"/recognition/jobs", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func minimalPNGFixture(t *testing.T) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=")
	require.NoError(t, err)
	return data
}

func TestRecognitionLoggingDoesNotRecordClipboardText(t *testing.T) {
	world := newRecognitionServiceWorld(t, recognitionservice.RetentionDeleteAfterProcessing)
	var output bytes.Buffer
	logged := NewLogging(log.NewLogfmtLogger(&output))(world.service)
	secret := "PRIVATE-CLIPBOARD-CONTENT"
	_, err := logged.CreateJob(context.Background(), 1, "book-a", CreateInput{Text: secret})
	require.NoError(t, err)
	require.NotContains(t, output.String(), secret)
}

type recognitionServiceWorld struct {
	db         *gorm.DB
	repository financeingestion.Repository
	storage    financestorage.Service
	service    Service
	ledger     *idempotentLedger
}

func newRecognitionServiceWorld(t *testing.T, retention recognitionservice.RetentionPreference) recognitionServiceWorld {
	return newRecognitionServiceWorldWithResolver(t, retention, fakeBookResolver{})
}

func newRecognitionServiceWorldWithResolver(t *testing.T, retention recognitionservice.RetentionPreference, resolver BookResolver) recognitionServiceWorld {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared&_pragma=foreign_keys(1)"), &gorm.Config{})
	require.NoError(t, err)
	connection, err := db.DB()
	require.NoError(t, err)
	connection.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = connection.Close() })
	createRecognitionBaseTables(t, db)
	require.NoError(t, db.AutoMigrate(&types.FinanceIngestionObject{}, &types.FinanceIngestionJob{}, &types.FinanceIngestionDraft{}))
	repository := financeingestion.New(db)
	storage, err := financestorage.NewLocal(t.TempDir())
	require.NoError(t, err)
	ledger := &idempotentLedger{created: make(map[string]LedgerTransactionResult), inputs: make(map[string]LedgerTransaction)}
	retentionResolver := fakeRetentionResolver{value: retention}
	service := NewService(repository, storage, resolver, fakeRecognitionProvider{}, ledger, WithRetentionResolver(retentionResolver))
	return recognitionServiceWorld{db: db, repository: repository, storage: storage, service: service, ledger: ledger}
}

type fakeBookResolver struct{}

func (fakeBookResolver) ResolveBookID(_ context.Context, accountID uint, bookPublicID string, _ bool) (uint, error) {
	if accountID != 1 {
		return 0, financeingestion.ErrForbidden
	}
	switch bookPublicID {
	case "book-a":
		return 1, nil
	case testRouteBookID:
		return 3, nil
	default:
		return 0, financeingestion.ErrForbidden
	}
}

type forbiddenBookResolver struct{}

func (forbiddenBookResolver) ResolveBookID(context.Context, uint, string, bool) (uint, error) {
	return 0, encode.NewFinanceError(encode.FinanceForbidden, "无权访问该账本")
}

type fakeRecognitionProvider struct{}

func (fakeRecognitionProvider) Recognize(context.Context, recognitionservice.Input) (*recognitionservice.Result, error) {
	return &recognitionservice.Result{}, nil
}

type fakeRetentionResolver struct {
	value recognitionservice.RetentionPreference
}

func (r fakeRetentionResolver) ResolveOriginalImageRetention(context.Context, uint) (recognitionservice.RetentionPreference, error) {
	return r.value, nil
}

type idempotentLedger struct {
	mu              sync.Mutex
	created         map[string]LedgerTransactionResult
	inputs          map[string]LedgerTransaction
	calls           []string
	repaymentCalls  []string
	validationModes []bool
	validationError error
}

func (l *idempotentLedger) ValidateTransactions(_ context.Context, _ uint, _ string, _ []LedgerTransactionValidation, requireExisting bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.validationModes = append(l.validationModes, requireExisting)
	return l.validationError
}

func (l *idempotentLedger) RecordStatementRepayment(ctx context.Context, accountID uint, bookPublicID, idempotencyKey, bodyHash string, input LedgerTransaction) (*LedgerTransactionResult, error) {
	l.mu.Lock()
	l.repaymentCalls = append(l.repaymentCalls, idempotencyKey)
	l.mu.Unlock()
	return l.CreateTransaction(ctx, accountID, bookPublicID, idempotencyKey, bodyHash, input)
}

func (l *idempotentLedger) CreateTransaction(_ context.Context, _ uint, _, idempotencyKey, _ string, input LedgerTransaction) (*LedgerTransactionResult, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.calls = append(l.calls, idempotencyKey)
	l.inputs[idempotencyKey] = input
	if existing, ok := l.created[idempotencyKey]; ok {
		copy := existing
		return &copy, nil
	}
	result := LedgerTransactionResult{ID: "transaction-1", Merchant: input.Merchant, AmountFen: input.AmountFen, OccurredAt: input.OccurredAt, Status: "created"}
	l.created[idempotencyKey] = result
	return &result, nil
}

func withTestAccount(accountID uint) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			next.ServeHTTP(writer, request.WithContext(financeauth.WithAccountID(request.Context(), accountID)))
		})
	}
}

func stringPointer(value string) *string { return &value }

func createRecognitionBaseTables(t *testing.T, db *gorm.DB) {
	t.Helper()
	statements := []string{
		"CREATE TABLE finance_users (id INTEGER PRIMARY KEY)",
		"CREATE TABLE finance_books (id INTEGER PRIMARY KEY, public_id TEXT NOT NULL UNIQUE)",
		"CREATE TABLE finance_book_members (id INTEGER PRIMARY KEY AUTOINCREMENT, public_id TEXT NOT NULL, book_id INTEGER NOT NULL, account_id INTEGER NOT NULL, role TEXT NOT NULL)",
		"CREATE TABLE finance_accounts (id INTEGER PRIMARY KEY AUTOINCREMENT, public_id TEXT NOT NULL UNIQUE, book_id INTEGER NOT NULL)",
		"CREATE TABLE finance_categories (id INTEGER PRIMARY KEY AUTOINCREMENT, public_id TEXT NOT NULL UNIQUE, book_id INTEGER NOT NULL)",
		"CREATE TABLE finance_credit_card_statements (id INTEGER PRIMARY KEY AUTOINCREMENT, public_id TEXT NOT NULL UNIQUE, book_id INTEGER NOT NULL)",
	}
	for _, statement := range statements {
		require.NoError(t, db.Exec(statement).Error)
	}
	for _, accountID := range []uint{1, 2} {
		require.NoError(t, db.Exec("INSERT INTO finance_users(id) VALUES (?)", accountID).Error)
	}
	require.NoError(t, db.Exec("INSERT INTO finance_books(id,public_id) VALUES (1,'book-a'),(3,?)", testRouteBookID).Error)
	require.NoError(t, db.Exec("INSERT INTO finance_book_members(public_id,book_id,account_id,role) VALUES ('member-a',1,1,'owner'),('member-a-viewer',1,2,'viewer')").Error)
	require.NoError(t, db.Exec("INSERT INTO finance_book_members(public_id,book_id,account_id,role) VALUES ('member-route-a',3,1,'owner')").Error)
	require.NoError(t, db.Exec("INSERT INTO finance_accounts(id,public_id,book_id) VALUES (1,'account-a',1)").Error)
	require.NoError(t, db.Exec("INSERT INTO finance_categories(id,public_id,book_id) VALUES (1,'category-a',1)").Error)
	require.NoError(t, db.Exec("INSERT INTO finance_credit_card_statements(id,public_id,book_id) VALUES (1,'statement-a',1)").Error)
}
