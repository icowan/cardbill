package cronjob

import (
	"context"
	"encoding/json"
	"time"

	"gorm.io/datatypes"

	"github.com/icowan/cardbill/internal/repository/types"
)

// JobHandler 定时任务处理器接口
type JobHandler interface {
	// Type 返回处理器支持的任务类型
	Type() string
	// Run 执行任务
	Run(ctx context.Context, config *types.CronjobConfig) (*ExecutionResult, error)
}

// ExecutionResult 任务执行结果
type ExecutionResult struct {
	// Success 是否完全成功
	Success bool `json:"success"`
	// ProcessedCnt 处理总数
	ProcessedCnt int `json:"processed_count"`
	// CreatedCnt 新增数量
	CreatedCnt int `json:"created_count"`
	// UpdatedCnt 更新数量
	UpdatedCnt int `json:"updated_count"`
	// SkippedCnt 跳过数量（增量推荐时已推荐过的组合）
	SkippedCnt int `json:"skipped_count"`
	// ErrorCnt 错误数量
	ErrorCnt int `json:"error_count"`
	// Errors 错误详情
	Errors []string `json:"errors,omitempty"`
	// Extra 额外信息
	Extra datatypes.JSON `json:"extra,omitempty"`
}

// ProjectFetchConfig 数据同步配置
type ProjectFetchConfig struct {
	// PageSize 每批处理数量，建议不超过 50
	PageSize int `json:"page_size"`
}

// LLMProvider LLM 提供者类型
type LLMProvider string

const (
	// LLMProviderAIGC 使用 AIGC SDK 直接调用 LLM
	LLMProviderAIGC LLMProvider = "aigc"
	// LLMProviderAICS 使用 AICS Workflow 调用 LLM
	LLMProviderAICS LLMProvider = "aics"
)

// ProjectAnalysisConfig LLM 分析配置
type ProjectAnalysisConfig struct {
	// BatchSize 每批处理数量
	BatchSize int `json:"batch_size"`
	// LLMConcurrency LLM 并发数
	LLMConcurrency int `json:"llm_concurrency"`
	// Filter 筛选条件 (如 "version=0")
	Filter string `json:"filter"`
	// LLMProvider LLM 提供者: "aigc" 或 "aics"，默认 "aics"
	LLMProvider LLMProvider `json:"llm_provider,omitempty"`
	// WorkflowToken AICS workflow token (用于 aics 模式)
	WorkflowToken string `json:"workflow_token,omitempty"`
	// Model LLM 模型名称 (用于 aigc 模式)
	Model string `json:"model,omitempty"`
	// SystemPrompt 系统提示词 (用于 aigc 模式)
	SystemPrompt string `json:"system_prompt,omitempty"`
	// UserPromptTemplate 用户提示词模板 (用于 aigc 模式)，支持 {{.Name}}, {{.Description}} 等变量
	UserPromptTemplate string `json:"user_prompt_template,omitempty"`
	// EnableVectorize 是否在分析后立即向量化入库
	EnableVectorize bool `json:"enable_vectorize,omitempty"`
	// EmbeddingModel 向量化使用的模型（如 text-embedding-3-small）
	EmbeddingModel string `json:"embedding_model,omitempty"`
}

// ProjectVectorizationConfig 项目向量化配置（用于处理历史数据）
type ProjectVectorizationConfig struct {
	// BatchSize 每批处理数量
	BatchSize int `json:"batch_size"`
	// EmbeddingModel 向量化使用的模型（如 text-embedding-3-small）
	EmbeddingModel string `json:"embedding_model"`
	// Concurrency 并发数
	Concurrency int `json:"concurrency"`
}

// OrgRecommendationConfig 机构推荐配置
type OrgRecommendationConfig struct {
	// BatchSize 每批处理项目数量
	BatchSize int `json:"batch_size"`
	// MinScore 最低推荐分数
	MinScore int `json:"min_score"`
	// TopN 每个项目最多推荐给N个机构，0表示不限制
	TopN int `json:"top_n"`
	// LLMConcurrency LLM 并发数，默认 5
	LLMConcurrency int `json:"llm_concurrency"`
	// LLMProvider LLM 提供者: "aigc" 或 "aics"，默认 "aigc"
	LLMProvider LLMProvider `json:"llm_provider,omitempty"`
	// WorkflowToken AICS workflow token (用于 aics 模式)
	WorkflowToken string `json:"workflow_token,omitempty"`
	// Model LLM 模型名称 (用于 aigc 模式)
	Model string `json:"model,omitempty"`
	// SystemPrompt 系统提示词
	SystemPrompt string `json:"system_prompt,omitempty"`
}

// ProjectSyncConfig 完整同步配置
type ProjectSyncConfig struct {
	Fetch          ProjectFetchConfig         `json:"fetch"`
	Analysis       ProjectAnalysisConfig      `json:"analysis"`
	Recommendation OrgRecommendationConfig    `json:"recommendation"`
	Vectorization  ProjectVectorizationConfig `json:"vectorization"`
	FounderHexagon FounderHexagonConfig       `json:"founder_hexagon"`
}

