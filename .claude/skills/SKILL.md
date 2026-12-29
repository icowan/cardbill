---
name: go-cardbill-guidelines
description: cardbill Go backend development guidelines - Clean Architecture + go-kit + GORM + Multi-Tenancy best practices
---

# Claude Code Skills - 智融平台

This skills file defines common development patterns and workflows for the 智融平台 project.

**版本**: v0.1
**适用**: cardbill 后端项目
**技术栈**: Go 1.25+, go-kit, GORM, mysql, PostgreSQL

---

## 🚫 关键规则 (NEVER 违反)

1. **绝对禁止 TODO 注释** - 完整实现或停下来询问
2. **不使用 Temporary Mocks** - 只用 `mockgen` 生成的 Mock
3. **不单方面改业务逻辑** - 需要批准
4. **不使用 Unsafe Defaults** - 失败即报错
5. **不使用 context.Background()** - 始终传递原始 context
6. **数据库字段必须有 COMMENT** - 每个字段都要有业务含义注释，表要有 TableComment() 方法
7. **外部 HTTP 请求必须用 go-kit client** - 使用 `kithttp.NewClient` 而非 `http.Client.Do()`，以便链路追踪传播
8. **禁止在 repository 外直接访问 gorm.DB** - 只有 `internal/repository/` 下的模块可以调用 `repository.DB()`，其他模块必须通过 repository 接口访问数据库
9. **Repository 必须按业务域拆分** - 一业务域一包，禁止将多个不相关的表放在同一个 repository 包中

**⚠️ When Uncertain**: STOP coding → ASK for clarification → EXPLAIN what you need

---

## 📖 关于这份 Skill 文档

**定位**: AI 助手（Claude Code）快速参考
✅ 结构化模块化的代码模板
✅ 快速决策树、速查表、核心示例
✅ 为 AI 优化的格式

**自包含原则**:
✅ 本 Skill 包含 AI 需要的所有知识
✅ 按需加载 `resources/` 中的详细内容
❌ 不要读取 `docs/` 目录（docs/ 是给人类开发者的完整文档）

**如果 resources 内容不足？** 应该扩展 Skill，而不是引用 docs/

---

## 🎯 快速参考

| 任务 | 资源 |
|------|------|
| 编码规范 | [coding_standards.md](resources/coding_standards.md) |
| 创建 API 包 | 本文档 `Skill: Create New API Package` |
| 创建 Repository | 本文档 `Skill: Create Repository` |
| 数据库模型 | 本文档 `Skill: Database Model` |
| SSE 流式响应 | 本文档 `Skill: SSE Streaming Response` |
| 错误处理 | 本文档 `Skill: Error Handling` |
| Service 日志规范 | 本文档 `Skill: Service 日志规范` |
| 测试模式 | 本文档 `Skill: Testing` |
| 外部 HTTP 调用 | 本文档 `Skill: HTTP Client` |

---

## 🔑 Router 规范

**必须使用 `gorilla/mux`**，禁止使用 `go-chi/chi` 或其他路由库。

```go
import "github.com/gorilla/mux"

r := mux.NewRouter()
r.PathPrefix("/api/v1/auth").Handler(http.StripPrefix("/api/v1/auth", handler))
```

## Skill: Create New API Package

When creating a new API package in `internal/pkg/`, follow this go-kit pattern:

### Required Files Structure

```
internal/pkg/{package_name}/
├── service.go      # Service interface and implementation
├── endpoint.go     # go-kit endpoints
├── http.go         # HTTP handlers and routing
├── logging.go      # Logging middleware decorator
├── tracing.go      # Tracing middleware decorator
├── middleware.go   # Service middleware decorator
├── types.go        # Request and response types
└── instrumenting.go # (optional) Prometheus metrics
```

### 1. service.go Template

