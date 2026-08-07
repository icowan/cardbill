package middleware

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/golang-jwt/jwt/v4"
	"github.com/redis/go-redis/v9"

	"github.com/icowan/cardbill/internal/encode"
	asdjwt "github.com/icowan/cardbill/internal/jwt"
	"github.com/icowan/cardbill/internal/repository"
	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
)

type ASDContext string

const (
	ContextUserId            ASDContext = "ctx-user-id"          // 用户ID
	ContextKeyUserEmail      ASDContext = "ctx-user-email"       // 用户邮箱
	ContextKeyUseChannel     ASDContext = "ctx-use-channel"      // 使用渠道
	ContextKeyPublicTenantId ASDContext = "ctx-public-tenant-id" // 租户ID
	ContextKeyTenantId       ASDContext = "ctx-tenant-id"        // 租户内部ID
	ContextKeyAccountId      ASDContext = "ctx-account-id"       // 账户ID
	ContextKeyServiceIp      ASDContext = "ctx-service-ip"       // ContextKeyServiceIp 当前服务IP
	ContextKeyServicePort    ASDContext = "ctx-service-port"     // ContextKeyServicePort 当前服务端口
)

// Redis Key 常量
const (
	SessionTenantKeyPrefix = "session:tenant:" // 会话租户ID前缀, key: session:tenant:{accountId}
)

// CheckAuthMiddleware 验证用户登录信息，并将信息定入上下文
func CheckAuthMiddleware(logger log.Logger, tracer opentracing.Tracer) endpoint.Middleware {
	return func(next endpoint.Endpoint) endpoint.Endpoint {
		return func(ctx context.Context, request interface{}) (response interface{}, err error) {
			if tracer != nil {
				var span opentracing.Span
				span, ctx = opentracing.StartSpanFromContextWithTracer(ctx, tracer, "CheckAuthMiddleware", opentracing.Tag{
					Key:   string(ext.Component),
					Value: "Middleware",
				})
				defer func() {
					span.LogKV("err", err)
					span.Finish()
				}()
			}
			token := ctx.Value(kithttp.ContextKeyRequestAuthorization).(string)
			token = strings.ReplaceAll(token, "Bearer ", "")

			u, _ := url.Parse(ctx.Value(kithttp.ContextKeyRequestURI).(string))
			if strings.EqualFold(token, "") && uriWhitelist(u.Path, uriArray) {
				// 跳过部分接口不进行验证
				return next(ctx, request)
			}

			if token == "" {
				_ = level.Warn(logger).Log("ctx", "Value", "err", encode.ErrAuthNotLogin.Error())
				return nil, encode.ErrAuthNotLogin.Error()
			}

			// 首先尝试解析 EasyOClaims（新版 Token）
			var easyoClaims asdjwt.EasyOClaims
			tk, parseErr := jwt.ParseWithClaims(token, &easyoClaims, asdjwt.JwtKeyFunc)
			if parseErr == nil && tk != nil && tk.Valid {
				claim, ok := tk.Claims.(*asdjwt.EasyOClaims)
				if ok && claim.AccountID > 0 {
					ctx = context.WithValue(ctx, ContextKeyUserEmail, claim.Email)
					ctx = context.WithValue(ctx, ContextUserId, claim.AccountID)
					ctx = context.WithValue(ctx, ContextKeyAccountId, claim.AccountID)
					ctx = context.WithValue(ctx, "Authorization", token)
					return next(ctx, request)
				}
			}

			// 兼容旧版 ArithmeticCustomClaims
			var customClaims asdjwt.ArithmeticCustomClaims
			tk, err = jwt.ParseWithClaims(token, &customClaims, asdjwt.JwtKeyFunc)
			if err != nil || tk == nil {
				_ = level.Error(logger).Log("jwt", "ParseWithClaims", "err", err, "token", token)
				err = encode.ErrAuthNotLogin.Wrap(err)
				return
			}

			claim, ok := tk.Claims.(*asdjwt.ArithmeticCustomClaims)
			if !ok {
				_ = level.Error(logger).Log("tk", "Claims", "err", ok)
				err = encode.ErrAccountASD.Error()
				return
			}

			if claim.Email == "" {
				return nil, encode.ErrAuthNotLogin.Error()
			}

			ctx = context.WithValue(ctx, ContextKeyUserEmail, claim.Email)
			ctx = context.WithValue(ctx, ContextUserId, claim.UserId)
			ctx = context.WithValue(ctx, ContextKeyAccountId, claim.UserId)
			ctx = context.WithValue(ctx, "Authorization", token)
			return next(ctx, request)
		}
	}
}

