# AGENTS.md

本文件是本仓库面向 Codex、Claude Code 及其他编码代理的统一工作规范。除非用户明确覆盖，所有目录均适用。

## 1. 必读顺序与事实来源

开始任何修改前，按以下顺序读取并核对：

1. 用户当前请求与验收标准。
2. 本文件 `AGENTS.md`。
3. `.claude/skills/SKILL.md` 与 `.claude/skills/resources/coding_standards.md`。
4. 与任务直接相关的当前代码、测试、`go.mod`、`Makefile` 或 `mp/package.json`。

当前仓库没有 `.codex/skills/SKILL.md`。Codex 不得假设该路径存在；现阶段共享 Skill 的真实入口是 `.claude/skills/SKILL.md`。

事实来源优先级：当前用户要求 > 本文件的硬规则 > 当前实现和接口 > Skill 中的模板 > `README.md`、Docker 示例及历史计划。Skill 中包含旧模块和旧模板，必须先与当前代码核对，禁止直接复制。

如果业务语义、接口兼容性或数据迁移意图不明确，停止编码，说明歧义和可选方案后询问。不要静默选择会改变业务行为的解释。

## 2. 工作方式

- 先运行 `git status --short --branch`，识别用户已有修改。禁止回滚、覆盖或整理与当前任务无关的改动。
- 先写清假设和可验证的成功条件。多步骤任务使用简短计划，并在每一步说明验证方式。
- 只实现请求要求的最小改动。不做顺手重构、不统一无关格式、不引入仅使用一次的抽象。
- 当前工作树可能处于重构中并带有基线失败。先记录基线，再区分“原有失败”和“本次修改引入的失败”。
- 目录中存在源码不代表功能已经接入。宣称路由、命令、定时任务或集成可用前，必须从启动入口追踪到实际注册点。
- 发现无关缺陷时只报告，不顺手修复；只有本次修改产生的孤立代码、无用导入或失效说明才应同步清理。

## 3. 项目概览

这是一个处于演进中的混合仓库：

- Go 后端：模块名 `github.com/icowan/cardbill`，`go.mod` 当前要求 Go 1.26；使用 Cobra、go-kit、gorilla/mux、GORM、Redis、OpenTracing/Jaeger 和 Prometheus。
- 微信小程序：`mp/` 下的原生 TypeScript 小程序“明账”，运行时通过 `HttpFinanceGateway` 直接连接 `cmd/mingzhang` API；`mock/` 只保留给单元测试，不能作为应用运行时数据源。
- 文档：交互设计稿位于 `docs/design/`，实施计划位于 `docs/plan/`。
- 历史资产：根 `README.md`、`Dockerfile` 以及 `docker/` 中的文件与当前代码存在明显漂移，不能作为实现依据。

### 主要目录

```text
cmd/
  main.go                 Cobra 入口，同时嵌入 cmd/web
  service/                启动、API、迁移、任务、Cron、微信 CLI、Redis、Tracer、pprof
internal/
  pkg/                    go-kit HTTP 业务包：auth、referral、wechatcallback
  repository/             按业务域拆分的数据访问层与 GORM models
  services/               微信、邮件、Redis stream、微信 LLM 等外部/基础服务
  cronjob/                Cron 管理与 handler 注册
  agent/                  Google ADK 工具和 session 适配代码
  transport/ws/           通用 WebSocket 传输实现
  middleware/             认证、租户、限流、追踪、审计
  encode/                 统一响应与错误编码
  jwt/ logging/ util/     认证、日志和通用工具
mp/
  miniprogram/            小程序源码
  tests/                  Vitest 测试
  scripts/                静态 E2E、设计检查、开发者工具自动化
docs/design/              交互设计稿
docs/plan/                实施计划
```

`mp/node_modules/` 和 `mp/miniprogram/miniprogram_npm/` 是依赖或生成目录，不得手工修改。

## 4. 后端请求链路

典型 HTTP 链路为：

```text
gorilla/mux
  -> accessControl / go-kit ServerOption
  -> endpoint middleware
  -> http.go decoder + validator
  -> endpoint.go
  -> logging/tracing Service decorators
  -> service.go core logic
  -> repository 或 internal/services
  -> encode.Response + encode.JsonResponse/OpenAIResponse
```

