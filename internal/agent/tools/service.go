package tools

import (
	"context"
	"fmt"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"google.golang.org/genai"

	adktool "google.golang.org/adk/tool"
)

// Service 工具注册表接口
type Service interface {
	// GetTool 按名称获取工具
	GetTool(name string) Tool
	// GetToolDeclarations 返回指定工具的 genai.Tool 声明列表
	GetToolDeclarations(toolNames []string) []*genai.Tool
	// ExecuteTool 按名称执行工具
	ExecuteTool(ctx context.Context, name string, args map[string]any) (*ToolResult, error)
	// ToADKTools 将指定工具转换为 ADK tool.Tool 列表
	ToADKTools(toolNames []string) ([]adktool.Tool, error)
	// ToAllADKTools 将全部注册工具转换为 ADK tool.Tool 列表
	ToAllADKTools() ([]adktool.Tool, error)
}

type service struct {
	logger log.Logger
	tools  map[string]Tool
}

// New 创建工具注册表
func New(logger log.Logger, tools ...Tool) Service {
	toolMap := make(map[string]Tool, len(tools))
	for _, t := range tools {
		toolMap[t.Name()] = t
		_ = level.Info(logger).Log("msg", "注册聊天工具", "tool", t.Name())
	}
	return &service{
		logger: logger,
		tools:  toolMap,
	}
}

func (s *service) GetTool(name string) Tool {
	return s.tools[name]
}

func (s *service) GetToolDeclarations(toolNames []string) []*genai.Tool {
	var declarations []*genai.FunctionDeclaration
	for _, name := range toolNames {
		t, ok := s.tools[name]
		if !ok {
			_ = level.Warn(s.logger).Log("msg", "工具不存在", "tool", name)
			continue
		}
		declarations = append(declarations, &genai.FunctionDeclaration{
			Name:        t.Name(),
			Description: t.Description(),
			Parameters:  t.ParameterSchema(),
		})
	}
	if len(declarations) == 0 {
		return nil
	}
	return []*genai.Tool{
		{FunctionDeclarations: declarations},
	}
}

func (s *service) ExecuteTool(ctx context.Context, name string, args map[string]any) (*ToolResult, error) {
	t, ok := s.tools[name]
	if !ok {
		return nil, fmt.Errorf("tool %q not found", name)
	}

	result, err := t.Execute(ctx, args)
	if err != nil {
		_ = level.Error(s.logger).Log("msg", "工具执行失败", "tool", name, "err", err)
		return &ToolResult{
			Content: map[string]any{"error": err.Error()},
			IsError: true,
		}, nil
	}

	return result, nil
}

func (s *service) ToAllADKTools() ([]adktool.Tool, error) {
	names := make([]string, 0, len(s.tools))
	for name := range s.tools {
		names = append(names, name)
	}
	return s.ToADKTools(names)
}

func (s *service) ToADKTools(toolNames []string) ([]adktool.Tool, error) {
	var adkTools []adktool.Tool
	for _, name := range toolNames {
		t, ok := s.tools[name]
		if !ok {
			_ = level.Warn(s.logger).Log("msg", "工具不存在，跳过 ADK 适配", "tool", name)
			continue
		}
		adkTools = append(adkTools, AdaptTool(t))
	}
	return adkTools, nil
}