func keyMatch3(key1 string, key2 string) bool {
	re := regexp.MustCompile(`(.*)\{[^/]+\}(.*)`)
	for {
		if !strings.Contains(key2, "/{") {
			break
		}

		key2 = re.ReplaceAllString(key2, "$1[^/]+$2")
	}
	return regexMatch(key1, key2)
}

func regexMatch(key1 string, key2 string) bool {
	if !strings.Contains(key2, "[^/]") && !strings.EqualFold(key2, key1) {
		return false
	}
	res, err := regexp.MatchString(key2, key1)
	if err != nil {
		panic(err)
	}
	return res
}

var uriArray = []string{
	"/api/auth/login",
}

var tenantUriArray = []string{
	"/api/auth/login",
	"/api/auth/account",
}

func uriWhitelist(uri string, uriArray []string) bool {
	if strings.EqualFold(uri, "") {
		return true
	}
	if strings.EqualFold(uri, "/") {
		return true
	}
	regex := regexp.MustCompile(`^/api/finetuning/([A-Za-z0-9_-]+)/finish$`)
	matches := regex.FindStringSubmatch(uri)
	if len(matches) > 1 {
		return true
	}
	for _, v := range uriArray {
		if strings.EqualFold(v, uri) {
			return true
		}
		if keyMatch3(uri, v) {
			return true
		}
	}
	return strings.Contains(uri, "metrics")
}

func CheckTenantMiddleware(logger log.Logger, store repository.Repository, tracer opentracing.Tracer) endpoint.Middleware {
	return CheckTenantMiddlewareWithRedis(logger, store, tracer, nil)
}

// CheckTenantMiddlewareWithRedis 支持从 Redis 读取租户ID的中间件
func CheckTenantMiddlewareWithRedis(logger log.Logger, store repository.Repository, tracer opentracing.Tracer, rdb redis.UniversalClient) endpoint.Middleware {
	return func(next endpoint.Endpoint) endpoint.Endpoint {
		return func(ctx context.Context, request interface{}) (response interface{}, err error) {
			u, _ := url.Parse(ctx.Value(kithttp.ContextKeyRequestURI).(string))

			// 跳过白名单接口
			if uriWhitelist(u.Path, tenantUriArray) {
				return next(ctx, request)
			}

			// 尝试从上下文获取账户ID（由 CheckAuthMiddleware 设置）
			var accountID uint
			if id, ok := ctx.Value(ContextKeyAccountId).(uint); ok {
				accountID = id
			}

			// 优先从 Redis 读取租户ID
			var tenantID uint
			if rdb != nil && accountID > 0 {
				key := fmt.Sprintf("%s%d", SessionTenantKeyPrefix, accountID)
				if val, err := rdb.Get(ctx, key).Result(); err == nil && val != "" {
					if id, err := strconv.ParseUint(val, 10, 64); err == nil {
						tenantID = uint(id)
						_ = level.Debug(logger).Log("msg", "从Redis读取租户ID", "accountId", accountID, "tenantId", tenantID)
					}
				}
			}

			// 如果 Redis 中没有，则从 Header 读取
			if tenantID == 0 {
				publicTenantId := ctx.Value(ContextKeyPublicTenantId).(string)
				if publicTenantId == "" {
					_ = level.Warn(logger).Log("ctx", "Value", "err", "租户ID未找到")
					return nil, encode.ErrTenantNotFound.Error()
				}
				// TODO: 如果需要，可以通过 publicTenantId 查询内部ID
				// 目前先将 publicTenantId 放入上下文
				ctx = context.WithValue(ctx, ContextKeyPublicTenantId, publicTenantId)
			} else {
				// 将租户ID放入上下文
				ctx = context.WithValue(ctx, ContextKeyTenantId, tenantID)
			}

			return next(ctx, request)
		}
	}
}