```go
package {package_name}

import (
    "context"
    
    "github.com/go-kit/log"
    
    "github.com/icowan/cardbill/internal/repository"
    "github.com/icowan/cardbill/internal/services"
)

// Service {package_name} 业务服务接口
type Service interface {
	// MethodName 方法描述
	MethodName(ctx context.Context, tenantId, sysUserId uint, req RequestType) (res *ResponseType, err error)
}

// CreationOptions 服务创建选项
type CreationOptions struct {
	// Add options here
	traceId string
	// logger for logging
	logger log.Logger
	// services 引用其他服务
	services services.Service
	// repository 引用仓库
	repository repository.Repository
}

// CreationOption 服务创建选项函数
type CreationOption func(*CreationOptions)

// WithLogger 设置日志
func WithLogger(logger log.Logger) CreationOption {
	return func(opts *CreationOptions) {
		opts.logger = log.With(logger, "pkg", "{package_name}")
	}
}

// WithTraceIdKey 设置 traceId key
func WithTraceIdKey(key string) CreationOption {
	return func(opts *CreationOptions) {
		opts.traceId = key
	}
}

// WithRepository 设置仓库
func WithRepository(repo repository.Repository) CreationOption {
	return func(opts *CreationOptions) {
		opts.repository = repo
	}
}

// WithServices 设置外部服务
func WithServices(svc services.Service) CreationOption {
	return func(opts *CreationOptions) {
		opts.services = svc
	}
}

type service struct {
	options *CreationOptions
}

// NewService 创建 {package_name} 业务服务
func NewService(
	opts ...CreationOption,
) Service {
	options := &CreationOptions{
		logger:  log.NewNopLogger(),
		traceId: "traceId",
		// Initialize other fields if necessary
	}
	for _, opt := range opts {
		opt(options)
	}
	return &service{
		options: options,
	}
}

// MethodName 方法实现描述
func (s *service) MethodName(ctx context.Context, tenantId, sysUserId uint, req RequestType) (res *ResponseType, err error) {
	// 1. 初始化带 traceId 的 logger
	logger := log.With(s.options.logger, s.options.traceId, ctx.Value(s.options.traceId))

	// 2. 业务逻辑处理
	data, err := s.options.repository.SomeDomain().GetData(ctx, req.ID)
	if err != nil {
		_ = level.Error(logger).Log(
			"action", "获取数据",
			"dataId", req.ID,
			"err", err,
		)
		return nil, err
	}

	// 3. 调用外部服务（可降级场景）
	extResult, err := s.options.services.External().Call(ctx, data)
	if err != nil {
		_ = level.Warn(logger).Log(
			"action", "调用外部服务",
			"dataId", req.ID,
			"err", err,
		)
		// 降级处理...
	}

	return res, nil
}
```

### 2. endpoint.go Template

```go
package {package_name}

import (
"context"

"github.com/go-kit/kit/endpoint"

"github.com/icowan/cardbill/internal/encode"
"github.com/icowan/cardbill/internal/middleware"
)

// Endpoints {package_name} 端点集合
type Endpoints struct {
	MethodNameEndpoint endpoint.Endpoint
}

// MakeEndpoints 创建端点集合
func MakeEndpoints(s Service, mdw map[string][]endpoint.Middleware) Endpoints {
	eps := Endpoints{
		MethodNameEndpoint: makeMethodNameEndpoint(s),
	}

	// 应用中间件
	for _, m := range mdw["{PackageName}"] {
		eps.MethodNameEndpoint = m(eps.MethodNameEndpoint)
	}

	return eps
}

func makeMethodNameEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		tenantId, ok := middleware.GetTenantId(ctx)
		if !ok {
			return nil, encode.InvalidParams.Wrapf(nil, "tenantId not found in context")
		}
		sysUserId, ok := middleware.GetAccountId(ctx)
		if !ok {
			return nil, encode.InvalidParams.Wrapf(nil, "sysUserId not found in context")
		}
		req := request.(RequestType)
		res, err := s.MethodName(ctx, tenantId, sysUserId, req)
		return encode.Response{
			Success: true,
			Code:    200,
			Data:    res,
		}, err
	}
}
```

### 3. http.go Template

