package tools

import (
	"context"

	"google.golang.org/genai"
)

// Tool 聊天工具接口
type Tool interface {
	// Name 返回工具名称
	Name() string
	// Description 返回工具描述
	Description() string
	// ParameterSchema 返回参数的 JSON Schema
	ParameterSchema() *genai.Schema
	// Execute 执行工具
	Execute(ctx context.Context, args map[string]any) (*ToolResult, error)
}

// ToolResult 工具执行结果
type ToolResult struct {
	// Content 结果内容（将作为 FunctionResponse 回传 LLM）
	Content map[string]any
	// IsError 是否为错误结果
	IsError bool
}
