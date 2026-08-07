package util

import (
	"context"

	"github.com/icowan/cardbill/internal/middleware"
)

// propagatedKeys 需要在后台 goroutine 中保留的 context key 列表。
// 仅包含可观测性和租户信息，不包含 cancel/deadline。
var propagatedKeys = []any{
	"traceId",                           // tracing middleware 写入，string key
	middleware.ContextKeyTenantId,       // 租户 ID
	middleware.ContextKeyAccountId,      // 账户 ID
	middleware.ContextKeyPublicTenantId, // 公共租户 ID
}

// DetachContext 创建一个脱离原始 context 生命周期的新 context，
// 仅保留 traceId 等可观测性相关的 KV，不继承 cancel/deadline。
// 用于后台 goroutine 需要独立生命周期但保留链路追踪信息的场景。
func DetachContext(ctx context.Context) context.Context {
	newCtx := context.Background()
	for _, key := range propagatedKeys {
		if val := ctx.Value(key); val != nil {
			newCtx = context.WithValue(newCtx, key, val)
		}
	}
	return newCtx
}
