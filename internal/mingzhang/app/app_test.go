package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/icowan/cardbill/internal/platform/config"
	financeexportrepository "github.com/icowan/cardbill/internal/repository/financeexport"
	"github.com/stretchr/testify/require"
)

func TestWaitForWorkersHonorsContext(t *testing.T) {
	var group sync.WaitGroup
	group.Add(1)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := waitForWorkers(ctx, &group)
	group.Done()

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("waitForWorkers() error = %v, want context canceled", err)
	}
}

func TestExportRecoveryAndMaintenanceRunWhenWorkersDisabled(t *testing.T) {
	root := t.TempDir()
	cfg := config.Mingzhang{
		Environment:     "development",
		HTTPAddr:        ":0",
		LogLevel:        "error",
		LogFormat:       "logfmt",
		ShutdownTimeout: time.Second,
		Database: config.Database{
			Driver:             "sqlite",
			SQLitePath:         filepath.Join(root, "export-lifecycle.db"),
			MaxOpenConnections: 1,
			MaxIdleConnections: 1,
			ConnectionLifetime: time.Minute,
		},
		JWT: config.JWT{
			SigningKey:      "01234567890123456789012345678901",
			Issuer:          "mingzhang-test",
			AccessTokenTTL:  time.Minute,
			RefreshTokenTTL: time.Hour,
			DevLoginEnabled: true,
		},
		Worker:  config.Worker{Enabled: false, PollInterval: 10 * time.Millisecond},
		Storage: config.Storage{Driver: "local", LocalPath: filepath.Join(root, "objects")},
	}
	application, err := New(context.Background(), cfg, true)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, application.Close(context.Background())) })

	loginRequest := httptest.NewRequest(http.MethodPost, "/api/v1/session/wechat", bytes.NewBufferString(`{"code":"developer","displayName":"导出用户"}`))
	loginRequest.Header.Set("Content-Type", "application/json")
	loginResponse := httptest.NewRecorder()
	application.Handler.ServeHTTP(loginResponse, loginRequest)
	require.Equal(t, http.StatusOK, loginResponse.Code, loginResponse.Body.String())

	var accountID uint
	require.NoError(t, application.Database.Gorm.Raw("SELECT id FROM finance_users ORDER BY id LIMIT 1").Scan(&accountID).Error)
	require.NotZero(t, accountID)

	now := time.Now().UTC()
	repository := financeexportrepository.New(application.Database.Gorm)
	task, err := repository.Create(context.Background(), accountID, financeexportrepository.CreateInput{Scope: financeexportrepository.ScopeProfile}, now)
	require.NoError(t, err)

	var objectKey string
	require.Eventually(t, func() bool {
		current, getErr := repository.Get(context.Background(), accountID, task.PublicID, time.Now().UTC())
		if getErr != nil || current.Status != financeexportrepository.StatusReady || current.ObjectKey == "" {
			return false
		}
		objectKey = current.ObjectKey
		return true
	}, 2*time.Second, 10*time.Millisecond)

	expiredAt := time.Now().UTC().Add(-time.Minute)
	require.NoError(t, application.Database.Gorm.Model(task).Updates(map[string]any{"expires_at": expiredAt, "updated_at": expiredAt}).Error)
	require.Eventually(t, func() bool {
		var current struct {
			Status    string
			ObjectKey string
		}
		err := application.Database.Gorm.Model(task).Select("status", "object_key").Scan(&current).Error
		return err == nil && current.Status == financeexportrepository.StatusExpired && current.ObjectKey == ""
	}, 2*time.Second, 10*time.Millisecond)

	_, err = os.Stat(filepath.Join(cfg.Storage.LocalPath, filepath.FromSlash(objectKey)))
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestReleaseOneHTTPFlow(t *testing.T) {
	root := t.TempDir()
	cfg := config.Mingzhang{Environment: "development", HTTPAddr: ":0", LogLevel: "error", LogFormat: "logfmt", ShutdownTimeout: time.Second, Database: config.Database{Driver: "sqlite", SQLitePath: filepath.Join(root, "app.db"), MaxOpenConnections: 1, MaxIdleConnections: 1, ConnectionLifetime: time.Minute}, JWT: config.JWT{SigningKey: "01234567890123456789012345678901", Issuer: "mingzhang-test", AccessTokenTTL: time.Minute, RefreshTokenTTL: time.Hour, DevLoginEnabled: true}, Storage: config.Storage{Driver: "local", LocalPath: filepath.Join(root, "objects")}}
	application, err := New(context.Background(), cfg, true)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, application.Close(context.Background())) })
	call := func(method, path, token, key string, body any) (int, map[string]any) {
		var raw []byte
		if body != nil {
			raw, _ = json.Marshal(body)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(raw))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		res := httptest.NewRecorder()
		application.Handler.ServeHTTP(res, req)
		var out map[string]any
		require.NoError(t, json.Unmarshal(res.Body.Bytes(), &out), res.Body.String())
		return res.Code, out
	}
	status, login := call(http.MethodPost, "/api/v1/session/wechat", "", "", map[string]any{"code": "developer", "displayName": "小明"})
	require.Equal(t, http.StatusOK, status, login)
	session := login["data"].(map[string]any)
	token := session["accessToken"].(string)
	status, books := call(http.MethodGet, "/api/v1/books", token, "", nil)
	require.Equal(t, http.StatusOK, status)
	book := books["data"].([]any)[0].(map[string]any)
	bookID := book["id"].(string)
	status, account := call(http.MethodPost, "/api/v1/books/"+bookID+"/accounts", token, "", map[string]any{"name": "工资卡", "type": "debit", "openingBalanceFen": 500000})
	require.Equal(t, http.StatusOK, status, account)
	accountID := account["data"].(map[string]any)["id"].(string)
	status, categories := call(http.MethodGet, "/api/v1/books/"+bookID+"/categories", token, "", nil)
	require.Equal(t, http.StatusOK, status)
	categoryID := categories["data"].([]any)[0].(map[string]any)["id"].(string)
	status, createdCategory := call(http.MethodPost, "/api/v1/books/"+bookID+"/categories", token, "", map[string]any{"name": "通勤", "kind": "expense"})
	require.Equal(t, http.StatusOK, status, createdCategory)
	createdCategoryID := createdCategory["data"].(map[string]any)["id"].(string)
	status, budget := call(http.MethodPut, "/api/v1/books/"+bookID+"/budgets", token, "", map[string]any{"categoryId": createdCategoryID, "limitFen": 50000, "period": "2026-08"})
	require.Equal(t, http.StatusOK, status, budget)
	require.Equal(t, createdCategoryID, budget["data"].(map[string]any)["categoryId"])
	tx := map[string]any{"merchant": "今日午餐", "kind": "expense", "amountFen": 3200, "sourceAccountId": accountID, "categoryId": categoryID, "occurredAt": time.Now().UTC().Format(time.RFC3339)}
	status, created := call(http.MethodPost, "/api/v1/books/"+bookID+"/transactions", token, "tx-key", tx)
	require.Equal(t, http.StatusOK, status, created)
	status, home := call(http.MethodGet, "/api/v1/books/"+bookID+"/home", token, "", nil)
	require.Equal(t, http.StatusOK, status, home)
	require.Equal(t, float64(3200), home["data"].(map[string]any)["weeklySpentFen"])
}