func GetTenantId(ctx context.Context) (uint, bool) {
	tenantId, ok := ctx.Value(ContextKeyTenantId).(uint)
	return tenantId, ok
}

// GetAccountId 从上下文获取账户ID
func GetAccountId(ctx context.Context) (uint, bool) {
	accountId, ok := ctx.Value(ContextKeyAccountId).(uint)
	return accountId, ok
}

// 系统管理路径（需要 EntryMode == system 且 IsSuperAdmin == true）
var systemAdminPaths = []string{
	"/api/v1/tenants",
	"/api/v1/permissions",
	"/api/v1/sys-roles",
	"/api/v1/app-versions",
	"/api/v1/manager",
}

// 入口模式检查白名单（不需要检查入口模式的路径）
var entryModeWhitelist = []string{
	"/api/v1/auth",
}

// isSystemAdminPath 检查是否为系统管理路径
func isSystemAdminPath(path string) bool {
	for _, p := range systemAdminPaths {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

// isEntryModeWhitelisted 检查是否在入口模式白名单中
func isEntryModeWhitelisted(path string) bool {
	for _, p := range entryModeWhitelist {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

// CheckEntryModeMiddleware 验证入口模式权限
// - 系统管理路径: 需要 IsSuperAdmin == true 且 EntryMode == system
// - 其他路径（工作空间）: 需要 EntryMode == workspace 或有有效的租户ID
func CheckEntryModeMiddleware(logger log.Logger, tracer opentracing.Tracer) endpoint.Middleware {
	return func(next endpoint.Endpoint) endpoint.Endpoint {
		return func(ctx context.Context, request interface{}) (response interface{}, err error) {
			if tracer != nil {
				var span opentracing.Span
				span, ctx = opentracing.StartSpanFromContextWithTracer(ctx, tracer, "CheckEntryModeMiddleware", opentracing.Tag{
					Key:   string(ext.Component),
					Value: "Middleware",
				})
				defer func() {
					span.LogKV("err", err)
					span.Finish()
				}()
			}

			u, _ := url.Parse(ctx.Value(kithttp.ContextKeyRequestURI).(string))
			path := u.Path

			// 检查白名单（auth 接口不需要检查入口模式）
			if isEntryModeWhitelisted(path) {
				return next(ctx, request)
			}

			// 获取 token 并解析 claims
			token := ctx.Value(kithttp.ContextKeyRequestAuthorization).(string)
			token = strings.ReplaceAll(token, "Bearer ", "")

			if token == "" {
				return next(ctx, request)
			}

			var easyoClaims asdjwt.EasyOClaims
			tk, parseErr := jwt.ParseWithClaims(token, &easyoClaims, asdjwt.JwtKeyFunc)
			if parseErr != nil || tk == nil || !tk.Valid {
				// Token 无效，交给 CheckAuthMiddleware 处理
				return next(ctx, request)
			}

			claims, ok := tk.Claims.(*asdjwt.EasyOClaims)
			if !ok || claims.AccountID == 0 {
				return next(ctx, request)
			}

			// 检查系统管理路径
			if isSystemAdminPath(path) {
				if !claims.IsSuperAdmin || claims.EntryMode != asdjwt.EntryModeSystem {
					_ = level.Warn(logger).Log(
						"msg", "无权访问系统管理接口",
						"path", path,
						"accountId", claims.AccountID,
						"isSuperAdmin", claims.IsSuperAdmin,
						"entryMode", claims.EntryMode,
					)
					return nil, encode.ErrForbidden.Error()
				}
			} else {
				// 非系统管理路径，检查是否为 system 模式
				// system 模式不能访问工作空间接口
				if claims.IsSuperAdmin && claims.EntryMode == asdjwt.EntryModeSystem {
					_ = level.Warn(logger).Log(
						"msg", "系统管理模式不能访问工作空间接口",
						"path", path,
						"accountId", claims.AccountID,
						"entryMode", claims.EntryMode,
					)
					return nil, encode.ErrForbidden.Error()
				}
			}

			return next(ctx, request)
		}
	}
}
