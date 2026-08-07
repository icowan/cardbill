package types

import "time"

const (
	PrivacyOriginalImageRetentionDeleteAfterProcessing = "delete_after_processing"
	PrivacyOriginalImageRetentionKeep30Days            = "keep_30_days"
)

// FinancePrivacyPreference stores user-level privacy choices independently from policy consent.
type FinancePrivacyPreference struct {
	ID                     uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'隐私偏好ID'"`
	AccountID              uint      `gorm:"column:account_id;not null;uniqueIndex;COMMENT:'用户ID，关联finance_users'"`
	OriginalImageRetention string    `gorm:"column:original_image_retention;size:32;not null;default:'delete_after_processing';COMMENT:'识别原图保留策略:delete_after_processing/keep_30_days'"`
	AnalyticsConsent       bool      `gorm:"column:analytics_consent;not null;default:false;COMMENT:'是否同意使用分析数据'"`
	CreatedAt              time.Time `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
	UpdatedAt              time.Time `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinancePrivacyPreference) TableName() string    { return "finance_privacy_preferences" }
func (FinancePrivacyPreference) TableComment() string { return "明账用户隐私偏好" }
