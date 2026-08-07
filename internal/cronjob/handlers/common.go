package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/icowan/cardbill/internal/cronjob"
	"github.com/icowan/cardbill/internal/repository"
	"github.com/icowan/cardbill/internal/repository/types"
)

// JobHandler 定时任务处理器接口
type JobHandler interface {
	// Type 返回处理器支持的任务类型
	Type() string
	// Run 执行任务
	Run(ctx context.Context, config *types.CronjobConfig) (*cronjob.ExecutionResult, error)
}

// BaseHandler 基础 Handler 结构
type BaseHandler struct {
	repository repository.Repository
	//externalAuth externalauth.Service
	logger interface {
		Log(keyvals ...interface{}) error
	}
}

// NewBaseHandler 创建基础 Handler
func NewBaseHandler(repo repository.Repository, logger interface {
	Log(keyvals ...interface{}) error
}) BaseHandler {
	return BaseHandler{
		repository: repo,
		//externalAuth: externalAuth,
		logger: logger,
	}
}

// mapToAnalysisItem 将 API 响应映射到 Project 模型
//func (h *BaseHandler) mapToAnalysisItem(item externalauth.AnalysisItem) *types.Project {
//	summaryBrief := item.Analysis.SummaryBrief
//	level := item.Analysis.ProjectLevel
//	score := item.Analysis.ProjectScore
//
//	// 构建 Extra 字段
//	extraMap := map[string]interface{}{
//		"vector_id": item.Analysis.VectorId,
//		"email":     item.Conversation.Email,
//	}
//	extraJSON, _ := json.Marshal(extraMap)
//
//	// 转换 AnalysisResult 为 datatypes.JSON
//	analysisResultJSON, _ := json.Marshal(item.Analysis.AnalysisResult)
//
//	originCreatedAt := item.Conversation.CreatedAt
//	return &types.Project{
//		ExternalID:      item.Analysis.ConversationId,
//		Name:            item.Conversation.Alias,
//		Description:     item.Conversation.Description,
//		Source:          "api_sync",
//		Status:          types.ProjectActive,
//		Version:         int64(item.Analysis.Version),
//		AnalysisResult:  datatypes.JSON(analysisResultJSON),
//		SummaryBrief:    &summaryBrief,
//		ProjectScore:    &score,
//		ProjectLevel:    &level,
//		Extra:           string(extraJSON),
//		OriginCreatedAt: &originCreatedAt,
//	}
//}

// updateSyncState 更新同步状态
func (h *BaseHandler) updateSyncState(ctx context.Context, jobName string, stats types.SyncStats) error {
	statsJSON, _ := json.Marshal(stats)
	return h.repository.Cronjob().UpdateSyncState(ctx, jobName, map[string]interface{}{
		"last_sync_at": stats.LastSyncAt,
		"stats":        statsJSON,
		"status":       types.JobStatusIdle,
	})
}

// getOrCreateSyncState 获取或创建同步状态
func (h *BaseHandler) getOrCreateSyncState(ctx context.Context, jobName string) (*types.SyncState, error) {
	return h.repository.Cronjob().GetOrCreateSyncState(ctx, jobName)
}

// logExecution 记录执行结果
func (h *BaseHandler) logExecution(method string, name string, duration time.Duration, result *cronjob.ExecutionResult, err error) {
	logArgs := []interface{}{
		"method", method,
		"job_name", name,
		"duration", duration,
	}
	if err != nil {
		logArgs = append(logArgs, "err", err.Error())
	} else if result != nil {
		logArgs = append(logArgs,
			"processed", result.ProcessedCnt,
			"created", result.CreatedCnt,
			"updated", result.UpdatedCnt,
			"skipped", result.SkippedCnt,
			"errors", result.ErrorCnt,
		)
	}
	_ = h.logger.Log(logArgs...)
}

// formatError 格式化错误信息
func (h *BaseHandler) formatError(format string, args ...interface{}) string {
	return fmt.Sprintf(format, args...)
}
