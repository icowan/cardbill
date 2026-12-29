### 项目目录结构

```
cardbill/
├── cmd/
│   ├── main.go                      # 程序入口
│   └── service/
│       ├── service.go               # 核心服务初始化 (DB/Redis/Logger/Tracer)
│       ├── service_api.go           # HTTP API 服务启动和路由注册
│       ├── service_rdb.go           # Redis 客户端初始化
│       ├── service_tracer.go        # Jaeger 链路追踪初始化
│       ├── service_pprof.go         # pprof 性能分析
│       ├── service_gen.go           # 数据库表生成命令
│       └── service_job.go           # 后台任务/CronJob
├── internal/
│   ├── encode/                      # 响应编码
│   │   ├── response.go              # 统一响应结构 (encode.Response)
│   │   └── responsestatus.go        # 错误码定义
│   ├── endpoint/                    # 通用 Endpoint 工具
│   │   └── endpoint.go
│   ├── jwt/                         # JWT 认证
│   ├── logging/                     # 日志处理器
│   ├── middleware/                  # HTTP/Endpoint 中间件
│   │   ├── tracing.go               # 链路追踪中间件
│   │   ├── audit.go                 # 审计中间件
│   │   ├── limitter.go              # 限流中间件
│   │   └── asd.go                   # 认证/租户校验中间件
│   ├── pkg/                         # API 业务包 (go-kit 模式)
│   │   └── auth/                    # 认证模块示例
│   │       ├── service.go           # Service 接口和实现
│   │       ├── service_test.go      # Service 单元测试
│   │       ├── endpoint.go          # Endpoints 定义
│   │       ├── http.go              # HTTP Handler (gorilla/mux)
│   │       ├── http_test.go         # HTTP Handler 测试
│   │       ├── logging.go           # Logging 装饰器
│   │       ├── tracing.go           # Tracing 装饰器
│   │       ├── types.go             # 请求/响应类型
│   │       └── ldap.go              # LDAP 客户端
│   ├── repository/                  # 数据仓库层
│   │   ├── repository.go            # Repository 接口聚合
│   │   ├── auth/                    # 认证仓库
│   │   │   ├── service.go           # 仓库实现
│   │   │   ├── logging.go           # Logging 装饰器
│   │   │   └── tracing.go           # Tracing 装饰器
│   │   └── types/                   # 数据模型 (GORM Models)
│   │       ├── account.go
│   │       ├── sys_account.go
│   │       ├── tenant.go
│   │       └── ...
│   ├── services/                    # 外部服务聚合层
│   │   ├── services.go              # Service 接口聚合
│   │   ├── s3/                      # S3 对象存储
│   │   ├── aics/                    # AI 服务
│   │   ├── alarm/                   # 告警服务 (企微机器人)
│   │   ├── consul/                  # Consul 服务发现
│   │   └── serapi/                  # 搜索 API
│   └── util/                        # 工具函数
│       ├── context.go
│       ├── string.go
│       ├── time.go
│       ├── rsa.go
│       ├── aes.go
│       └── ...
├── tests/                           # 集成测试
├── docs/                            # 文档
├── docker/                          # Docker 配置
├── migrations/                      # 数据库迁移
└── storage/                         # 本地存储
```

**严格遵循go-kit编码规范！！！**

## 请求处理流程

