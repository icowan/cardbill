package financenotificationworker

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/google/uuid"
	"github.com/icowan/cardbill/internal/repository/financecore"
	"github.com/icowan/cardbill/internal/services/financewechat"
	"github.com/icowan/cardbill/internal/util"
	"github.com/prometheus/client_golang/prometheus"
)

var (
	notificationDeliveriesTotal  = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "mingzhang_notification_deliveries_total", Help: "Mingzhang notification delivery outcomes."}, []string{"kind", "status"})
	notificationDeliveryDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "mingzhang_notification_delivery_duration_seconds", Help: "Mingzhang notification delivery duration."}, []string{"kind"})
)

func init() {
	prometheus.MustRegister(notificationDeliveriesTotal, notificationDeliveryDuration)
}

type TemplateConfig struct {
	ID     string
	Mode   string
	Fields map[string]string
}

type Worker struct {
	repository  financecore.Repository
	wechat      financewechat.Service
	key         []byte
	keyVersion  string
	miniState   string
	templates   map[string]TemplateConfig
	logger      log.Logger
	concurrency int
	interval    time.Duration
	lease       time.Duration
	maxAttempts int
	owner       string
}

func New(repository financecore.Repository, wechat financewechat.Service, key []byte, keyVersion, miniState string, templates map[string]TemplateConfig, logger log.Logger, concurrency int, interval, lease time.Duration, maxAttempts int) *Worker {
	copyKey := append([]byte(nil), key...)
	copyTemplates := make(map[string]TemplateConfig, len(templates))
	for code, config := range templates {
		config.Fields = cloneFields(config.Fields)
		copyTemplates[code] = config
	}
	return &Worker{repository: repository, wechat: wechat, key: copyKey, keyVersion: keyVersion, miniState: miniState, templates: copyTemplates, logger: logger, concurrency: concurrency, interval: interval, lease: lease, maxAttempts: maxAttempts, owner: uuid.NewString()}
}

func (w *Worker) Run(ctx context.Context) error {
	if w.repository == nil || w.wechat == nil {
		return fmt.Errorf("notification worker dependencies are missing")
	}
	if w.concurrency < 1 || w.interval <= 0 || w.lease <= 0 || w.maxAttempts < 1 {
		return fmt.Errorf("notification worker configuration is invalid")
	}
	_ = level.Info(w.logger).Log("service", "financenotificationworker", "method", "Run", "concurrency", w.concurrency, "interval", w.interval)
	w.process(ctx)
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			w.process(ctx)
		}
	}
}

func (w *Worker) process(ctx context.Context) {
	now := time.Now().UTC()
	if err := w.repository.ScheduleNotificationDeliveries(ctx, now); err != nil {
		_ = level.Error(w.logger).Log("service", "financenotificationworker", "action", "schedule", "err", err)
		return
	}
	deliveries, err := w.repository.LeaseNotificationDeliveries(ctx, w.owner, now, now.Add(w.lease), w.concurrency)
	if err != nil {
		_ = level.Error(w.logger).Log("service", "financenotificationworker", "action", "lease", "err", err)
		return
	}
	for _, delivery := range deliveries {
		w.processDelivery(ctx, delivery)
	}
}

func (w *Worker) processDelivery(ctx context.Context, delivery financecore.NotificationDelivery) {
	started := time.Now()
	defer func() {
		notificationDeliveryDuration.WithLabelValues(delivery.Kind).Observe(time.Since(started).Seconds())
	}()
	config, ok := w.templates[delivery.TemplateCode]
	if !ok || config.ID == "" {
		w.finish(ctx, delivery, "failed", "notification template is not configured", nil)
		return
	}
	target, err := w.repository.GetNotificationDispatchTarget(ctx, delivery.ID)
	if err != nil || target.OpenIDCiphertext == "" || target.OpenIDKeyVersion != w.keyVersion || target.State != "authorized" || target.RequiresAuthorization || (target.Mode == "one_time" && target.AvailableGrants <= 0) {
		message := "notification authorization is unavailable"
		if err != nil {
			message = safeError(err)
		}
		w.finish(ctx, delivery, "skipped", message, nil)
		return
	}
	openID, err := util.DecryptAESGCM(target.OpenIDCiphertext, w.key)
	if err != nil || openID == "" {
		w.finish(ctx, delivery, "failed", "notification identity cannot be decrypted", nil)
		return
	}
	err = w.wechat.SendSubscribeMessage(ctx, financewechat.SendRequest{OpenID: openID, TemplateID: config.ID, Page: "/pages/today/index", MiniProgramState: w.miniState, Data: templateData(delivery, config.Fields)})
	if err == nil {
		w.finish(ctx, delivery, "sent", "", nil)
		return
	}
	var apiErr *financewechat.APIError
	if errors.As(err, &apiErr) && apiErr.Code == 43101 {
		w.finish(ctx, delivery, "skipped", "wechat subscription authorization is unavailable", nil)
		return
	}
	if errors.As(err, &apiErr) && apiErr.Retryable && delivery.Attempts < w.maxAttempts {
		next := time.Now().UTC().Add(retryDelay(delivery.Attempts))
		w.finish(ctx, delivery, "pending", safeError(err), &next)
		return
	}
	if errors.As(err, &apiErr) && !apiErr.Retryable {
		w.finish(ctx, delivery, "failed", safeError(err), nil)
		return
	}
	// A transport failure may have reached WeChat without a response. Do not send it again automatically.
	w.finish(ctx, delivery, "unknown", "wechat send result is unknown", nil)
}

func (w *Worker) finish(ctx context.Context, delivery financecore.NotificationDelivery, status, message string, next *time.Time) {
	if err := w.repository.FinishNotificationDelivery(ctx, delivery.ID, w.owner, status, message, next); err != nil {
		_ = level.Error(w.logger).Log("service", "financenotificationworker", "action", "finish", "deliveryId", delivery.ID, "status", status, "err", err)
		return
	}
	notificationDeliveriesTotal.WithLabelValues(delivery.Kind, status).Inc()
}

func retryDelay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	if attempt > 6 {
		attempt = 6
	}
	return time.Duration(1<<uint(attempt-1)) * time.Second
}

func templateData(delivery financecore.NotificationDelivery, fields map[string]string) map[string]financewechat.TemplateValue {
	data := make(map[string]financewechat.TemplateValue, len(fields))
	for semantic, keyword := range fields {
		value := "明账提醒"
		lower := strings.ToLower(semantic)
		switch {
		case strings.Contains(lower, "time"), strings.Contains(lower, "date"):
			value = time.Now().Format("2006-01-02 15:04")
		case strings.Contains(lower, "amount"), strings.Contains(lower, "money"):
			value = "请打开明账查看"
		case strings.Contains(lower, "thing"), strings.Contains(lower, "content"), strings.Contains(lower, "remark"):
			if delivery.Kind == "card_due" {
				value = "信用卡账单即将到期，请及时查看"
			} else {
				value = "本周账页已更新，请查看收支变化"
			}
		case strings.Contains(lower, "title"):
			if delivery.Kind == "card_due" {
				value = "信用卡还款提醒"
			} else {
				value = "明账周报提醒"
			}
		}
		data[keyword] = financewechat.TemplateValue{Value: value}
	}
	return data
}

func cloneFields(fields map[string]string) map[string]string {
	copyFields := make(map[string]string, len(fields))
	for key, value := range fields {
		copyFields[key] = value
	}
	return copyFields
}

func safeError(err error) string {
	if err == nil {
		return ""
	}
	message := err.Error()
	if len(message) > 512 {
		return message[:512]
	}
	return message
}