`cmd/service/service_api.go` 是 HTTP 接入事实源；Cobra 命令是否可用以 `cmd/service/*.go` 中的 `rootCmd.AddCommand` 为准。不要仅根据 Makefile 目标或目录名判断功能已注册。

### API 包结构

在 `internal/pkg/{domain}/` 新增或扩展业务包时，优先匹配当前 go-kit 结构：

```text
service.go      Service 接口、CreationOptions、核心实现
endpoint.go     endpoint 集合，提取身份并包装响应
http.go         gorilla/mux 路由、decoder、validator
logging.go      Service 日志装饰器
tracing.go      Service 追踪装饰器
types.go        请求和响应类型
```

只有确有需要时才增加 `middleware.go`、`instrumenting.go` 等文件。不要为了模板完整而创建空文件。

## 5. 后端硬规则

### 5.1 用户身份必须显式传参

- `accountId`、`tenantId`、`sysUserId` 等身份信息必须由 Endpoint 层通过 `middleware.GetAccountId(ctx)`、`middleware.GetTenantId(ctx)` 等函数取得。
- 身份值必须作为标量参数显式传给 Service 方法，例如 `Method(ctx context.Context, accountId uint, req Request)`。
- Service 层禁止通过 `ctx.Value()` 恢复用户身份。Service 中读取 trace ID 仅用于日志和追踪，不属于身份读取。
- 认证模块可以把解析后的 claims 当作明确的业务输入传递，但不得借此绕过其他业务 Service 的显式身份参数规则。

### 5.2 Endpoint 与响应

- Endpoint 负责身份提取、请求类型断言和调用 Service，不承载业务逻辑或数据库访问。
- Endpoint 返回统一包装：`encode.Response{Data: res, Error: err}`；由 encoder 补齐 `success`、`code`、`message` 和 `traceId`。
- 身份缺失或参数错误使用 `internal/encode` 中的标准错误，禁止临时拼接不一致的 HTTP 响应。
- 无请求体或无需解析参数时使用 `kithttp.NopRequestDecoder`。
- JSON 请求使用标准 decoder 和 `validator/v10`；不要在 Service 中重复做传输层解析。
- 路由必须使用 `github.com/gorilla/mux`，不得引入 go-chi 或第二套路由器。

### 5.3 Service 与装饰器同步

- Service 接口、核心实现、`logging.go`、`tracing.go` 的方法签名必须同时更新。
- 日志至少记录方法名、关键身份标量、耗时和错误；禁止记录 token、密码、密钥、完整短信验证码等敏感数据。
- 追踪记录关键身份标量和错误，并保证 span 在所有返回路径结束。
- 使用仓库已有 `CreationOptions` / `CreationOption` 模式。必需依赖缺失时返回错误或在构造阶段失败，不要使用会掩盖配置错误的默认值。
- 装饰器套用顺序以模块当前初始化代码为准，不要在无关任务中全局调整。

### 5.4 Context 与后台任务

- 同步调用链始终传递原始 `ctx`，不得替换为 `context.Background()`。
- 后台 goroutine 需要脱离请求取消信号时，使用 `util.DetachContext(ctx)` 保留允许传播的 trace/租户标量。
- 禁止通过 `context.WithValue(context.Background(), ...)` 手工复制一部分上下文。
- Context value 只允许基础标量或 typed string key 对应的值；禁止存放 struct、map、slice 或服务实例。
- 测试和进程根入口可以创建 `context.Background()`，但业务异步任务必须遵守上述规则。

### 5.5 Repository 与数据库访问

- 业务 CRUD 只能位于 `internal/repository/`。`internal/pkg/`、`internal/services/`、`internal/cronjob/` 等目录禁止直接使用 GORM 或调用 `repository.DB()`。
- `cmd/service` 可以负责连接初始化和 `AutoMigrate`，但不得承载业务查询。
- Repository 按业务域拆包。每个域至少包含接口/实现、`logging.go` 和 `tracing.go`，并通过根 `repository.Repository` 聚合。
- 新增 Repository 方法时，同步更新接口、实现、日志装饰器、追踪装饰器和根仓储构造装配。
- 不要把多个无关表塞入通用仓储，也不要绕过仓储接口来快速修复调用方。