```
┌──────────────────────────────────────────────────────────────────────────────┐
│                            HTTP Request Flow                                  │
└──────────────────────────────────────────────────────────────────────────────┘

  Client Request
       │
       ▼
┌──────────────────┐
│  gorilla/mux     │  路由匹配: r.PathPrefix("/api/v1/auth")
│  Router          │
└──────────────────┘
       │
       ▼
┌──────────────────┐
│  accessControl   │  设置 CORS Headers, 请求日志, Tracing Context
│  Handler         │
└──────────────────┘
       │
       ▼
┌──────────────────┐
│  kithttp.Server  │  ServerBefore: PopulateRequestContext, Token 提取
│  Options         │  ServerAfter: 响应时间计算, TraceId Header
└──────────────────┘
       │
       ▼
┌──────────────────┐
│  Endpoint        │  Middleware Chain (顺序从后往前执行):
│  Middleware      │
│                  │  1. TokenBucketLimitter  - 限流
│                  │  2. TracingMiddleware    - 链路追踪
│                  │  3. CheckAuthMiddleware  - JWT 验证 (可选)
│                  │  4. CheckTenantMiddleware - 租户验证 (可选)
└──────────────────┘
       │
       ▼
┌──────────────────┐
│  Decode Request  │  JSON 解析 + validator/v10 校验
│  (http.go)       │
└──────────────────┘
       │
       ▼
┌──────────────────┐
│  Endpoint        │  从 Context 提取 tenantId, sysUserId
│  (endpoint.go)   │  调用 Service 方法
└──────────────────┘
       │
       ▼
┌──────────────────┐
│  Service         │  Decorator Chain (顺序从外到内):
│  (Decorated)     │
│                  │  Tracing -> Logging -> Core Service
└──────────────────┘
       │
       ▼
┌──────────────────┐
│  Core Service    │  业务逻辑实现
│  (service.go)    │  调用 Repository / External Services
└──────────────────┘
       │
       ▼
┌──────────────────┐
│  Repository      │  GORM 数据库操作
│  (Decorated)     │  Tracing -> Logging -> Core Repository
└──────────────────┘
       │
       ▼
┌──────────────────┐
│  Encode Response │  encode.Response / encode.JsonResponse
│  (encode pkg)    │
└──────────────────┘
       │
       ▼
  HTTP Response
```

## Context 标准值

| Key               | Type   | 来源                    | 说明             |
|-------------------|--------|-----------------------|----------------|
| `traceId`         | string | TracingServerBefore   | Jaeger TraceID |
| `ctx-sys-user-id` | uint   | CheckAuthMiddleware   | 系统用户ID         |
| `tenantId`        | uint   | CheckTenantMiddleware | 当前租户ID         |
| `Authorization`   | string | RequestFunc           | JWT Token      |

## 技术栈

| 组件            | 技术                 | 说明      |
|---------------|--------------------|---------|
| Web Framework | go-kit             | 微服务工具包  |
| Router        | gorilla/mux        | HTTP 路由 |
| ORM           | GORM               | 数据库操作   |
| Database      | MySQL / postgresql | 关系型数据库  |
| Cache         | Redis              | 会话/缓存   |
| Tracing       | Jaeger             | 分布式链路追踪 |
| Metrics       | Prometheus         | 监控指标    |
| Discovery     | Consul             | 服务发现    |
| Validation    | validator/v10      | 请求验证    |
| Logging       | go-kit/log         | 结构化日志   |
| CLI           | cobra              | 命令行工具   |


## 核心模式详解

### 1. Service CreationOptions 模式

```go
// 选项结构
type CreationOptions struct {
    logger     log.Logger
    traceIdKey string
    repository repository.Repository
    services   services.Service
}

// 选项函数
type CreationOption func(*CreationOptions)

func WithLogger(logger log.Logger) CreationOption {
    return func(opts *CreationOptions) {
        opts.logger = log.With(logger, "pkg", "example")
    }
}

// 服务创建
func NewService(opts ...CreationOption) Service {
    options := &CreationOptions{
        traceIdKey: "traceId",
        logger:     log.NewNopLogger(),
    }
    for _, opt := range opts {
        opt(options)
    }
    return &service{opts: options}
}
```

### 2. Decorator 装饰器链

```go
// 服务初始化时应用装饰器
svc := auth.NewService(
    auth.WithLogger(logger),
    auth.WithTraceIdKey(traceId),
    auth.WithAuthRepo(store.Auth()),
)

// Tracing 装饰器 (最外层)
if tracer != nil {
    svc = auth.NewTracing(tracer)(svc)
}

// Logging 装饰器 (中间层)
svc = auth.NewLogging(logger, traceId)(svc)

// 调用顺序: Tracing -> Logging -> Core Service
```

### 3. Endpoint Middleware 中间件