func TestAsyncCapabilitiesAndConditionalIngestionRoutes(t *testing.T) {
	root := t.TempDir()
	cfg := config.Mingzhang{
		Environment:     "development",
		HTTPAddr:        ":0",
		LogLevel:        "error",
		LogFormat:       "logfmt",
		ShutdownTimeout: time.Second,
		Database: config.Database{
			Driver:             "sqlite",
			SQLitePath:         filepath.Join(root, "async-app.db"),
			MaxOpenConnections: 1,
			MaxIdleConnections: 1,
			ConnectionLifetime: time.Minute,
		},
		JWT:     config.JWT{SigningKey: "01234567890123456789012345678901", Issuer: "mingzhang-test", AccessTokenTTL: time.Minute, RefreshTokenTTL: time.Hour, DevLoginEnabled: true},
		Worker:  config.Worker{Enabled: true, Concurrency: 1, PollInterval: 10 * time.Millisecond, LeaseDuration: time.Second, MaxAttempts: 2},
		Storage: config.Storage{Driver: "local", LocalPath: filepath.Join(root, "objects")},
	}
	application, err := New(context.Background(), cfg, true)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, application.Close(context.Background())) })

	capabilitiesRequest := httptest.NewRequest(http.MethodGet, "/api/v1/capabilities", nil)
	capabilitiesResponse := httptest.NewRecorder()
	application.Handler.ServeHTTP(capabilitiesResponse, capabilitiesRequest)
	require.Equal(t, http.StatusOK, capabilitiesResponse.Code)
	var envelope struct {
		Data struct {
			Recognition struct {
				Enabled bool `json:"enabled"`
			} `json:"recognition"`
			Import struct {
				CSV  bool `json:"csv"`
				XLSX bool `json:"xlsx"`
				PDF  bool `json:"pdf"`
			} `json:"import"`
			Recurring bool `json:"recurring"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(capabilitiesResponse.Body.Bytes(), &envelope))
	require.False(t, envelope.Data.Recognition.Enabled)
	require.True(t, envelope.Data.Import.CSV)
	require.True(t, envelope.Data.Import.XLSX)
	require.False(t, envelope.Data.Import.PDF)
	require.True(t, envelope.Data.Recurring)

	importRequest := httptest.NewRequest(http.MethodPost, "/api/v1/books/book-id/imports", nil)
	importResponse := httptest.NewRecorder()
	application.Handler.ServeHTTP(importResponse, importRequest)
	require.Equal(t, http.StatusUnauthorized, importResponse.Code)

	recognitionRequest := httptest.NewRequest(http.MethodPost, "/api/v1/books/book-id/recognition/jobs", nil)
	recognitionResponse := httptest.NewRecorder()
	application.Handler.ServeHTTP(recognitionResponse, recognitionRequest)
	require.Equal(t, http.StatusNotFound, recognitionResponse.Code)
}

func TestWechatLoginRequiresPrivacyThenCompletesOnboarding(t *testing.T) {
	root := t.TempDir()
	wechat := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		require.Equal(t, "/sns/jscode2session", request.URL.Path)
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"openid":"openid-http-test","session_key":"ignored"}`))
	}))
	defer wechat.Close()
	cfg := config.Mingzhang{
		Environment:          "development",
		HTTPAddr:             ":0",
		LogLevel:             "error",
		LogFormat:            "logfmt",
		ShutdownTimeout:      time.Second,
		PrivacyPolicyVersion: "2026-08-04",
		Database:             config.Database{Driver: "sqlite", SQLitePath: filepath.Join(root, "wechat-app.db"), MaxOpenConnections: 1, MaxIdleConnections: 1, ConnectionLifetime: time.Minute},
		JWT:                  config.JWT{SigningKey: "01234567890123456789012345678901", Issuer: "mingzhang-test", AccessTokenTTL: time.Minute, RefreshTokenTTL: time.Hour},
		Wechat:               config.Wechat{AppID: "wx-test", AppSecret: "secret-test", APIBaseURL: wechat.URL, OpenIDEncryptionKey: []byte("01234567890123456789012345678901"), OpenIDKeyVersion: "v1", MiniProgramState: "developer"},
		Storage:              config.Storage{Driver: "local", LocalPath: filepath.Join(root, "objects")},
	}
	application, err := New(context.Background(), cfg, true)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, application.Close(context.Background())) })
	call := func(method, path, token, key string, body any) (int, map[string]any) {
		var raw []byte
		if body != nil {
			raw, _ = json.Marshal(body)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(raw))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		res := httptest.NewRecorder()
		application.Handler.ServeHTTP(res, req)
		var out map[string]any
		require.NoError(t, json.Unmarshal(res.Body.Bytes(), &out), res.Body.String())
		return res.Code, out
	}
	status, privacyRequired := call(http.MethodPost, "/api/v1/session/wechat", "", "", map[string]any{"code": "fresh-code", "displayName": "新用户"})
	require.Equal(t, http.StatusForbidden, status, privacyRequired)
	status, login := call(http.MethodPost, "/api/v1/session/wechat", "", "", map[string]any{"code": "fresh-code", "displayName": "新用户", "privacyConsent": map[string]any{"accepted": true, "policyVersion": "2026-08-04"}})
	require.Equal(t, http.StatusOK, status, login)
	session := login["data"].(map[string]any)
	require.Equal(t, "onboarding", session["status"])
	token := session["accessToken"].(string)
	status, completed := call(http.MethodPut, "/api/v1/onboarding/complete", token, "onboarding-http-test", map[string]any{
		"primaryGoal": "increase_savings",
		"book":        map[string]any{"name": "我的明账", "kind": "personal"},
		"baseline":    map[string]any{"monthlyIncomeFen": 1000000, "monthlyFixedCostsFen": 300000, "monthlyGoalFen": 200000},
		"accounts":    []any{},
		"reminders":   map[string]any{"weeklyReportReminder": false, "cardDueReminder": false, "subscriptionDecisions": map[string]string{}},
	})
	require.Equal(t, http.StatusOK, status, completed)
	require.Equal(t, "active", completed["data"].(map[string]any)["status"])
	status, books := call(http.MethodGet, "/api/v1/books", token, "", nil)
	require.Equal(t, http.StatusOK, status, books)
	require.Len(t, books["data"], 1)
}
