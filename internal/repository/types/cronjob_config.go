package types

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// CronjobConfig 定时任务配置表
type CronjobConfig struct {
	gorm.Model
	// Name 任务名称（唯一）
	Name string `gorm:"column:name;size:64;uniqueIndex;NOT NULL;COMMENT:'任务名称'"`
	// JobType 任务类型
	JobType string `gorm:"column:job_type;size:32;NOT NULL;index;COMMENT:'任务类型:project_fetch/project_analysis/org_recommendation/project_sync'"`
	// CronExpr Cron 表达式
	CronExpr string `gorm:"column:cron_expr;size:64;NOT NULL;COMMENT:'Cron表达式'"`
	// Enabled 是否启用
	Enabled bool `gorm:"column:enabled;default:false;COMMENT:'是否启用'"`
	// Config 任务配置 JSON
	Config datatypes.JSON `gorm:"column:config;type:json;COMMENT:'任务配置JSON'"`
	// Description 任务描述
	Description string `gorm:"column:description;size:256;COMMENT:'任务描述'"`
	// LastRunAt 最后执行时间
	LastRunAt *time.Time `gorm:"column:last_run_at;COMMENT:'最后执行时间'"`
	// NextRunAt 下次执行时间
	NextRunAt *time.Time `gorm:"column:next_run_at;COMMENT:'下次执行时间'"`
	// Status 当前状态
	Status string `gorm:"column:status;size:32;default:'idle';COMMENT:'状态:idle/running/failed'"`
}

// TableName 表名
func (CronjobConfig) TableName() string {
	return "cronjob_configs"
}

// TableComment 表注释
func (CronjobConfig) TableComment() string {
	return "定时任务配置表"
}

// 任务类型常量
const (
	JobTypeProjectFetch         = "project_fetch"         // 仅数据同步
	JobTypeProjectAnalysis      = "project_analysis"      // 仅 LLM 分析
	JobTypeOrgRecommendation    = "org_recommendation"    // 仅机构推荐
	JobTypeProjectSync          = "project_sync"          // 完整流程
	JobTypeProjectVectorization = "project_vectorization" // 项目向量化（处理历史数据）
	JobTypeFounderHexagon       = "founder_hexagon"       // 六边形创始人评估（补跑历史数据）
)

// 状态常量
const (
	JobStatusIdle    = "idle"
	JobStatusRunning = "running"
	JobStatusFailed  = "failed"
)
