# CLAUDE.md

本文件是 Claude Code 在本仓库的入口说明。跨工具的完整、权威规范位于 [AGENTS.md](AGENTS.md)，开始任何分析、计划或修改前必须完整读取。

## 必读顺序

1. `AGENTS.md`
2. `.claude/skills/SKILL.md`
3. `.claude/skills/resources/coding_standards.md`
4. 与任务相关的当前源码、测试、`go.mod`、`Makefile` 或 `mp/package.json`

`.claude/skills/SKILL.md` 中存在历史模板。模板与当前仓库不一致时，以用户请求、`AGENTS.md` 的硬规则和当前接口为准；涉及业务语义时先询问，不要自行推断。

## Claude Code 硬约束摘要

- 先检查 `git status`，保留用户已有改动，只做请求范围内的最小修改。
- `accountId`、`tenantId`、`sysUserId` 必须由 Endpoint 提取并显式传给 Service；Service 禁止从 context 读取身份。
- Endpoint 使用 `encode.Response{Data: res, Error: err}`；Service、logging、tracing 的签名必须同步。
- 业务数据库访问只能进入 `internal/repository/`；其他层不得调用 `repository.DB()` 或直接写 GORM 查询。
- 同步链路传原始 context；后台 goroutine 使用 `util.DetachContext(ctx)`，禁止手工用 `context.Background()` 复制 trace。
- 新增或修改的 GORM 字段必须有业务 `COMMENT`，表必须有 `TableComment()`，并同步迁移分组。
- 自行实现的外部 HTTP 调用使用 go-kit client 和共享 tracing options。
- 禁止新增 TODO/FIXME、空实现、Temporary Mock、静默成功、硬编码凭据、`InsecureSkipVerify: true` 或 unsafe default。
- 不把实验目录或未注册源码描述成已接入功能；从 `cmd/service` 启动和路由注册追踪后再下结论。
- 小程序所有环境均使用真实 HTTP gateway；`release` 缺少服务地址时必须失败关闭，Mock 仅可作为单元测试夹具。不得手改 `mp/node_modules/` 或 `mp/miniprogram/miniprogram_npm/`。

## Claude Code 工作约定

- `.claude/agents/` 中的角色文件只是辅助提示，不是项目事实源。使用前仍要读取当前代码。
- 不要把 `.claude/plans/` 作为可提交的计划目录；需要保留的计划必须按规范写入 `docs/plan/`。
- 不读取、展示或提交 `.env`、`.codex/config.toml`、`.claude/settings.local.json` 中的真实凭据。
- 当前工作树可能有重构中的基线失败。修改前后分别验证，并明确报告本次改动是否新增失败。
- 完成后检查 `git diff`、运行与风险匹配的测试，并在结论中列出未执行或失败的验证。

其余架构、命令、模块状态、迁移分组、小程序验证和文档命名规则全部以 `AGENTS.md` 为准，不在本文件重复维护。