```go
package {package_name}

import (
"context"
"io"
"net/http"

"github.com/go-kit/kit/endpoint"
kithttp "github.com/go-kit/kit/transport/http"
"github.com/gorilla/mux"
"github.com/pkg/errors"
"github.com/go-playground/validator/v10"

"github.com/icowan/cardbill/internal/encode"
)

// MakeHTTPHandler 创建 HTTP 路由处理器
func MakeHTTPHandler(s Service, mdw []endpoint.Middleware, opts []kithttp.ServerOption) http.Handler {
	validate = validator.New(validator.WithRequiredStructEnabled())

	var ems []endpoint.Middleware
	ems = append(ems, mdw...)

	var kitopts = []kithttp.ServerOption{
		kithttp.ServerBefore(func(ctx context.Context, request *http.Request) context.Context {
			vars := mux.Vars(request)
			if modelName, ok := vars["modelName"]; ok {
				ctx = context.WithValue(ctx, contextKeyModelName, modelName)
			}
			return ctx
		}),
	}
	kitopts = append(opts, kitopts...)

	eps := MakeEndpoints(s, map[string][]endpoint.Middleware{
		"{PackageName}": ems,
	})

	r := mux.NewRouter()

	// POST /endpoint - 需要解析请求体的端点
	r.Handle("/endpoint", kithttp.NewServer(
		eps.MethodNameEndpoint,
		decodeMethodNameRequest,
		encode.OpenAIResponse,
		kitopts...)).Methods(http.MethodPost)

	// GET /status - 无需解析请求体时，直接使用 NopRequestDecoder
	// r.Handle("/status", kithttp.NewServer(
	//     eps.StatusEndpoint,
	//     kithttp.NopRequestDecoder,
	//     encode.OpenAIResponse,
	//     kitopts...)).Methods(http.MethodGet)

	return r
}

func decodeMethodNameRequest(ctx context.Context, r *http.Request) (interface{}, error) {
	var req RequestType
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, errors.Wrap(err, "decode request error")
	}
	if err := validate.Struct(req); err != nil {
		return nil, errors.Wrap(err, "request valid error")
	}
	return req, nil
}
```

### 4. logging.go Template

```go
package {package_name}

import (
"context"
"time"

"github.com/go-kit/log"
"github.com/go-kit/log/level"
)
type logging struct {
	logger  log.Logger
	next    Service
	traceId string
}

// Middleware 中间件类型
type Middleware func(Service) Service

// NewLogging 创建日志中间件
func NewLogging(logger log.Logger, traceId string) Middleware {
	logger = log.With(logger, "pkg.{package_name}", "logging")
	return func(next Service) Service {
		return &logging{
			logger:  level.Info(logger),
			next:    next,
			traceId: traceId,
		}
	}
}

func (l *logging) MethodName(ctx context.Context, tenantId, sysUserId uint, req RequestType) (res *ResponseType, err error) {
	defer func(begin time.Time) {
		_ = l.logger.Log(
			l.traceId, ctx.Value(l.traceId),
			"method", "MethodName",
			"tenantId", tenantId,
			"sysUserId", sysUserId,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.MethodName(ctx, tenantId, sysUserId, req)
}
```

### 5. tracing.go Template

```go
package {package_name}

import (
	"context"

	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
)

type tracing struct {
	next   Service
	tracer opentracing.Tracer
}

// NewTracing 创建链路追踪中间件
func NewTracing(tracer opentracing.Tracer) Middleware {
	return func(next Service) Service {
		return &tracing{
			next:   next,
			tracer: tracer,
		}
	}
}

func (t *tracing) MethodName(ctx context.Context, tenantId, sysUserId uint, req RequestType) (res *ResponseType, err error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "MethodName",
		opentracing.Tag{Key: string(ext.Component), Value: "pkg.{package_name}"},
	)
	defer func() {
		span.LogKV("tenantId", tenantId, "sysUserId", sysUserId, "err", err)
		span.Finish()
	}()
	return t.next.MethodName(ctx, tenantId, sysUserId, req)
}
```

### 6. Register in service_api.go

After creating the package, register it in `cmd/service/service_api.go`:

```go
import "{package_name_import}"

// In startApiHttpServer function, add:
{package_name}Svc = {package_name}.NewService(traceId, logger, apiSvc, Store)
{package_name}Svc = {package_name}.NewLogging(logger, traceId)({package_name}Svc)

// Add HTTP handler:
r.PathPrefix("/api/{package_name}").Handler(
http.StripPrefix("/api/{package_name}",
{package_name}.MakeHTTPHandler({package_name}Svc, ems, opts)))
```

### 7. types.go Template

```go
package {package_name}

// RequestType {package_name} 请求类型
type RequestType struct {
	FieldName string `json:"field_name" validate:"required"`
	PageNum   int    `json:"page_num" validate:"omitempty,min=1"`
	PageSize  int    `json:"page_size" validate:"omitempty,min=1,max=100"`
}

// ResponseType {package_name} 响应类型
type ResponseType struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

// ListResponse 列表响应
type ListResponse struct {
	Items []*ResponseType `json:"items"`
	Total int64           `json:"total"`
}
```

---

## Skill: Create Repository

When creating a new repository in `internal/repository/`:

### ⚠️ 强制规范：一业务域一包