### 5.6 GORM 模型与迁移

- 模型放在 `internal/repository/types/`。
- 每个持久化字段必须有清晰的 GORM `COMMENT`；状态字段写明取值含义，外键字段写明关联目标。
- 每张表必须实现 `TableName()` 和 `TableComment()`。
- 新表还要加入 `cmd/service/service_migrate.go` 的正确分组。
- 新增或修改的迁移遇到错误必须返回/包装错误，不得只记录后继续报告成功。
- 当前迁移入口中列出或引用的分组包括：`all`、`base`、`sys`、`invest`、`chat`、`auth`、`cronjob`、`chatmodule`、`wechat`、`email`、`marketing`、`referral`、`manager`、`paaschat`、`notification`。其中 `paaschat` 在当前工作树只有注册引用、没有可见命令定义；所有分组使用前都要确认命令和模型完整存在。

### 5.7 外部调用与安全

- 自行实现的外部 HTTP 调用使用 `kithttp.NewClient` 并传入共享 `ClientOption`，确保 trace 传播。
- JSON 请求优先使用 `kithttp.EncodeJSONRequest`；额外 Header 通过 `kithttp.ClientBefore` 设置。
- 已有 SDK 集成，如 PowerWeChat 或 SMTP，可保留 SDK 负责的传输，但不得绕过现有日志、超时和安全配置边界。
- 禁止新增 `InsecureSkipVerify: true`、硬编码凭据、弱默认密码或“配置缺失仍继续”的降级。
- `.env`、`.codex/config.toml`、`.claude/settings.local.json` 等本地配置可能含凭据。禁止打印、提交或把真实值复制到示例和日志；示例文件只保留占位符。

### 5.8 明确禁止

- 禁止在新增或修改代码中留下 `TODO`、`FIXME`、空实现或永远返回零值的占位逻辑。
- 禁止 Temporary Mock。需要 mock 时使用 `mockgen` 生成并提交可复现的生成结果。
- 禁止为了让测试通过而单方面改变业务规则、权限判断或错误语义。
- 禁止吞掉必需操作的错误，禁止 unsafe default 和静默成功。
- 禁止复制仓库中已有的违规写法；已有问题不是新代码的先例。

## 6. 当前模块边界

- `internal/pkg/auth`：当前可见的认证 HTTP 包，包含密码、短信、LDAP、刷新 token、入口和租户选择。
- `internal/pkg/referral`、`internal/pkg/wechatcallback`：源码存在，但是否可用必须从 `service_api.go` 的实际路由装配确认。
- `internal/repository`：当前可见域包括 auth、cronjob、emailtask、referral、smslog、wechat、wechatconfig、wechatmsg、wechattemplate。
- `internal/services`：外部/基础能力聚合，包括 WeChat、email、stream、streamcache 和 wechatllm。
- `internal/agent` 与部分 `wechatllm`、cronjob handler：包含实验或迁移中的代码。不得在未验证接口、注册和测试的情况下描述为生产可用。
- `internal/transport/ws`：通用 WebSocket 组件；修改时应优先做包级测试，不要把业务状态塞入传输层。

## 7. 配置与运行约束

- Makefile 会在存在根 `.env` 时自动加载并导出变量；真实密钥不得写入 `.env.example`。
- 数据库默认是 SQLite，文件位于 `SERVER_STORAGE_PATH/database/aigc.db`；也支持 MySQL。
- `prepare()` 当前会初始化 Redis，因此启动 API、迁移和任务命令通常都需要可访问的 Redis。
- `make run` 启动 `start-api`，默认监听 `:8000`，并显式开启 tracer；本地执行前检查 Redis、DB 和 Jaeger 配置。
- `cmd/web` 通过 `embed.FS` 嵌入后端二进制。
- `docker/mingzhang-compose.yaml` 和 `docker/mingzhang.Dockerfile` 是当前明账容器入口，用法见 `docker/README.md`。空的旧 `docker/docker-compose.yaml` 已删除；根 `Dockerfile` 仍是旧启动方式，不得与明账部署混用。
- 仓库没有 GitHub Actions 工作流。不能把“本地通过”表述成“CI 通过”。