```go
// 定义中间件
ems := []endpoint.Middleware{
    middleware.TracingMiddleware(tracer),
    middleware.TokenBucketLimitter(rate.NewLimiter(...)),
}

// 带认证的中间件
authEms := []endpoint.Middleware{
    middleware.CheckTenantMiddlewareWithRedis(logger, store, tracer, rdb),
    middleware.CheckAuthMiddleware(logger, tracer),
}
authEms = append(authEms, ems...)

// 注册路由
r.PathPrefix("/api/v1/auth").Handler(
    http.StripPrefix("/api/v1/auth",
    auth.MakeHTTPHandler(authSvc, ems, opts)), // 无需认证
)

r.PathPrefix("/api/v1/protected").Handler(
    http.StripPrefix("/api/v1/protected",
    protected.MakeHTTPHandler(svc, authEms, opts)), // 需要认证
)
```

### 4. Repository 仓库模式

```go
// 仓库接口聚合
type Repository interface {
    DB() *gorm.DB
    Auth() auth.Service
    // 添加新仓库...
}

// 创建仓库
store = repository.New(
    repository.WithTraceIdKey(traceId),
    repository.WithLogger(logger),
    repository.WithGormDB(gormDB),
    repository.WithRedisClient(rdb),
)

// 使用仓库
account, err := s.opts.authRepo.GetAccountByID(ctx, accountID)
```

### 5. go-kit HTTP Transport 编码规范

#### 5.1 无需 Decode Request 时使用 NopRequestDecoder

当 endpoint 不需要解析请求体时（如 GET 请求无参数），直接使用 `kithttp.NopRequestDecoder`，不要写空的 decode 函数：

```go
// ✅ 正确：无需解析请求体时使用 NopRequestDecoder
r.Handle("/status", kithttp.NewServer(
    eps.StatusEndpoint,
    kithttp.NopRequestDecoder,
    encode.OpenAIResponse,
    kitopts...)).Methods(http.MethodGet)

// ❌ 错误：不要写空的 decode 函数
func decodeStatusRequest(_ context.Context, _ *http.Request) (interface{}, error) {
    return nil, nil
}
```

#### 5.2 外部 JSON 请求使用 EncodeJSONRequest

Services 调用外部资源时，如果是 JSON 类的请求，无特殊要求直接使用 `kithttp.EncodeJSONRequest` 作为 request encoder，不要手动序列化：

```go
// ✅ 正确：直接使用 EncodeJSONRequest
ep := kithttp.NewClient(
    http.MethodPost,
    targetURL,
    kithttp.EncodeJSONRequest,
    decodeResponse,
    s.opts.clientOptions...,
).Endpoint()

// ❌ 错误：无特殊需求时手动序列化 JSON
ep := kithttp.NewClient(
    http.MethodPost,
    targetURL,
    func(ctx context.Context, r *http.Request, request interface{}) error {
        r.Header.Set("Content-Type", "application/json")
        bodyBytes, _ := json.Marshal(request)
        r.Body = io.NopCloser(bytes.NewReader(bodyBytes))
        return nil
    },
    decodeResponse,
).Endpoint()
```

#### 5.3 通过 ClientBefore 设置自定义 Header

如果需要设置额外的 HTTP Header（如 Authorization），通过 `kithttp.ClientBefore()` 设置，不要在 request encoder 里混写 header 逻辑：

```go
// ✅ 正确：通过 ClientBefore 设置 header
clientOpts := []kithttp.ClientOption{
    kithttp.ClientBefore(func(ctx context.Context, r *http.Request) context.Context {
        r.Header.Set("Authorization", "Bearer "+apiKey)
        return ctx
    }),
}

ep := kithttp.NewClient(
    http.MethodPost,
    targetURL,
    kithttp.EncodeJSONRequest,
    decodeResponse,
    clientOpts...,
).Endpoint()

// ❌ 错误：在 encoder 里设置 header
func encodeRequest(ctx context.Context, r *http.Request, request interface{}) error {
    r.Header.Set("Authorization", "Bearer "+apiKey)
    r.Header.Set("Content-Type", "application/json")
    // ...
}
```

### 6. 统一响应格式

```go
// 标准响应结构
type Response struct {
    Success bool        `json:"success"`
    Code    int         `json:"code"`
    Data    interface{} `json:"data,omitempty"`
    Message string      `json:"message"`
    TraceId string      `json:"trace_id"`
}

// Endpoint 返回
return encode.Response{
    Success: true,
    Code:    200,
    Data:    result,
}, nil

// 错误返回
return nil, encode.InvalidParams.Wrapf(nil, "参数错误: %s", field)
```
