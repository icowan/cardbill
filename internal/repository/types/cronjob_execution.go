package types

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// CronjobExecution 任务执行记录表
type CronjobExecution struct {
	gorm.Model
	// ConfigID 关联的任务配置 ID
	ConfigID uint `gorm:"column:config_id;NOT NULL;index;COMMENT:'关联的任务配置ID'"`
	// JobName 任务名称
	JobName string `gorm:"column:job_name;size:64;index;COMMENT:'任务名称'"`
	// JobType 任务类型
	JobType string `gorm:"column:job_type;size:32;COMMENT:'任务类型'"`
	// StartedAt 开始时间
	StartedAt time.Time `gorm:"column:started_at;COMMENT:'开始时间'"`
	// FinishedAt 结束时间
	FinishedAt *time.Time `gorm:"column:finished_at;COMMENT:'结束时间'"`
	// Status 执行状态
	Status string `gorm:"column:status;size:32;COMMENT:'执行状态:running/success/failed'"`
	// ProcessedCnt 处理数量
	ProcessedCnt int `gorm:"column:processed_cnt;default:0;COMMENT:'处理数量'"`
	// CreatedCnt 新增数量
	CreatedCnt int `gorm:"column:created_cnt;default:0;COMMENT:'新增数量'"`
	// UpdatedCnt 更新数量
	UpdatedCnt int `gorm:"column:updated_cnt;default:0;COMMENT:'更新数量'"`
	// ErrorCnt 错误数量
	ErrorCnt int `gorm:"column:error_cnt;default:0;COMMENT:'错误数量'"`
	// ErrorMsg 错误信息
	ErrorMsg string `gorm:"column:error_msg;type:text;COMMENT:'错误信息'"`
	// Extra 额外信息
	Extra datatypes.JSON `gorm:"column:extra;type:json;COMMENT:'额外信息'"`
}

// TableName 表名
func (CronjobExecution) TableName() string {
	return "cronjob_executions"
}

// TableComment 表注释
func (CronjobExecution) TableComment() string {
	return "定时任务执行记录表"
}

// 执行状态常量
const (
	ExecutionStatusRunning = "running"
	ExecutionStatusSuccess = "success"
	ExecutionStatusFailed  = "failed"
)
