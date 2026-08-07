package config

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Mingzhang struct {
	Environment          string
	HTTPAddr             string
	LogLevel             string
	LogFormat            string
	ShutdownTimeout      time.Duration
	Database             Database
	JWT                  JWT
	Wechat               Wechat
	Worker               Worker
	Storage              Storage
	Recognition          Provider
	Vector               Vector
	Payment              Payment
	NotificationEnabled  bool
	MetricsEnabled       bool
	Tracing              Tracing
	PrivacyPolicyVersion string
}

type Database struct {
	Driver             string
	URL                string
	SQLitePath         string
	MaxOpenConnections int
	MaxIdleConnections int
	ConnectionLifetime time.Duration
	StatementTimeout   time.Duration
}

type JWT struct {
	SigningKey      string
	Issuer          string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	DevLoginEnabled bool
}

type Wechat struct {
	AppID                      string
	AppSecret                  string
	APIBaseURL                 string
	OpenIDEncryptionKey        []byte
	OpenIDKeyVersion           string
	WeeklyReportTemplateID     string
	CardDueTemplateID          string
	WeeklyReportTemplateMode   string
	CardDueTemplateMode        string
	WeeklyReportTemplateFields string
	CardDueTemplateFields      string
	MiniProgramState           string
}

type Worker struct {
	Enabled       bool
	Concurrency   int
	PollInterval  time.Duration
	LeaseDuration time.Duration
	MaxAttempts   int
}

type Storage struct {
	Driver      string
	LocalPath   string
	S3Endpoint  string
	S3Region    string
	S3Bucket    string
	S3AccessKey string
	S3SecretKey string
	S3PathStyle bool
}

type Provider struct {
	Enabled bool
	BaseURL string
	APIKey  string
	Model   string
	Timeout time.Duration
}

type Vector struct {
	Enabled       bool
	BaseURL       string
	APIKey        string
	Model         string
	TopK          int
	MinSimilarity float64
}

type Tracing struct {
	Enabled      bool
	OTLPEndpoint string
	SampleRatio  float64
}

type Payment struct {
	Enabled        bool
	MerchantID     string
	SerialNumber   string
	PrivateKeyPath string
	APIV3Key       string
	NotifyURL      string
}

