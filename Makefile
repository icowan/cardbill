APPNAME = cardbill
BIN = $(if $(GOPATH),$(GOPATH)/bin,./)
GOCMD = go
GOBUILD = $(GOCMD) build
GORUN = $(GOCMD) run
BINARY_UNIX = $(BIN)/$(APPNAME)
GOPROXY = https://goproxy.cn
GOINSTALL = $(GOCMD) install
PID = .pid
CGO_ENABLED = 0
VERSION = $(shell git describe --tags --always --dirty)
LOCAL_POSTGRES_CONTAINER ?= cardbill-postgres
LOCAL_POSTGRES_HOST ?= 127.0.0.1
LOCAL_POSTGRES_PORT ?= 25432

GO_LDFLAGS = -ldflags="-X 'github.com/icowan/cardbill/cmd/service.version=$(VERSION)' -X 'github.com/icowan/cardbill/cmd/service.buildDate=$(shell date +%FT%T%z)' -X 'github.com/icowan/cardbill/cmd/service.gitCommit=$(shell git rev-parse --short HEAD)' -X 'github.com/icowan/cardbill/cmd/service.gitVersion=$(shell git version)' -X 'github.com/icowan/cardbill/cmd/service.gitBranch=$(shell git rev-parse --abbrev-ref HEAD)'"

GOPRIVATE=*.corp
GOINSECURE=gitlab.creditease.corp

ifneq (,$(wildcard ./.env))
    include .env
    export
endif

.PHONY: account tenant run legacy-run job cron migrate migrate-cronjob seed job-run job-list wechat wechat-menu-get wechat-menu-list wechat-menu-rollback wechat-menu-delete wechat-reply-list wechat-info email mingzhang-build mingzhang-run mingzhang-migrate mingzhang-test mingzhang-check

mingzhang-build:
	GOCACHE=/tmp/cardbill-go-cache $(GOCMD) build -o ./bin/mingzhang ./cmd/mingzhang

mingzhang-run: run

mingzhang-migrate:
	GOCACHE=/tmp/cardbill-go-cache $(GOCMD) run ./cmd/mingzhang migrate core up

mingzhang-test:
	GOCACHE=/tmp/cardbill-go-cache $(GOCMD) test ./cmd/mingzhang ./internal/mingzhang/... ./internal/platform/... ./internal/repository/financecore ./internal/pkg/financebook ./internal/pkg/financeledger ./internal/pkg/financeplanning ./internal/pkg/financeliability ./internal/pkg/financereporting ./internal/pkg/financesession

mingzhang-check: mingzhang-test
	GOCACHE=/tmp/cardbill-go-cache $(GOCMD) vet ./cmd/mingzhang ./internal/mingzhang/... ./internal/platform/... ./internal/repository/financecore ./internal/pkg/financebook ./internal/pkg/financeledger ./internal/pkg/financeplanning ./internal/pkg/financeliability ./internal/pkg/financereporting ./internal/pkg/financesession
	node scripts/check-mingzhang-openapi.mjs
	cd mp && npm run lint && npm test -- --run

# 迁移分组参数，用法: make migrate GROUP=wechat 或 make migrate (默认迁移全部)
GROUP ?= all

# 微信命令参数，用法: make wechat-menu-rollback VER=1
VER ?=

build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GO111MODULE=on GOPROXY=$(GOPROXY) go build -v -o $(BINARY_UNIX) $(GO_LDFLAGS) ./cmd/main.go

build:
	GO111MODULE=on GOPROXY=$(GOPROXY) go build -v -o $(BINARY_UNIX) $(GO_LDFLAGS) ./cmd/main.go

run:
	@set -eu; \
	database_url="$${DATABASE_URL:-}"; \
	if [ "$${DATABASE_DRIVER:-sqlite}" = "postgres" ] && [ -z "$$database_url" ]; then \
		postgres_env="$$(docker inspect --format '{{range .Config.Env}}{{println .}}{{end}}' "$(LOCAL_POSTGRES_CONTAINER)")"; \
		postgres_user="$$(printf '%s\n' "$$postgres_env" | awk -F= '$$1 == "POSTGRES_USER" { print substr($$0, index($$0, "=") + 1) }')"; \
		postgres_password="$$(printf '%s\n' "$$postgres_env" | awk -F= '$$1 == "POSTGRES_PASSWORD" { print substr($$0, index($$0, "=") + 1) }')"; \
		postgres_db="$$(printf '%s\n' "$$postgres_env" | awk -F= '$$1 == "POSTGRES_DB" { print substr($$0, index($$0, "=") + 1) }')"; \
		if [ -z "$$postgres_user" ] || [ -z "$$postgres_password" ] || [ -z "$$postgres_db" ]; then \
			echo "cannot read PostgreSQL connection settings from container $(LOCAL_POSTGRES_CONTAINER)" >&2; \
			exit 1; \
		fi; \
		database_url="$$(POSTGRES_USER="$$postgres_user" POSTGRES_PASSWORD="$$postgres_password" POSTGRES_DB="$$postgres_db" ruby -ruri -e 'print "postgres://#{URI.encode_www_form_component(ENV.fetch("POSTGRES_USER"))}:#{URI.encode_www_form_component(ENV.fetch("POSTGRES_PASSWORD"))}@$(LOCAL_POSTGRES_HOST):$(LOCAL_POSTGRES_PORT)/#{URI.encode_www_form_component(ENV.fetch("POSTGRES_DB"))}?sslmode=disable"')"; \
	fi; \
	exec env ENV=development AUTH_DEV_LOGIN_ENABLED=true DATABASE_URL="$$database_url" GOCACHE="$${GOCACHE:-/tmp/cardbill-go-cache}" $(GOCMD) run ./cmd/mingzhang serve --migrate