**Repository 必须按业务域拆分为独立包**，遵循"一张表或一组紧密关联表一个包"原则。

| 规则 | 说明 |
|------|------|
| 单一职责 | 每个包只负责一个业务域的数据访问 |
| 独立接口 | 每个包有自己的 `Service` 接口 |
| 完整装饰器 | 每个包必须包含 logging.go 和 tracing.go |
| 主接口暴露 | 通过 repository.go 主接口暴露访问方法 |

### 目录结构

```
internal/repository/
├── repository.go           # 主接口，聚合所有子仓储
├── auth/                   # 认证域
│   ├── service.go
│   ├── logging.go
│   └── tracing.go
├── organization/           # 机构域
│   ├── service.go
│   ├── logging.go
│   └── tracing.go
├── project/                # 项目域
│   ├── service.go
│   ├── logging.go
│   └── tracing.go
├── conversation/           # 对话域
│   ├── service.go
│   ├── logging.go
│   └── tracing.go
├── wechat/                 # 微信绑定域
│   ├── service.go
│   ├── logging.go
│   └── tracing.go
├── smslog/                 # 短信日志域
│   ├── service.go
│   ├── logging.go
│   └── tracing.go
└── types/                  # 共享类型定义
    └── *.go
```

### 1. Add Interface to internal/repository/repository.go

```go
type Repository interface {
// ... existing methods
{Domain}() {domain}.Repository
}
```

### 2. service.go Template

```go
package {domain}

import (
"context"

"gorm.io/gorm"

"github.com/icowan/cardbill/internal/repository/types"
)

// Repository {domain} 仓库接口
type Repository interface {
	// Create Method description
	Create(ctx context.Context, data *types.
{DomainModel}) error
List(ctx context.Context, page, pageSize int, preloads ...string) (res []*types.{DomainModel}, total int64, int error)
}
type repository struct {
	db *gorm.DB
}

// New 创建 {domain} 仓库
func New(db *gorm.DB) Repository {
	return &repository{
		db: db,
	}
}

// Create 创建记录
func (r *repository) Create(ctx context.Context, data *types.{DomainModel}) error {
	return r.db.WithContext(ctx).Create(data).Error
}

// List 分页查询
func (r *repository) List(ctx context.Context, page, pageSize int, preloads ...string) (res []*types.{DomainModel}, total int64, err error) {
	db := r.db.WithContext(ctx).Model(&types.{DomainModel}{})

	if err = db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	for _, preload := range preloads {
		db = db.Preload(preload)
	}

	offset := (page - 1) * pageSize
	if err = db.Offset(offset).Limit(pageSize).Find(&res).Error; err != nil {
		return nil, 0, err
	}
	return res, total, nil
}
```

### 3. logging.go Template (Repository)

```go
package {domain}

import (
	"context"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"

	"github.com/icowan/cardbill/internal/repository/types"
)

type logging struct {
	logger  log.Logger
	next    Repository
	traceId string
}

func NewLogging(logger log.Logger, traceId string) func(Repository) Repository {
	logger = log.With(logger, "repository", "{domain}")
	return func(next Repository) Repository {
		return &logging{
			logger:  level.Info(logger),
			next:    next,
			traceId: traceId,
		}
	}
}

func (l *logging) Create(ctx context.Context, data *types.{DomainModel}) (err error) {
	defer func(begin time.Time) {
		_ = l.logger.Log(
			l.traceId, ctx.Value(l.traceId),
			"method", "Create",
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.Create(ctx, data)
}

func (l *logging) List(ctx context.Context, page, pageSize int, preloads ...string) (res []*types.{DomainModel}, total int64, err error) {
	defer func(begin time.Time) {
		_ = l.logger.Log(
			l.traceId, ctx.Value(l.traceId),
			"method", "List",
			"page", page,
			"pageSize", pageSize,
			"total", total,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.List(ctx, page, pageSize, preloads...)
}
```

### 4. tracing.go Template (Repository)

