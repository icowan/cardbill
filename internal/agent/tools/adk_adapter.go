package tools

import (
	"fmt"

	llmmodel "google.golang.org/adk/model"
	adktool "google.golang.org/adk/tool"
	"google.golang.org/genai"
)

// AdaptTool 将内部 Tool 接口包装为 ADK tool.Tool，供 llmagent.Config.Tools 使用。
// 直接实现 ADK 所需的接口，不使用 functiontool.New 以避免输入参数的严格类型验证
// （LLM 可能把 string 类型字段返回为 integer，如 adcode "110000" → 110000）。
func AdaptTool(t Tool) adktool.Tool {
	return &adaptedTool{inner: t}
}

// adaptedTool 实现 ADK 的 tool.Tool + toolinternal.FunctionTool + toolinternal.RequestProcessor。
type adaptedTool struct {
	inner Tool
}

func (a *adaptedTool) Name() string        { return a.inner.Name() }
func (a *adaptedTool) Description() string { return a.inner.Description() }
func (a *adaptedTool) IsLongRunning() bool { return false }

// Declaration 返回带有正确参数 schema 的 FunctionDeclaration，供 LLM 识别工具定义。
func (a *adaptedTool) Declaration() *genai.FunctionDeclaration {
	decl := &genai.FunctionDeclaration{
		Name:        a.inner.Name(),
		Description: a.inner.Description(),
	}
	if schema := a.inner.ParameterSchema(); schema != nil {
		decl.Parameters = schema
	}
	return decl
}

// ProcessRequest 将工具声明打包到 LLMRequest 中（ADK 在 preprocess 阶段调用）。
func (a *adaptedTool) ProcessRequest(ctx adktool.Context, req *llmmodel.LLMRequest) error {
	name := a.Name()

	if req.Tools == nil {
		req.Tools = make(map[string]any)
	}
	if _, ok := req.Tools[name]; ok {
		return fmt.Errorf("duplicate tool: %q", name)
	}
	req.Tools[name] = a

	if req.Config == nil {
		req.Config = &genai.GenerateContentConfig{}
	}
	decl := a.Declaration()
	if decl == nil {
		return nil
	}
	// 查找已有的 FunctionDeclarations 容器，合并到同一个 genai.Tool
	var funcTool *genai.Tool
	for _, t := range req.Config.Tools {
		if t != nil && t.FunctionDeclarations != nil {
			funcTool = t
			break
		}
	}
	if funcTool == nil {
		req.Config.Tools = append(req.Config.Tools, &genai.Tool{
			FunctionDeclarations: []*genai.FunctionDeclaration{decl},
		})
	} else {
		funcTool.FunctionDeclarations = append(funcTool.FunctionDeclarations, decl)
	}
	return nil
}

// Run 执行工具，不对输入做 JSON Schema 验证。
func (a *adaptedTool) Run(ctx adktool.Context, args any) (map[string]any, error) {
	m, ok := args.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("unexpected args type, got: %T", args)
	}

	// 将可能被 JSON 解析为 float64 的数值字段转为 string（LLM 常见行为）
	if schema := a.inner.ParameterSchema(); schema != nil {
		coerceArgsToSchema(m, schema)
	}

	result, err := a.inner.Execute(ctx, m)
	if err != nil {
		return nil, err
	}
	if result.IsError {
		errMsg := "tool execution error"
		if e, ok := result.Content["error"]; ok {
			errMsg = fmt.Sprintf("%v", e)
		}
		return result.Content, fmt.Errorf("%s", errMsg)
	}
	return result.Content, nil
}

// coerceArgsToSchema 根据 schema 定义的类型对参数做宽松类型转换。
// 例如 LLM 返回 city: 110000（float64），schema 要求 string → 转为 "110000"。
func coerceArgsToSchema(args map[string]any, schema *genai.Schema) {
	if schema == nil || len(schema.Properties) == 0 {
		return
	}
	for name, propSchema := range schema.Properties {
		val, exists := args[name]
		if !exists || val == nil {
			continue
		}
		switch propSchema.Type {
		case genai.TypeString:
			if _, ok := val.(string); !ok {
				args[name] = fmt.Sprintf("%v", val)
			}
		case genai.TypeInteger:
			if v, ok := val.(float64); ok {
				args[name] = int64(v)
			}
		}
	}
}
