# Mingzhang Docker Compose

这是明账后端（`cmd/mingzhang`）的唯一 Compose 入口。所有命令都在仓库根目录执行，并显式指定：

```text
docker/mingzhang-compose.yaml
docker/mingzhang.Dockerfile
```

当前 Compose 启动两个服务：

- `postgres`：`pgvector/pgvector:pg17`。
- `api`：从仓库根目录构建 `docker/mingzhang.Dockerfile`，运行 `/app/mingzhang serve`。

Compose 不包含反向代理、TLS、Redis、备份或外部密钥管理。生产环境需要由部署平台另外提供这些能力和运维流程。

## 前置条件

- Docker Engine 与 Docker Compose v2。
- 运行 Compose 命令时，当前目录是仓库根目录，而不是 `docker/` 目录。
- 健康检查命令需要宿主机提供 `curl`。
- 要构建明确的 `linux/amd64` 镜像，需要可用的 Docker Buildx builder。

确认路径：

```bash
test -f docker/mingzhang-compose.yaml
test -f docker/mingzhang.Dockerfile
```

## 环境文件

不要让 Compose 自动读取工作树中的根 `.env`。复制无密钥模板到本地未跟踪文件，并限制文件权限：

```bash
cp .env.example .env.mingzhang
chmod 600 .env.mingzhang
```

编辑 `.env.mingzhang`，至少设置下面这些 Compose 必需变量。以下值只适合执行 `config -q` 验证，不能用于启动服务：

```dotenv
POSTGRES_PASSWORD=change-me-only-for-config-check
DATABASE_URL=postgres://mingzhang:change-me-only-for-config-check@postgres:5432/mingzhang?sslmode=disable
JWT_SIGNING_KEY=change-me-only-for-config-check-01234567890123456789
WECHAT_APP_ID=placeholder-app-id
WECHAT_APP_SECRET=placeholder-app-secret
WECHAT_OPENID_ENCRYPTION_KEY=placeholder-openid-key
WECHAT_OPENID_KEY_VERSION=placeholder-key-version
```

启动前必须把这些占位值替换成真实、有效且由部署平台安全提供的值：

- `POSTGRES_PASSWORD` 必须与 `DATABASE_URL` 中的密码一致；URL 中的密码必须经过 URL 编码。
- `JWT_SIGNING_KEY` 必须至少有 32 字节。
- `WECHAT_APP_ID`、`WECHAT_APP_SECRET` 必须是目标小程序的凭证。
- `WECHAT_OPENID_ENCRYPTION_KEY` 必须是 base64 编码的 32 字节密钥。
- `WECHAT_OPENID_KEY_VERSION` 必须是非空版本标识。

`POSTGRES_DB` 和 `POSTGRES_USER` 默认都是 `mingzhang`。如果覆盖它们，必须同步修改 `DATABASE_URL`。Compose 会为 API 固定设置 `ENV=production`、`HTTP_ADDR=:8080`、`DATABASE_DRIVER=postgres`、`JOB_WORKER_ENABLED=true`、`STORAGE_DRIVER=local` 和 `STORAGE_LOCAL_PATH=/app/storage`。

环境文件是本地敏感配置，不要提交、粘贴到工单或聊天，也不要执行会把完整环境展开到终端的 `docker compose config`。只使用下面带 `-q` 的静默校验：

```bash
docker compose --env-file .env.mingzhang -f docker/mingzhang-compose.yaml config -q
```

## 构建

Compose 服务的构建配置来自当前 `docker/mingzhang-compose.yaml`：

```bash
docker compose --env-file .env.mingzhang -f docker/mingzhang-compose.yaml build api
```

需要明确构建并加载 `linux/amd64` 镜像时，使用当前 Dockerfile 的仓库根目录上下文：

```bash
docker buildx build --platform linux/amd64 --pull --load \
  -f docker/mingzhang.Dockerfile \
  -t cardbill-full-e2e:20260805 .
docker run --rm cardbill-full-e2e:20260805 --help
```

这个带标签的 buildx 产物不会被当前 Compose 自动使用，因为 Compose 的 `api` 服务只有 `build` 配置，没有 `image` 配置。通过 Compose 运行时请使用上面的 `docker compose build api`，或让 `up` 按当前 Compose 配置构建。

## 首次启动与迁移

Compose 不会在 `serve` 启动时自动执行迁移。首次部署按以下顺序执行：

```bash
docker compose --env-file .env.mingzhang -f docker/mingzhang-compose.yaml build api
docker compose --env-file .env.mingzhang -f docker/mingzhang-compose.yaml up -d postgres
docker compose --env-file .env.mingzhang -f docker/mingzhang-compose.yaml run --rm api migrate core up
docker compose --env-file .env.mingzhang -f docker/mingzhang-compose.yaml up -d api
```

`migrate core up` 是当前 `cmd/mingzhang` 注册的核心迁移入口。不要把旧的 `cmd/main.go migrate` 或已删除的 `docker/docker-compose.yaml` 当作明账部署入口。

迁移完成后，代码更新但数据库 schema 未变时，可以直接重新构建并重建 API：

```bash
docker compose --env-file .env.mingzhang -f docker/mingzhang-compose.yaml build api
docker compose --env-file .env.mingzhang -f docker/mingzhang-compose.yaml up -d api
```

## 端口与持久化

| 服务 | Compose 映射 | 用途 |
| --- | --- | --- |
| `postgres` | `5432:5432` | PostgreSQL/pgvector；API 通过容器网络访问 `postgres:5432` |
| `api` | `8080:8080` | 明账 HTTP API；健康接口位于宿主机 `127.0.0.1:8080` |

当前 Compose 声明两个命名卷：

| 卷 | 容器路径 | 内容 |
| --- | --- | --- |
| `postgres-data` | `/var/lib/postgresql/data` | PostgreSQL 数据 |
| `mingzhang-storage` | `/app/storage` | API 的本地对象存储 |

`docker compose down` 不会删除这些命名卷；不要在有数据的环境使用 `docker compose down -v`，因为它会删除 Compose 管理的卷和其中的数据。

## 健康检查

Compose 文件只声明了 Postgres 的 `pg_isready` healthcheck；API 没有 Compose healthcheck。启动后分别检查数据库和 API：

```bash
docker compose --env-file .env.mingzhang -f docker/mingzhang-compose.yaml ps
docker compose --env-file .env.mingzhang -f docker/mingzhang-compose.yaml exec postgres \
  sh -c 'pg_isready -U "$POSTGRES_USER" -d "$POSTGRES_DB"'
curl --fail http://127.0.0.1:8080/health/live
curl --fail http://127.0.0.1:8080/health/ready
```

`/health/live` 只确认 HTTP 进程存活；`/health/ready` 还会检查数据库连通性和核心迁移是否已到最新版本。API 端口可访问但 readiness 失败时，先查看迁移输出和 `DATABASE_URL`，不要把 liveness 当作部署完成。

## 日志

```bash
docker compose --env-file .env.mingzhang -f docker/mingzhang-compose.yaml logs --tail=200 api postgres
docker compose --env-file .env.mingzhang -f docker/mingzhang-compose.yaml logs -f api
```

日志可能包含请求错误和运行状态。不要把日志中的凭证、连接 URL 或其他敏感内容复制到公开位置。

## 升级与回滚

升级 API 时保留同一个环境文件和两个命名卷，按目标版本重新构建后先执行核心迁移，再更新 API：

```bash
docker compose --env-file .env.mingzhang -f docker/mingzhang-compose.yaml up -d postgres
docker compose --env-file .env.mingzhang -f docker/mingzhang-compose.yaml build api
docker compose --env-file .env.mingzhang -f docker/mingzhang-compose.yaml run --rm api migrate core up
docker compose --env-file .env.mingzhang -f docker/mingzhang-compose.yaml up -d api
```

当前 Compose 从本地源码构建且没有镜像版本字段，因此回滚 API 需要准备上一个已验证的源码版本或镜像构建上下文，然后重新执行 `build api` 和 `up -d api`。回滚前后都要重新检查两个健康接口。

数据库迁移回滚不是 API 镜像回滚的自动步骤。`migrate core down` 每次只回退一个核心迁移，可能造成数据丢失或与旧代码不兼容；只有完成数据库备份并审阅对应迁移后才可执行：

```bash
docker compose --env-file .env.mingzhang -f docker/mingzhang-compose.yaml run --rm api migrate core down
```

不要为了回滚删除 `postgres-data` 或 `mingzhang-storage`。如果当前镜像构建受 Docker registry mirror 的 `EOF` 阻断，先恢复可用的镜像仓库访问，再执行构建；不要在未验证镜像摘要和健康状态前发布或切换部署引用。

## 密钥边界

- 本 README 和 Compose 文件不保存真实密码、JWT 密钥、微信凭证或 OpenID 加密密钥。
- `.env.mingzhang` 只用于本机或受控部署主机，权限应限制为文件所有者可读写，并且不得加入版本控制。
- 占位值只用于 Compose 插值语法检查；它们不是安全默认值，不能用于任何运行中的环境。
- 不要用 `docker compose config`（不带 `-q`）或 shell 调试输出展开环境文件。
- 生产环境必须关闭开发登录；当前 Compose 的 `ENV=production` 不会替代真实微信凭证和有效加密密钥。