```go
package {domain}

import (
	"context"

	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"

	"github.com/icowan/cardbill/internal/repository/types"
)

type tracing struct {
	next   Repository
	tracer opentracing.Tracer
}

func NewTracing(tracer opentracing.Tracer) func(Repository) Repository {
	return func(next Repository) Repository {
		return &tracing{
			next:   next,
			tracer: tracer,
		}
	}
}

func (t *tracing) Create(ctx context.Context, data *types.{DomainModel}) (err error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.{domain}.Create",
		opentracing.Tag{Key: string(ext.Component), Value: "repository.{domain}"},
	)
	defer func() {
		span.LogKV("err", err)
		span.Finish()
	}()
	return t.next.Create(ctx, data)
}

func (t *tracing) List(ctx context.Context, page, pageSize int, preloads ...string) (res []*types.{DomainModel}, total int64, err error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.{domain}.List",
		opentracing.Tag{Key: string(ext.Component), Value: "repository.{domain}"},
	)
	defer func() {
		span.LogKV("page", page, "pageSize", pageSize, "total", total, "err", err)
		span.Finish()
	}()
	return t.next.List(ctx, page, pageSize, preloads...)
}
```

---

## Skill: SSE Streaming Response

When implementing Server-Sent Events streaming:

```go

func encodeStreamResponse(ctx context.Context, w http.ResponseWriter, response interface{}) error {
resp, ok := response.(encode.Response)
if !ok {
w.WriteHeader(http.StatusInternalServerError)
return encode.InvalidParams.Wrap(errors.New("invalid response type"))
}
if !resp.Stream {
return encode.OpenAIJsonResponse(ctx, w, resp.Data)
}

w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
w.Header().Set("Cache-Control", "no-cache")
w.Header().Set("Connection", "keep-alive")
w.Header().Set("Transfer-Encoding", "chunked")
w.WriteHeader(http.StatusOK)

flusher, ok := w.(http.Flusher)
if !ok {
return errors.New("streaming not supported")
}

return streamEvents(ctx, w, flusher, resp.Data)
}


func streamEvents(ctx context.Context, w http.ResponseWriter, flusher http.Flusher, stream interface{}) error {
// 使用类型断言处理流
switch s := stream.(type) {
case interface{ Next() bool }:
type currentGetter interface {
Current() responses.ResponseStreamEventUnion
Err() error
}
cg, ok := s.(currentGetter)
if !ok {
return errors.New("stream does not implement Current()")
}

for s.Next() {
event := cg.Current()
_, _ = w.Write([]byte(fmt.Sprintf("event: %s\n", event.EventType)))
_, _ = w.Write([]byte(fmt.Sprintf("data: %s\n\n", event.RawJSON())))
flusher.Flush()
}

if cg.Err() != nil {
_, _ = w.Write([]byte(fmt.Sprintf("event: error\n")))
_, _ = w.Write([]byte(fmt.Sprintf("data: %s\n\n", `{"error": "`+cg.Err().Error()+`"}`)))
flusher.Flush()
}
flusher.Flush()
default:
return errors.New("unknown stream type")
}

return nil
}

```

---

## Skill: Database Model

When creating a new database model in `internal/repository/types/`:

### ⚠️ 强制规范：COMMENT 必须存在

**每个字段都必须有 COMMENT 注释**，描述该字段的业务含义。这是强制性规范，不可遗漏。

| 规则 | 说明 | 示例 |
|------|------|------|
| 字段 COMMENT | 每个字段必须有 `COMMENT:` 标签 | `COMMENT:'用户手机号'` |
| 表 COMMENT | TableComment() 方法返回表注释 | `return "用户账户表"` |
| 关联字段 | 说明关联的目标表 | `COMMENT:'关联聊天频道ID'` |
| 状态字段 | 说明状态值含义 | `COMMENT:'状态:active-激活,disabled-禁用'` |

### 模板

```go
package types

import "gorm.io/gorm"

// {ModelName} 模型描述（代码注释也要有）
type {ModelName} struct {
	gorm.Model
	// Name 用户名称
	Name      string `gorm:"column:name;size:64;not null;index;COMMENT:'用户名称'"`
	// UUID 唯一标识符
	UUID      string `gorm:"column:uuid;size:36;unique;NOT NULL;COMMENT:'唯一标识符'"`
	// Phone 用户手机号
	Phone     string `gorm:"column:phone;size:20;index;COMMENT:'用户手机号'"`
	// Status 账户状态
	Status    string `gorm:"column:status;type:varchar(24);default:'active';COMMENT:'账户状态:active-激活,disabled-禁用'"`
	// ChannelId 关联的聊天频道ID
	ChannelId uint   `gorm:"column:channel_id;NOT NULL;index;COMMENT:'关联聊天频道ID'"`

	// Relations（关联关系不需要 COMMENT）
	Channel ChatChannels `gorm:"foreignKey:ChannelId;references:ID"`
}

// TableName 表名
func (*{ModelName}) TableName() string {
	return "{table_name}"
}

// TableComment 表注释（必须实现）
func (*{ModelName}) TableComment() string {
	return "{表的业务描述，如：用户账户表}"
}
```

### COMMENT 规范检查清单

在创建或修改数据库模型时，确保：

- [ ] 每个字段都有 `COMMENT:'描述'` 标签
- [ ] COMMENT 内容清晰描述字段的业务含义
- [ ] 状态/枚举字段的 COMMENT 包含所有可能值的说明
- [ ] 外键字段的 COMMENT 说明关联的目标表
- [ ] 实现 `TableComment()` 方法返回表注释
- [ ] 代码注释与 COMMENT 内容保持一致

### 错误示例 ❌

```go
// 缺少 COMMENT 的字段 - 禁止
Name string `gorm:"column:name;size:64;not null"`

// COMMENT 内容为空或无意义 - 禁止
Name string `gorm:"column:name;COMMENT:''"`
Name string `gorm:"column:name;COMMENT:'name'"`
```

### 正确示例 ✅

```go
// COMMENT 清晰描述业务含义
Name  string `gorm:"column:name;size:64;not null;COMMENT:'用户真实姓名'"`
Phone string `gorm:"column:phone;size:20;index;COMMENT:'用户手机号，用于登录验证'"`
Role  string `gorm:"column:role;size:32;COMMENT:'用户角色:admin-管理员,member-普通成员,guest-访客'"`
OrgId uint   `gorm:"column:org_id;index;COMMENT:'所属机构ID，关联organization表'"`
```

After creating, run:

```bash
make generate
```

---

## Skill: Testing

### Unit Test Pattern

```go
package {package }_test

import (
"context"
"testing"

"github.com/stretchr/testify/assert"
)

func TestMethodName(t *testing.T) {
	ctx := context.Background()

	// Setup
	svc := NewService(...)

	// Test
	result, err := svc.MethodName(ctx, input)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
}
```

### Integration Test Pattern

```go
//go:build integration

package tests

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIntegration(t *testing.T) {
	apiSvc, err := Init()
	assert.NoError(t, err)

	// Test with real services
}
```

Run integration tests:

```bash
go test -tags=integration ./tests/...
```

---

## Skill: Error Handling

Use the encode package for error responses:

```go
import "github.com/icowan/cardbill/internal/encode"

// Common errors
encode.InvalidParams.Wrap(err)
encode.ErrServerStartDbConnect.Wrap(err)

// Custom error response
return nil, errors.Errorf("model not found: %s", modelName)
```

---

## Skill: Service 日志规范

`internal/pkg/` 下各模块 service.go 中的业务方法必须遵循以下日志规范：

### 1. 方法开头初始化 logger

每个业务方法开头必须创建带 traceId 的 logger：

```go
func (s *service) MethodName(ctx context.Context, ...) (..., error) {
    logger := log.With(s.options.logger, s.options.traceId, ctx.Value(s.options.traceId))
    // ...
}
```

### 2. 错误日志记录规范

当处理逻辑或调用函数返回错误时，根据错误严重程度记录日志：

| 级别 | 使用场景 | 示例 |
|------|---------|------|
| `level.Error` | 业务关键错误，必须处理 | 数据库操作失败、核心业务逻辑错误 |
| `level.Warn` | 可降级处理的错误 | 外部服务调用失败但有兜底方案 |
| `level.Info` | 重要业务节点 | 关键操作完成 |
| `level.Debug` | 调试信息 | 详细执行过程 |

### 3. 日志格式

```go
_ = level.Error(logger).Log(
    "action", "正在做什么",      // 当前操作描述
    "key1", value1,              // 关键业务字段
    "key2", value2,              // 其他相关信息
    "err", err,                  // 错误信息（放最后）
)
```

### 4. 完整示例

