package financenotificationworker

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-kit/log"
	"github.com/icowan/cardbill/internal/mingzhang/model"
	"github.com/icowan/cardbill/internal/platform/config"
	"github.com/icowan/cardbill/internal/platform/database"
	"github.com/icowan/cardbill/internal/repository/financecore"
	"github.com/icowan/cardbill/internal/services/financewechat"
	"github.com/icowan/cardbill/internal/util"
	"github.com/stretchr/testify/require"
)

func TestProcessDeliverySendsAndConsumesOneTimeGrant(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(ctx, config.Database{Driver: "sqlite", SQLitePath: filepath.Join(t.TempDir(), "worker.db"), MaxOpenConnections: 1, MaxIdleConnections: 1, ConnectionLifetime: time.Minute})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.SQLCloser()) })
	require.NoError(t, db.Migrate(ctx, "up"))
	repo := financecore.New(db.Gorm)
	user, err := repo.FindOrCreateDevUser(ctx, "worker-user", "提醒用户")
	require.NoError(t, err)
	books, err := repo.ListBooks(ctx, user.ID)
	require.NoError(t, err)
	now := time.Now().UTC()
	key := []byte("01234567890123456789012345678901")
	ciphertext, err := util.EncryptAESGCM("openid-worker", key)
	require.NoError(t, err)
	require.NoError(t, db.Gorm.Model(&model.FinanceWechatIdentity{}).Where("user_id=?", user.ID).Updates(map[string]any{"openid_ciphertext": ciphertext, "openid_key_version": "v1"}).Error)
	require.NoError(t, db.Gorm.Create(&model.FinanceNotificationPreference{BookID: books[0].ID, AccountID: user.ID, WeeklyReportReminder: true, CreatedAt: now, UpdatedAt: now}).Error)
	require.NoError(t, db.Gorm.Create(&model.FinanceNotificationSubscription{AccountID: user.ID, TemplateCode: "weekly_report", Mode: "one_time", State: "authorized", AvailableGrants: 1, CreatedAt: now, UpdatedAt: now}).Error)
	require.NoError(t, db.Gorm.Create(&model.FinanceNotificationDelivery{BookID: books[0].ID, AccountID: user.ID, TemplateCode: "weekly_report", Kind: "weekly_report", SubjectKey: "2026-08-03", ScheduledAt: now, Status: "pending", CreatedAt: now, UpdatedAt: now}).Error)

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		switch request.URL.Path {
		case "/cgi-bin/token":
			_, _ = writer.Write([]byte(`{"access_token":"worker-token","expires_in":7200}`))
		case "/cgi-bin/message/subscribe/send":
			var payload struct {
				Touser     string                                 `json:"touser"`
				TemplateID string                                 `json:"template_id"`
				Data       map[string]financewechat.TemplateValue `json:"data"`
			}
			require.NoError(t, json.NewDecoder(request.Body).Decode(&payload))
			require.Equal(t, "openid-worker", payload.Touser)
			require.Equal(t, "weekly-template", payload.TemplateID)
			require.NotEmpty(t, payload.Data)
			_, _ = writer.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	wechat, err := financewechat.New(server.URL, "app-id", "app-secret", time.Second)
	require.NoError(t, err)
	worker := New(repo, wechat, key, "v1", "developer", map[string]TemplateConfig{"weekly_report": {ID: "weekly-template", Mode: "one_time", Fields: map[string]string{"title": "thing1"}}}, log.NewNopLogger(), 1, time.Minute, time.Minute, 3)
	deliveries, err := repo.LeaseNotificationDeliveries(ctx, worker.owner, now, now.Add(time.Minute), 1)
	require.NoError(t, err)
	require.Len(t, deliveries, 1)
	worker.processDelivery(ctx, deliveries[0])

	var delivery model.FinanceNotificationDelivery
	require.NoError(t, db.Gorm.First(&delivery, deliveries[0].ID).Error)
	require.Equal(t, "sent", delivery.Status)
	var subscription model.FinanceNotificationSubscription
	require.NoError(t, db.Gorm.Where("account_id=? AND template_code=?", user.ID, "weekly_report").First(&subscription).Error)
	require.Equal(t, 0, subscription.AvailableGrants)
	require.True(t, subscription.RequiresAuthorization)
}
