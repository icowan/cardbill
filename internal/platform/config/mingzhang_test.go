package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

var mingzhangEnvironmentKeys = []string{
	"ENV", "HTTP_ADDR", "LOG_LEVEL", "LOG_FORMAT", "SHUTDOWN_TIMEOUT",
	"DATABASE_DRIVER", "DATABASE_URL", "DATABASE_SQLITE_PATH", "DATABASE_MAX_OPEN_CONNS", "DATABASE_MAX_IDLE_CONNS", "DATABASE_CONN_MAX_LIFETIME", "DATABASE_STATEMENT_TIMEOUT",
	"JWT_SIGNING_KEY", "JWT_ISSUER", "ACCESS_TOKEN_TTL", "REFRESH_TOKEN_TTL", "AUTH_DEV_LOGIN_ENABLED", "WECHAT_APP_ID", "WECHAT_APP_SECRET", "WECHAT_API_BASE_URL", "WECHAT_OPENID_ENCRYPTION_KEY", "WECHAT_OPENID_KEY_VERSION", "PRIVACY_POLICY_VERSION", "WECHAT_WEEKLY_REPORT_TEMPLATE_ID", "WECHAT_CARD_DUE_TEMPLATE_ID", "WECHAT_WEEKLY_REPORT_TEMPLATE_MODE", "WECHAT_CARD_DUE_TEMPLATE_MODE", "WECHAT_WEEKLY_REPORT_TEMPLATE_FIELDS", "WECHAT_CARD_DUE_TEMPLATE_FIELDS", "WECHAT_MINIPROGRAM_STATE",
	"JOB_WORKER_ENABLED", "JOB_WORKER_CONCURRENCY", "JOB_POLL_INTERVAL", "JOB_LEASE_DURATION", "JOB_MAX_ATTEMPTS",
	"STORAGE_DRIVER", "STORAGE_LOCAL_PATH", "S3_ENDPOINT", "S3_REGION", "S3_BUCKET", "S3_ACCESS_KEY", "S3_SECRET_KEY", "S3_PATH_STYLE",
	"RECOGNITION_ENABLED", "RECOGNITION_BASE_URL", "RECOGNITION_API_KEY", "RECOGNITION_MODEL", "RECOGNITION_TIMEOUT",
	"VECTOR_ENABLED", "EMBEDDING_BASE_URL", "EMBEDDING_API_KEY", "EMBEDDING_MODEL", "VECTOR_TOP_K", "VECTOR_MIN_SIMILARITY",
	"PAYMENT_ENABLED", "WECHAT_PAY_MCH_ID", "WECHAT_PAY_SERIAL_NO", "WECHAT_PAY_PRIVATE_KEY_PATH", "WECHAT_PAY_API_V3_KEY", "WECHAT_PAY_NOTIFY_URL", "NOTIFICATION_ENABLED",
	"METRICS_ENABLED", "TRACING_ENABLED", "OTEL_EXPORTER_OTLP_ENDPOINT", "TRACE_SAMPLE_RATIO",
}

func setMingzhangTestBaseline(t *testing.T) {
	t.Helper()
	for _, key := range mingzhangEnvironmentKeys {
		t.Setenv(key, "")
	}

	baseline := map[string]string{
		"ENV":                     "development",
		"DATABASE_DRIVER":         "sqlite",
		"DATABASE_MAX_OPEN_CONNS": "1",
		"DATABASE_MAX_IDLE_CONNS": "1",
		"JWT_SIGNING_KEY":         "01234567890123456789012345678901",
		"AUTH_DEV_LOGIN_ENABLED":  "true",
		"JOB_WORKER_ENABLED":      "false",
		"JOB_WORKER_CONCURRENCY":  "1",
		"RECOGNITION_ENABLED":     "false",
		"VECTOR_ENABLED":          "false",
		"PAYMENT_ENABLED":         "false",
		"NOTIFICATION_ENABLED":    "false",
		"STORAGE_DRIVER":          "local",
		"METRICS_ENABLED":         "true",
		"TRACING_ENABLED":         "false",
	}
	for key, value := range baseline {
		t.Setenv(key, value)
	}
}

func TestMingzhangConfigValidation(t *testing.T) {
	t.Run("development sqlite", func(t *testing.T) {
		setMingzhangTestBaseline(t)
		cfg, err := LoadMingzhang()
		require.NoError(t, err)
		require.Equal(t, "sqlite", cfg.Database.Driver)
	})
	t.Run("production requires postgres", func(t *testing.T) {
		setMingzhangTestBaseline(t)
		t.Setenv("ENV", "production")
		_, err := LoadMingzhang()
		require.ErrorContains(t, err, "requires")
	})
	t.Run("sqlite rejects vector", func(t *testing.T) {
		setMingzhangTestBaseline(t)
		t.Setenv("VECTOR_ENABLED", "true")
		_, err := LoadMingzhang()
		require.ErrorContains(t, err, "must be false")
	})
	t.Run("trial rejects development login", func(t *testing.T) {
		setMingzhangTestBaseline(t)
		t.Setenv("ENV", "trial")
		_, err := LoadMingzhang()
		require.ErrorContains(t, err, "only be enabled")
	})
	t.Run("payment fails closed", func(t *testing.T) {
		setMingzhangTestBaseline(t)
		t.Setenv("PAYMENT_ENABLED", "true")
		_, err := LoadMingzhang()
		require.ErrorContains(t, err, "must remain false")
	})
}

func TestRecognitionRequiresWorker(t *testing.T) {
	setMingzhangTestBaseline(t)
	t.Setenv("RECOGNITION_ENABLED", "true")
	t.Setenv("RECOGNITION_BASE_URL", "https://recognition.example.test/v1")
	t.Setenv("RECOGNITION_API_KEY", "test-key")
	t.Setenv("RECOGNITION_MODEL", "test-model")
	t.Setenv("JOB_WORKER_ENABLED", "false")

	_, err := LoadMingzhang()
	require.ErrorContains(t, err, "JOB_WORKER_ENABLED must be true")
}

func TestMingzhangConfigIgnoresInheritedEnvironment(t *testing.T) {
	poisoned := map[string]string{
		"DATABASE_DRIVER":         "postgres",
		"DATABASE_URL":            "",
		"DATABASE_MAX_OPEN_CONNS": "20",
		"DATABASE_MAX_IDLE_CONNS": "10",
		"JOB_WORKER_ENABLED":      "true",
		"JOB_WORKER_CONCURRENCY":  "4",
		"RECOGNITION_ENABLED":     "true",
		"VECTOR_ENABLED":          "true",
		"PAYMENT_ENABLED":         "true",
		"NOTIFICATION_ENABLED":    "true",
	}
	for key, value := range poisoned {
		t.Setenv(key, value)
	}

	setMingzhangTestBaseline(t)
	cfg, err := LoadMingzhang()
	require.NoError(t, err)
	require.Equal(t, "sqlite", cfg.Database.Driver)
	require.Equal(t, 1, cfg.Database.MaxOpenConnections)
	require.Equal(t, 1, cfg.Database.MaxIdleConnections)
	require.False(t, cfg.Worker.Enabled)
	require.Equal(t, 1, cfg.Worker.Concurrency)
	require.False(t, cfg.Recognition.Enabled)
	require.False(t, cfg.Vector.Enabled)
	require.False(t, cfg.Payment.Enabled)
	require.False(t, cfg.NotificationEnabled)
}