```go
func (s *service) CreateOrder(ctx context.Context, accountId uint, req CreateOrderRequest) (*OrderResponse, error) {
    // 1. 初始化 logger
    logger := log.With(s.options.logger, s.options.traceId, ctx.Value(s.options.traceId))

    // 2. 查询用户
    user, err := s.options.repository.Auth().GetAccountByID(ctx, accountId)
    if err != nil {
        _ = level.Error(logger).Log(
            "action", "查询用户",
            "accountId", accountId,
            "err", err,
        )
        return nil, err
    }

    // 3. 调用外部服务（可降级）
    extData, err := s.options.services.External().GetData(ctx, req.ProductID)
    if err != nil {
        _ = level.Warn(logger).Log(
            "action", "获取外部数据",
            "productId", req.ProductID,
            "err", err,
        )
        // 降级处理，使用默认值
        extData = defaultExtData
    }

    // 4. 创建订单
    order, err := s.options.repository.Order().Create(ctx, &types.Order{...})
    if err != nil {
        _ = level.Error(logger).Log(
            "action", "创建订单",
            "accountId", accountId,
            "productId", req.ProductID,
            "err", err,
        )
        return nil, err
    }

    return &OrderResponse{ID: order.ID}, nil
}
```

---

## Skill: Context Values

Standard context keys used in this project:

```go
// Sys User ID (set by system user id middleware)
sysUserId := ctx.Value("ctx-sys-user-id").(uint)

// Trace ID (for distributed tracing)
traceId := ctx.Value("traceId").(string)

// Tenant info
tenantId := ctx.Value("tenantId").(uint)
```

### Middleware 工具函数

```go
import "github.com/icowan/cardbill/internal/middleware"

// 在 Endpoint 中获取用户信息 (推荐)
tenantId, ok := middleware.GetTenantId(ctx)
sysUserId, ok := middleware.GetAccountId(ctx)

// 获取 Claims
claims, ok := middleware.GetClaims(ctx)
```

---

## Skill: HTTP Client (External API Calls)

当需要调用外部 HTTP API 时，**必须使用 go-kit HTTP client**，以便链路追踪能够正确传播。

### ⚠️ 强制规范

| 规则 | 说明 |
|------|------|
| 使用 `kithttp.NewClient` | 禁止直接使用 `http.Client.Do()` |
| 传递 `clientOptions` | 用于注入 tracing 中间件 |
| 通过 endpoint 调用 | 确保 context 正确传递 |
| JSON 请求用 `kithttp.EncodeJSONRequest` | 无特殊需求不要手动序列化 JSON |
| Header 通过 `kithttp.ClientBefore()` 设置 | 不要在 request encoder 里混写 header |
| 无需 decode 时用 `kithttp.NopRequestDecoder` | 不要写空的 decode 函数 |

### 错误示例 ❌

```go
// 禁止：直接使用 http.Client
resp, err := s.httpClient.Do(req)
```

### 正确示例 ✅

```go
package externalapi

import (
    "context"
    "io"
    "net/http"
    "net/url"

    kithttp "github.com/go-kit/kit/transport/http"
    "github.com/pkg/errors"
)

// CreationOptions 服务创建选项
type CreationOptions struct {
    baseURL       string
    apiKey        string
    // clientOptions go-kit HTTP client options for tracing propagation
    clientOptions []kithttp.ClientOption
}

// WithClientOptions sets the go-kit HTTP client options (for tracing propagation)
func WithClientOptions(opts ...kithttp.ClientOption) CreationOption {
    return func(o *CreationOptions) {
        o.clientOptions = opts
    }
}

// CallExternalAPI 调用外部 API
func (s *service) CallExternalAPI(ctx context.Context, req Request) (*Response, error) {
    // 1. 解析目标 URL
    targetURL, err := url.Parse(s.opts.baseURL + "/api/endpoint")
    if err != nil {
        return nil, errors.Wrap(err, "parse url failed")
    }

    // 2. 组装 clientOptions：自定义 Header 通过 ClientBefore 设置
    clientOpts := append([]kithttp.ClientOption{
        kithttp.ClientBefore(func(ctx context.Context, r *http.Request) context.Context {
            r.Header.Set("Authorization", "Bearer "+s.opts.apiKey)
            return ctx
        }),
    }, s.opts.clientOptions...)

    // 3. 创建 go-kit HTTP client endpoint
    //    JSON 请求直接使用 kithttp.EncodeJSONRequest
    ep := kithttp.NewClient(
        http.MethodPost,
        targetURL,
        kithttp.EncodeJSONRequest, // JSON 请求直接使用，无需手动序列化
        // Response decoder
        func(ctx context.Context, resp *http.Response) (interface{}, error) {
            respBody, err := io.ReadAll(resp.Body)
            if err != nil {
                return nil, errors.Wrap(err, "read response failed")
            }

            if resp.StatusCode != http.StatusOK {
                return nil, errors.Errorf("api failed: status %d, body: %s", resp.StatusCode, respBody)
            }

            var result Response
            if err := json.Unmarshal(respBody, &result); err != nil {
                return nil, errors.Wrap(err, "unmarshal response failed")
            }
            return &result, nil
        },
        clientOpts..., // 传递 clientOptions 以启用 tracing + 自定义 Header
    ).Endpoint()

    // 4. 通过 endpoint 执行请求（自动传播 tracing）
    resp, err := ep(ctx, req) // 直接传结构体，EncodeJSONRequest 会自动序列化
    if err != nil {
        return nil, errors.Wrap(err, "api request failed")
    }

    return resp.(*Response), nil
}
```