func LoadMingzhang() (Mingzhang, error) {
	env := value("ENV", "development")
	driver := value("DATABASE_DRIVER", "sqlite")
	defaultOpen, defaultIdle, defaultWorkers := 20, 10, 4
	if driver == "sqlite" {
		defaultOpen, defaultIdle, defaultWorkers = 1, 1, 1
	}

	cfg := Mingzhang{
		Environment:          env,
		HTTPAddr:             value("HTTP_ADDR", ":8080"),
		LogLevel:             value("LOG_LEVEL", "info"),
		LogFormat:            value("LOG_FORMAT", "logfmt"),
		Database:             Database{Driver: driver, URL: os.Getenv("DATABASE_URL"), SQLitePath: value("DATABASE_SQLITE_PATH", "storage/mingzhang.db")},
		JWT:                  JWT{SigningKey: os.Getenv("JWT_SIGNING_KEY"), Issuer: value("JWT_ISSUER", "mingzhang")},
		Wechat:               Wechat{AppID: os.Getenv("WECHAT_APP_ID"), AppSecret: os.Getenv("WECHAT_APP_SECRET"), APIBaseURL: value("WECHAT_API_BASE_URL", "https://api.weixin.qq.com")},
		Worker:               Worker{},
		Storage:              Storage{Driver: value("STORAGE_DRIVER", "local"), LocalPath: value("STORAGE_LOCAL_PATH", "storage/mingzhang"), S3Endpoint: os.Getenv("S3_ENDPOINT"), S3Region: os.Getenv("S3_REGION"), S3Bucket: os.Getenv("S3_BUCKET"), S3AccessKey: os.Getenv("S3_ACCESS_KEY"), S3SecretKey: os.Getenv("S3_SECRET_KEY")},
		Recognition:          Provider{BaseURL: os.Getenv("RECOGNITION_BASE_URL"), APIKey: os.Getenv("RECOGNITION_API_KEY"), Model: os.Getenv("RECOGNITION_MODEL")},
		Vector:               Vector{BaseURL: os.Getenv("EMBEDDING_BASE_URL"), APIKey: os.Getenv("EMBEDDING_API_KEY"), Model: os.Getenv("EMBEDDING_MODEL")},
		Payment:              Payment{MerchantID: os.Getenv("WECHAT_PAY_MCH_ID"), SerialNumber: os.Getenv("WECHAT_PAY_SERIAL_NO"), PrivateKeyPath: os.Getenv("WECHAT_PAY_PRIVATE_KEY_PATH"), APIV3Key: os.Getenv("WECHAT_PAY_API_V3_KEY"), NotifyURL: os.Getenv("WECHAT_PAY_NOTIFY_URL")},
		Tracing:              Tracing{OTLPEndpoint: os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")},
		PrivacyPolicyVersion: value("PRIVACY_POLICY_VERSION", "2026-08-04"),
	}
	cfg.Wechat.OpenIDKeyVersion = value("WECHAT_OPENID_KEY_VERSION", "")
	cfg.Wechat.WeeklyReportTemplateID = os.Getenv("WECHAT_WEEKLY_REPORT_TEMPLATE_ID")
	cfg.Wechat.CardDueTemplateID = os.Getenv("WECHAT_CARD_DUE_TEMPLATE_ID")
	cfg.Wechat.WeeklyReportTemplateMode = value("WECHAT_WEEKLY_REPORT_TEMPLATE_MODE", "one_time")
	cfg.Wechat.CardDueTemplateMode = value("WECHAT_CARD_DUE_TEMPLATE_MODE", "one_time")
	cfg.Wechat.WeeklyReportTemplateFields = value("WECHAT_WEEKLY_REPORT_TEMPLATE_FIELDS", "")
	cfg.Wechat.CardDueTemplateFields = value("WECHAT_CARD_DUE_TEMPLATE_FIELDS", "")
	cfg.Wechat.MiniProgramState = value("WECHAT_MINIPROGRAM_STATE", map[string]string{"development": "developer", "trial": "trial", "production": "formal"}[env])
	if raw := os.Getenv("WECHAT_OPENID_ENCRYPTION_KEY"); raw != "" {
		key, decodeErr := base64.StdEncoding.DecodeString(raw)
		if decodeErr != nil {
			return Mingzhang{}, fmt.Errorf("WECHAT_OPENID_ENCRYPTION_KEY must be base64: %w", decodeErr)
		}
		cfg.Wechat.OpenIDEncryptionKey = key
	}

	var err error
	if cfg.ShutdownTimeout, err = duration("SHUTDOWN_TIMEOUT", 30*time.Second); err != nil {
		return Mingzhang{}, err
	}
	if cfg.Database.MaxOpenConnections, err = integer("DATABASE_MAX_OPEN_CONNS", defaultOpen, 1); err != nil {
		return Mingzhang{}, err
	}
	if cfg.Database.MaxIdleConnections, err = integer("DATABASE_MAX_IDLE_CONNS", defaultIdle, 0); err != nil {
		return Mingzhang{}, err
	}
	if cfg.Database.ConnectionLifetime, err = duration("DATABASE_CONN_MAX_LIFETIME", 30*time.Minute); err != nil {
		return Mingzhang{}, err
	}
	if cfg.Database.StatementTimeout, err = duration("DATABASE_STATEMENT_TIMEOUT", 5*time.Second); err != nil {
		return Mingzhang{}, err
	}
	if cfg.JWT.AccessTokenTTL, err = duration("ACCESS_TOKEN_TTL", 15*time.Minute); err != nil {
		return Mingzhang{}, err
	}
	if cfg.JWT.RefreshTokenTTL, err = duration("REFRESH_TOKEN_TTL", 720*time.Hour); err != nil {
		return Mingzhang{}, err
	}
	if cfg.JWT.DevLoginEnabled, err = boolean("AUTH_DEV_LOGIN_ENABLED", false); err != nil {
		return Mingzhang{}, err
	}
	if cfg.Worker.Enabled, err = boolean("JOB_WORKER_ENABLED", false); err != nil {
		return Mingzhang{}, err
	}
	if cfg.Worker.Concurrency, err = integer("JOB_WORKER_CONCURRENCY", defaultWorkers, 1); err != nil {
		return Mingzhang{}, err
	}
	if cfg.Worker.PollInterval, err = duration("JOB_POLL_INTERVAL", time.Second); err != nil {
		return Mingzhang{}, err
	}
	if cfg.Worker.LeaseDuration, err = duration("JOB_LEASE_DURATION", 30*time.Second); err != nil {
		return Mingzhang{}, err
	}
	if cfg.Worker.MaxAttempts, err = integer("JOB_MAX_ATTEMPTS", 5, 1); err != nil {
		return Mingzhang{}, err
	}
	if cfg.Storage.S3PathStyle, err = boolean("S3_PATH_STYLE", false); err != nil {
		return Mingzhang{}, err
	}
	if cfg.Recognition.Enabled, err = boolean("RECOGNITION_ENABLED", false); err != nil {
		return Mingzhang{}, err
	}
	if cfg.Recognition.Timeout, err = duration("RECOGNITION_TIMEOUT", 30*time.Second); err != nil {
		return Mingzhang{}, err
	}
	if cfg.Vector.Enabled, err = boolean("VECTOR_ENABLED", false); err != nil {
		return Mingzhang{}, err
	}
	if cfg.Vector.TopK, err = integer("VECTOR_TOP_K", 5, 1); err != nil {
		return Mingzhang{}, err
	}
	if cfg.Vector.MinSimilarity, err = floating("VECTOR_MIN_SIMILARITY", .82, 0, 1); err != nil {
		return Mingzhang{}, err
	}
	if cfg.Payment.Enabled, err = boolean("PAYMENT_ENABLED", false); err != nil {
		return Mingzhang{}, err
	}
	if cfg.NotificationEnabled, err = boolean("NOTIFICATION_ENABLED", false); err != nil {
		return Mingzhang{}, err
	}
	if cfg.MetricsEnabled, err = boolean("METRICS_ENABLED", true); err != nil {
		return Mingzhang{}, err
	}
	if cfg.Tracing.Enabled, err = boolean("TRACING_ENABLED", false); err != nil {
		return Mingzhang{}, err
	}
	if cfg.Tracing.SampleRatio, err = floating("TRACE_SAMPLE_RATIO", .1, 0, 1); err != nil {
		return Mingzhang{}, err
	}

	if err := cfg.Validate(); err != nil {
		return Mingzhang{}, err
	}
	return cfg, nil
}

func (c Mingzhang) Validate() error {
	if !oneOf(c.Environment, "development", "trial", "production") {
		return fmt.Errorf("ENV must be development, trial, or production")
	}
	if !oneOf(c.LogLevel, "debug", "info", "warn", "error") {
		return fmt.Errorf("LOG_LEVEL is invalid")
	}
	if !oneOf(c.LogFormat, "logfmt", "json") {
		return fmt.Errorf("LOG_FORMAT is invalid")
	}
	if !oneOf(c.Database.Driver, "sqlite", "postgres") {
		return fmt.Errorf("DATABASE_DRIVER must be sqlite or postgres")
	}
	if c.Environment == "production" && c.Database.Driver != "postgres" {
		return fmt.Errorf("production requires DATABASE_DRIVER=postgres")
	}
	if c.Database.Driver == "postgres" && c.Database.URL == "" {
		return fmt.Errorf("DATABASE_URL is required for postgres")
	}
	if c.Database.Driver == "sqlite" && c.Vector.Enabled {
		return fmt.Errorf("VECTOR_ENABLED must be false with sqlite")
	}
	if c.Database.MaxIdleConnections > c.Database.MaxOpenConnections {
		return fmt.Errorf("DATABASE_MAX_IDLE_CONNS cannot exceed max open connections")
	}
	if c.Database.Driver == "sqlite" && c.Worker.Concurrency != 1 {
		return fmt.Errorf("SQLite requires JOB_WORKER_CONCURRENCY=1")
	}
	if c.Environment != "development" && c.JWT.DevLoginEnabled {
		return fmt.Errorf("development login can only be enabled in development")
	}
	if c.Environment != "test" && len(c.JWT.SigningKey) < 32 {
		return fmt.Errorf("JWT_SIGNING_KEY must contain at least 32 bytes")
	}
	if !c.JWT.DevLoginEnabled && (c.Wechat.AppID == "" || c.Wechat.AppSecret == "") {
		return fmt.Errorf("WECHAT_APP_ID and WECHAT_APP_SECRET are required when development login is disabled")
	}
	if !c.JWT.DevLoginEnabled && len(c.Wechat.OpenIDEncryptionKey) != 32 {
		return fmt.Errorf("WECHAT_OPENID_ENCRYPTION_KEY must decode to 32 bytes when development login is disabled")
	}
	if !c.JWT.DevLoginEnabled && c.Wechat.OpenIDKeyVersion == "" {
		return fmt.Errorf("WECHAT_OPENID_KEY_VERSION is required when development login is disabled")
	}
	if c.PrivacyPolicyVersion == "" {
		return fmt.Errorf("PRIVACY_POLICY_VERSION is required")
	}
	if _, err := url.ParseRequestURI(c.Wechat.APIBaseURL); err != nil {
		return fmt.Errorf("WECHAT_API_BASE_URL: %w", err)
	}
	if !oneOf(c.Wechat.MiniProgramState, "developer", "trial", "formal") {
		return fmt.Errorf("WECHAT_MINIPROGRAM_STATE must be developer, trial, or formal")
	}
	if c.NotificationEnabled {
		if c.JWT.DevLoginEnabled {
			return fmt.Errorf("NOTIFICATION_ENABLED requires real WeChat login")
		}
		if !c.Worker.Enabled {
			return fmt.Errorf("JOB_WORKER_ENABLED must be true when notifications are enabled")
		}
		if c.Wechat.WeeklyReportTemplateID == "" || c.Wechat.CardDueTemplateID == "" {
			return fmt.Errorf("notification template IDs are required when notifications are enabled")
		}
		if !oneOf(c.Wechat.WeeklyReportTemplateMode, "one_time", "long_term") || !oneOf(c.Wechat.CardDueTemplateMode, "one_time", "long_term") {
			return fmt.Errorf("notification template mode must be one_time or long_term")
		}
		for name, fields := range map[string]string{"weekly report": c.Wechat.WeeklyReportTemplateFields, "card due": c.Wechat.CardDueTemplateFields} {
			var decoded map[string]string
			if fields == "" || json.Unmarshal([]byte(fields), &decoded) != nil || len(decoded) == 0 {
				return fmt.Errorf("WECHAT_%s_TEMPLATE_FIELDS must be a non-empty JSON object", strings.ToUpper(strings.ReplaceAll(name, " ", "_")))
			}
			for semantic, keyword := range decoded {
				if !validTemplateFieldName(semantic) || !validTemplateFieldName(keyword) {
					return fmt.Errorf("WECHAT_%s_TEMPLATE_FIELDS contains an invalid field name", strings.ToUpper(strings.ReplaceAll(name, " ", "_")))
				}
			}
		}
	}
	if c.Vector.Enabled && (c.Vector.BaseURL == "" || c.Vector.APIKey == "" || c.Vector.Model == "") {
		return fmt.Errorf("embedding provider configuration is required when vector is enabled")
	}
	if !oneOf(c.Storage.Driver, "local", "s3") {
		return fmt.Errorf("STORAGE_DRIVER must be local or s3")
	}
	if c.Storage.Driver == "s3" && (c.Storage.S3Endpoint == "" || c.Storage.S3Region == "" || c.Storage.S3Bucket == "" || c.Storage.S3AccessKey == "" || c.Storage.S3SecretKey == "") {
		return fmt.Errorf("complete S3 configuration is required when storage driver is s3")
	}
	if c.Recognition.Enabled && (c.Recognition.BaseURL == "" || c.Recognition.APIKey == "" || c.Recognition.Model == "") {
		return fmt.Errorf("recognition provider configuration is required when recognition is enabled")
	}
	if c.Recognition.Enabled && !c.Worker.Enabled {
		return fmt.Errorf("JOB_WORKER_ENABLED must be true when recognition is enabled")
	}
	if c.Tracing.Enabled && c.Tracing.OTLPEndpoint == "" {
		return fmt.Errorf("OTEL_EXPORTER_OTLP_ENDPOINT is required when tracing is enabled")
	}
	if c.Payment.Enabled {
		return fmt.Errorf("PAYMENT_ENABLED must remain false because payment is not available")
	}
	return nil
}

func validTemplateFieldName(value string) bool {
	if value == "" || (value[0] < 'A' || value[0] > 'Z') && (value[0] < 'a' || value[0] > 'z') {
		return false
	}
	for _, char := range value[1:] {
		if (char < 'A' || char > 'Z') && (char < 'a' || char > 'z') && (char < '0' || char > '9') && char != '_' {
			return false
		}
	}
	return true
}

func value(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
func oneOf(v string, allowed ...string) bool {
	for _, item := range allowed {
		if v == item {
			return true
		}
	}
	return false
}
func duration(key string, fallback time.Duration) (time.Duration, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}
	v, err := time.ParseDuration(raw)
	if err != nil || v <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration", key)
	}
	return v, nil
}
func integer(key string, fallback, min int) (int, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < min {
		return 0, fmt.Errorf("%s must be an integer >= %d", key, min)
	}
	return v, nil
}
func boolean(key string, fallback bool) (bool, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("%s must be a boolean", key)
	}
	return v, nil
}
func floating(key string, fallback, min, max float64) (float64, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || v < min || v > max {
		return 0, fmt.Errorf("%s must be between %s and %s", key, strings.TrimRight(fmt.Sprint(min), "0"), strings.TrimRight(fmt.Sprint(max), "0"))
	}
	return v, nil
}
