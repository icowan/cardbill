package types

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// SyncState 同步状态表
type SyncState struct {
	gorm.Model
	// JobName 同步任务名称
	JobName string `gorm:"column:job_name;size:128;uniqueIndex;COMMENT:'同步任务名称'"`
	// LastSyncAt 最后成功同步时间
	LastSyncAt time.Time `gorm:"column:last_sync_at;COMMENT:'最后成功同步时间'"`
	// Status 状态
	Status string `gorm:"column:status;size:32;COMMENT:'状态:running/completed/failed'"`
	// Stats 同步统计信息
	Stats datatypes.JSON `gorm:"column:stats;type:json;COMMENT:'同步统计信息'"`
}

// TableName 表名
func (SyncState) TableName() string {
	return "sync_states"
}

// TableComment 表注释
func (SyncState) TableComment() string {
	return "数据同步状态表"
}

// SyncStats 同步统计信息
type SyncStats struct {
	SyncedCount  int       `json:"synced_count"`
	CreatedCount int       `json:"created_count"`
	UpdatedCount int       `json:"updated_count"`
	ErrorCount   int       `json:"error_count"`
	LastSyncAt   time.Time `json:"last_sync_at"`
}