### 初始化时传入 ClientOptions

```go
// cmd/service/service.go 或服务初始化处

import (
    kithttp "github.com/go-kit/kit/transport/http"
    "github.com/go-kit/kit/tracing/opentracing"
    stdopentracing "github.com/opentracing/opentracing-go"
)

// 创建带有 tracing 的 clientOptions
var clientOpts []kithttp.ClientOption
if otTracer != nil {
    clientOpts = append(clientOpts,
        kithttp.ClientBefore(opentracing.ContextToHTTP(otTracer, logger)),
    )
}

// 初始化服务时传入
externalSvc := externalapi.New(
    externalapi.WithBaseURL("https://api.example.com"),
    externalapi.WithClientOptions(clientOpts...),
)
```

### 为什么必须使用 go-kit HTTP client？

1. **链路追踪传播**: `kithttp.ClientBefore` 会自动将 tracing span 注入到 HTTP headers
2. **统一的请求/响应处理**: 通过 encoder/decoder 模式，代码更清晰
3. **与 go-kit 生态一致**: 与服务端使用相同的模式，便于维护

---

## Skill: Repository 访问规范

### ⚠️ 强制规范：禁止在 repository 外直接访问 gorm.DB

**只有 `internal/repository/` 目录下的模块可以直接调用 `repository.DB()` 访问数据库。**

其他任何模块（包括 `internal/pkg/`、`internal/cronjob/`、`internal/services/` 等）都必须通过 repository 接口访问数据库。

### 为什么？

1. **关注点分离**: 数据访问逻辑应封装在 repository 层
2. **可测试性**: repository 接口易于 mock，便于单元测试
3. **一致性**: 所有数据库操作都经过 repository 的装饰器（logging、tracing、cache）
4. **可维护性**: 数据库表结构变更只影响 repository 层

### 错误示例 ❌

```go
// internal/cronjob/manager.go - 禁止
func (m *manager) Init(ctx context.Context) error {
    if err := m.repository.DB().WithContext(ctx).
        Where("enabled = ?", true).
        Find(&configs).Error; err != nil {
        // ...
    }
}

// internal/pkg/investauth/service.go - 禁止
if err := s.opts.repository.DB().Create(account).Error; err != nil {
    // ...
}
```

### 正确做法 ✅

1. 在 `internal/repository/{domain}/` 中添加相应方法
2. 在主 repository 接口中暴露该子仓储
3. 通过 repository 接口调用

```go
// Step 1: 在 internal/repository/cronjob/service.go 中添加方法
func (r *repository) ListEnabledConfigs(ctx context.Context) ([]types.CronjobConfig, error) {
    var configs []types.CronjobConfig
    err := r.db.WithContext(ctx).Where("enabled = ?", true).Find(&configs).Error
    return configs, err
}

// Step 2: 在 internal/repository/repository.go 中添加接口
type Repository interface {
    // ...existing methods
    Cronjob() cronjob.Service
}

// Step 3: 在业务代码中通过接口调用
func (m *manager) Init(ctx context.Context) error {
    configs, err := m.repository.Cronjob().ListEnabledConfigs(ctx)
    // ...
}
```

### 检查清单

在编写代码时，确保：

- [ ] 没有在 `internal/repository/` 之外调用 `repository.DB()`
- [ ] 所有数据库操作都通过 repository 接口进行
- [ ] 新增数据库操作需求时，先在 repository 中添加相应方法
- [ ] repository 方法有对应的 logging 和 tracing 装饰器

---

## Common Commands

```bash
# Build
make build

# Run locally
make run

# Generate database tables
make generate

# Run tests
go test ./...

# Run specific test
go test -v -run TestName ./path/to/package/...

# Run integration tests
go test -tags=integration ./tests/...

# Tidy dependencies
make mod-tidy
```