// ParseProjectFetchConfig 解析 ProjectFetchConfig
func ParseProjectFetchConfig(config *types.CronjobConfig) (*ProjectFetchConfig, error) {
	cfg := &ProjectFetchConfig{}
	if err := json.Unmarshal(config.Config, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// ParseProjectAnalysisConfig 解析 ProjectAnalysisConfig
func ParseProjectAnalysisConfig(config *types.CronjobConfig) (*ProjectAnalysisConfig, error) {
	cfg := &ProjectAnalysisConfig{}
	if err := json.Unmarshal(config.Config, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// ParseOrgRecommendationConfig 解析 OrgRecommendationConfig
func ParseOrgRecommendationConfig(config *types.CronjobConfig) (*OrgRecommendationConfig, error) {
	cfg := &OrgRecommendationConfig{}
	if err := json.Unmarshal(config.Config, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// ParseProjectSyncConfig 解析 ProjectSyncConfig
func ParseProjectSyncConfig(config *types.CronjobConfig) (*ProjectSyncConfig, error) {
	cfg := &ProjectSyncConfig{}
	if err := json.Unmarshal(config.Config, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// ParseProjectVectorizationConfig 解析 ProjectVectorizationConfig
func ParseProjectVectorizationConfig(config *types.CronjobConfig) (*ProjectVectorizationConfig, error) {
	cfg := &ProjectVectorizationConfig{}
	if err := json.Unmarshal(config.Config, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// FounderHexagonConfig 六边形创始人评估配置（用于补跑历史数据）
type FounderHexagonConfig struct {
	// BatchSize 每批处理数量
	BatchSize int `json:"batch_size"`
	// LLMConcurrency LLM 并发数
	LLMConcurrency int `json:"llm_concurrency"`
	// LLMProvider LLM 提供者: "aigc" 或 "aics"，默认 "aigc"
	LLMProvider LLMProvider `json:"llm_provider,omitempty"`
	// WorkflowToken AICS workflow token (用于 aics 模式)
	WorkflowToken string `json:"workflow_token,omitempty"`
	// Model LLM 模型名称 (用于 aigc 模式)
	Model string `json:"model,omitempty"`
	// SystemPrompt 系统提示词
	SystemPrompt string `json:"system_prompt,omitempty"`
	// ForceReanalyze 是否强制重新分析（即使已有hexagon结果）
	ForceReanalyze bool `json:"force_reanalyze,omitempty"`
}

// ParseFounderHexagonConfig 解析 FounderHexagonConfig
func ParseFounderHexagonConfig(config *types.CronjobConfig) (*FounderHexagonConfig, error) {
	cfg := &FounderHexagonConfig{}
	if err := json.Unmarshal(config.Config, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// SyncRequest 同步请求
type SyncRequest struct {
	// Page 页码，从 1 开始
	Page int `json:"page"`
	// PageSize 每页数量，建议不超过 50
	PageSize int `json:"pageSize"`
	// UpdatedAfter 仅获取此时间之后的更新
	UpdatedAfter *time.Time `json:"updated_after,omitempty"`
}

// SyncResponse 同步响应
type SyncResponse struct {
	// List 数据列表
	List []AnalysisItem `json:"list"`
	// Total 总数
	Total int64 `json:"total"`
	// Page 当前页码
	Page int `json:"page"`
	// PageSize 每页数量
	PageSize int `json:"pageSize"`
}

// AnalysisItem 单条分析数据
type AnalysisItem struct {
	// Conversation 会话信息
	Conversation ConversationInfo `json:"conversation"`
	// Analysis 分析信息
	Analysis AnalysisInfo `json:"analysis"`
}

// ConversationInfo 会话信息
type ConversationInfo struct {
	// UUID 会话 UUID
	UUID string `json:"uuid"`
	// Email 用户邮箱
	Email string `json:"email"`
	// Alias 别名（项目名称）
	Alias string `json:"alias,omitempty"`
	// Description 描述
	Description string `json:"description,omitempty"`
	// CreatedAt 创建时间
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt 更新时间
	UpdatedAt time.Time `json:"updated_at"`
}

// AnalysisInfo 分析信息
type AnalysisInfo struct {
	// ConversationId 会话 ID
	ConversationId string `json:"conversation_id"`
	// Version 版本号
	Version int `json:"version"`
	// AnalysisResult 完整分析结果
	AnalysisResult map[string]interface{} `json:"analysis_result"`
	// SummaryBrief 摘要简述
	SummaryBrief string `json:"summary_brief"`
	// ProjectScore 项目评分
	ProjectScore float64 `json:"project_score"`
	// ProjectLevel 项目评级
	ProjectLevel string `json:"project_level"`
	// VectorId 向量 ID
	VectorId string `json:"vector_id,omitempty"`
	// CreatedAt 创建时间
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt 更新时间
	UpdatedAt time.Time `json:"updated_at"`
}