## 8. 常用命令

### Go 后端

```bash
make build
make build-linux
make run
make mod-tidy

make migrate                 # 默认 GROUP=all
make migrate GROUP=referral
make migrate-cronjob

make job-list
make job-run ARGS=project_sync_hourly
make cron
make wechat ARGS="menu list"

go test ./...
go test -v -run TestName ./internal/path/...
go test -tags=integration ./internal/services/wechatllm/...
go vet ./...
```

Makefile 末尾有通配目标 `%:`，拼错的 target 可能静默成功。执行后必须检查实际命令输出，不能只依据退出码判断目标存在。

不要继续引用不存在的 `make generate`。其他 Makefile 目标只有在对应 Cobra 命令已注册且实际运行过后才能写入文档。

### 微信小程序

```bash
cd mp
npm run lint
npm test
npm run e2e:static
npm run check:design
npm run e2e:devtools
npm run check
```

`e2e:devtools` 需要微信开发者工具 CLI；脚本找不到 CLI 时会跳过动态布局检查。`e2e:static` 只验证确定性导航、场景和无真实网络/支付调用，不能替代真机或开发者工具验收。

## 9. 小程序规则

- 页面和组件源码只改 `mp/miniprogram/`，公共运行时位于 `core/`；`mock/` 仅用于可重复的单元测试夹具。
- 所有业务访问通过 `FinanceGateway`，页面不得直接依赖 MockDatabase，也不得直接调用 `wx.request`。
- `develop`、`trial`、`release` 均使用真实 HTTP gateway；`develop` 默认连接本机明账服务，`trial` 与 `release` 必须显式配置服务地址。`release` 缺少地址时必须失败关闭，禁止自动回退到 Mock。
- 金额等业务值延续当前最小货币单位约定，不要在 UI 层混用浮点金额。
- 页面新增或删除时，同步更新 `app.json`、静态 E2E 场景、设计检查和相关测试。
- 交互和布局修改至少运行 `lint`、相关 Vitest、`e2e:static` 和 `check:design`；能使用开发者工具时再运行 `e2e:devtools`。

## 10. 测试与验收

- 修 bug：先增加或确认可复现测试，再实现修复。
- 改 Service 接口：至少运行受影响包测试，并确认 logging/tracing 编译同步。
- 改 Repository/model/migration：运行相关仓储测试、`go test ./...` 和 `go vet ./...`；需要外部依赖的验证单独说明。
- 改 HTTP：覆盖 decoder、身份缺失、业务错误和成功响应。
- 只改 Markdown：核对路径、命令、链接和与当前源码的一致性，不需要伪称业务测试通过。
- 任何测试失败都要报告首个根因和是否为基线问题；禁止只给出“未通过”而不说明原因。

## 11. 设计与计划文档命名

- 设计稿统一放在 `docs/design/`，计划文档统一放在 `docs/plan/`。
- 文件名格式：`YYYY-MM-DD-NN-名称.ext`，日期使用 Asia/Shanghai。
- `NN` 是同目录同日期的两位递增序号；创建前扫描现有文件，禁止覆盖或复用。
- 名称简洁且不含空格；交互设计稿默认 `.html`，实施计划默认 `.md`。
- 相关设计与计划必须互相链接。
- `docs/plans/` 是非规范目录，不得继续新增文件。

## 12. 提交前检查

- 修改范围能逐行对应用户请求，没有无关格式化或重构。
- Service 身份参数显式传递，Service 内没有读取身份 context。
- Endpoint、核心实现、logging、tracing 签名同步，响应使用 `encode.Response`。
- 数据库访问位于 Repository，模型 COMMENT、TableComment 和迁移同步。
- 后台 goroutine 使用原始 ctx 或 `util.DetachContext(ctx)`，没有手工 Background 复制。
- 没有新增 TODO、临时 mock、硬编码密钥、敏感日志或 unsafe default。
- Go 文件已 `gofmt`，小程序通过与改动匹配的检查。
- 已检查 `git diff` 和 `git status`，没有覆盖用户已有改动，也没有提交本地配置或生成目录。