legacy-run:
	GOPROXY=$(GOPROXY) GO111MODULE=on go run ./cmd/main.go start-api -p :8080 -a $(APPNAME) --server.debug -n aigc-local --tracer.enable

migrate:
	GOPROXY=$(GOPROXY) GO111MODULE=on $(GORUN) ./cmd/main.go migrate $(GROUP) -a $(APPNAME) --server.debug

migrate-cronjob:
	GOPROXY=$(GOPROXY) GO111MODULE=on $(GORUN) ./cmd/main.go migrate cronjob -a $(APPNAME) --server.debug

account:
	GOPROXY=$(GOPROXY) GO111MODULE=on $(GORUN) ./cmd/main.go account $(filter-out $@,$(MAKECMDGOALS))

mod-tidy:
	GOPROXY=$(GOPROXY) GO111MODULE=on go mod tidy

# 定义 'tenant' 目标
tenant:
	GOPROXY=$(GOPROXY) GO111MODULE=on $(GORUN) ./cmd/main.go tenant $(filter-out $@,$(MAKECMDGOALS))

job:
	GOPROXY=$(GOPROXY) GO111MODULE=on $(GORUN) ./cmd/main.go job $(filter-out $@,$(MAKECMDGOALS)) -a $(APPNAME) --server.debug

job-run:
	GOPROXY=$(GOPROXY) GO111MODULE=on $(GORUN) ./cmd/main.go job run $(ARGS) $(filter-out $@,$(MAKECMDGOALS)) -a $(APPNAME) --server.debug

job-list:
	GOPROXY=$(GOPROXY) GO111MODULE=on $(GORUN) ./cmd/main.go job list -a $(APPNAME) --server.debug

cron:
	GOPROXY=$(GOPROXY) GO111MODULE=on $(GORUN) ./cmd/main.go cron -a $(APPNAME) --server.debug

wechat:
	GOPROXY=$(GOPROXY) GO111MODULE=on $(GORUN) ./cmd/main.go wechat $(ARGS) -a $(APPNAME) --server.debug

# 微信菜单管理快捷命令
wechat-menu-get:
	GOPROXY=$(GOPROXY) GO111MODULE=on $(GORUN) ./cmd/main.go wechat menu get -a $(APPNAME) --server.debug

wechat-menu-list:
	GOPROXY=$(GOPROXY) GO111MODULE=on $(GORUN) ./cmd/main.go wechat menu list -a $(APPNAME) --server.debug

wechat-menu-rollback:
	@if [ -z "$(VER)" ]; then echo "错误: 请指定版本号，例如: make wechat-menu-rollback VER=1"; exit 1; fi
	GOPROXY=$(GOPROXY) GO111MODULE=on $(GORUN) ./cmd/main.go wechat menu rollback --version=$(VER) -a $(APPNAME) --server.debug

wechat-menu-delete:
	GOPROXY=$(GOPROXY) GO111MODULE=on $(GORUN) ./cmd/main.go wechat menu delete -a $(APPNAME) --server.debug

wechat-reply-list:
	GOPROXY=$(GOPROXY) GO111MODULE=on $(GORUN) ./cmd/main.go wechat reply list -a $(APPNAME) --server.debug

wechat-info:
	GOPROXY=$(GOPROXY) GO111MODULE=on $(GORUN) ./cmd/main.go wechat info -a $(APPNAME) --server.debug

mingzhang-docker:
	$(eval VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || git rev-parse --short HEAD))
	docker build --platform linux/amd64 -f docker/mingzhang.Dockerfile -t hub.nsini.com/icowan/cardbill:$(VERSION) .
	docker push hub.nsini.com/icowan/cardbill:$(VERSION)

# 邮件发送命令
# 参数说明:
#   RECIPIENTS - 收件人列表文件 (必填)
#   SUBJECT - 邮件主题 (必填)
#   BODY - 邮件内容HTML文件 (必填)
#   ATTACHMENTS - 附件文件路径，多个用逗号分隔 (可选)
#   CONCURRENCY - 并发数，默认3 (可选)
#   OUTPUT - 发送报告输出文件 (可选)
#   LIMIT - 限制发送数量 (可选)
#
# 用法示例:
#   make email-send RECIPIENTS=recipients.txt SUBJECT="邮件主题" BODY=template.html
#   make email-send RECIPIENTS=recipients.txt SUBJECT="主题" BODY=template.html ATTACHMENTS="file1.pdf,file2.png"
#   make email-dry-run RECIPIENTS=recipients.txt SUBJECT="主题" BODY=template.html

RECIPIENTS ?=
SUBJECT ?=
BODY ?=
ATTACHMENTS ?=
CONCURRENCY ?= 3
OUTPUT ?=
LIMIT ?=

email:
	GOPROXY=$(GOPROXY) GO111MODULE=on $(GORUN) ./cmd/main.go email $(ARGS) -a $(APPNAME) --server.debug

# 这个规则匹配任何目标，并且什么也不做
# 它防止了 make 因为找不到目标规则而失败
%:
	@:
