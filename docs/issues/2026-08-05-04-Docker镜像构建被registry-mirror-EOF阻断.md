# Docker 镜像构建被 registry mirror EOF 阻断

## 状态

部分修复（2026-08-05）。Docker daemon 中两个已失效 mirror 已移除，配置备份为 `~/.docker/daemon.json.backup-20260805152825`，daemon 恢复后 mirror 列表为空，普通 Alpine 容器可访问 `auth.docker.io`。

最终 `linux/amd64` 构建仍被当前外部网络阻断：BuildKit 访问 `auth.docker.io/token` 超时，daemon 预拉取 amd64 Alpine manifest 时 `registry-1.docker.io` 返回 EOF。因此尚未生成 `cardbill-full-e2e:20260805` 镜像，也未执行架构检查和 `--help` 烟雾测试；未 push。本地 `go build ./cmd/mingzhang` 通过，未发现 Dockerfile 或源码编译缺陷。

## 复现

```text
docker build --platform linux/amd64 -f docker/mingzhang.Dockerfile -t cardbill-full-e2e:20260805 .
```

构建在拉取基础镜像 metadata 阶段失败：

```text
Head "https://registry.docker-cn.com/v2/library/alpine/manifests/3.21?ns=docker.io": EOF
Head "https://registry.docker-cn.com/v2/library/golang/manifests/1.26-alpine?ns=docker.io": EOF
```

问题发现时，Docker daemon 的 registry mirror 包含 `https://registry.docker-cn.com/` 和 `https://docker.mirrors.ustc.edu.cn/`。这两个失效 mirror 已移除；当前 daemon mirror 列表为空。移除后，本地 `go build -o /tmp/cardbill-mingzhang-final ./cmd/mingzhang` 通过，普通容器可访问 Docker Hub 鉴权端点，但 BuildKit/daemon 拉取 `linux/amd64` 基础镜像 metadata 仍受当前外部网络超时或 EOF 阻断。

## 影响

无法在当前网络/Docker mirror 状态下生成镜像，也没有执行 Harbor push。不能据此宣称镜像已经发布。

## 建议

在 Docker Hub 鉴权与 manifest 访问恢复稳定后重新执行构建；构建成功并完成镜像架构、摘要和 `--help` 烟雾核对前，不要推送或更新部署引用。不要重新加入未经验证的 mirror。
