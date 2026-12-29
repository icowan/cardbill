package service

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/go-kit/log/level"
	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
)

func NewRedisClient(hosts, password, prefix string, db int, stdTracer opentracing.Tracer) (rdb redis.UniversalClient, err error) {
	prefixFn := func(key string) string {
		if strings.EqualFold(prefix, "") {
			return key
		}
		prefix = strings.Trim(prefix, ":")
		key = strings.Trim(key, ":")
		return fmt.Sprintf("%s:%s", prefix, key)
	}
	h := strings.Split(hosts, ",")
	rdb = redis.NewUniversalClient(&redis.UniversalOptions{
		Addrs:            h,
		Password:         password,
		DB:               db,
		DialTimeout:      time.Second * 15,
		ReadTimeout:      time.Second * 15,
		WriteTimeout:     time.Second * 15,
		MasterName:       "",
		SentinelUsername: "",
		SentinelPassword: "",
	})
	if stdTracer != nil {
		rdb.AddHook(newPrefixHook(prefixFn, stdTracer))
	}
	if err = rdb.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}
	_ = redisotel.InstrumentTracing(rdb)
	if imErr := redisotel.InstrumentMetrics(rdb); imErr != nil {
		_ = level.Warn(logger).Log("msg", "failed to instrument redis metrics", "err", imErr)
	}

	//collector := redisprometheus.NewCollector(namespace, "aioffice", rdb)
	//prometheus.MustRegister(collector)
	return rdb, nil
}

type prefixHook struct {
	prefixFn func(key string) string
	tracer   opentracing.Tracer
}

func (s prefixHook) DialHook(next redis.DialHook) redis.DialHook {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, s.tracer, "DialHook", opentracing.Tag{
			Key:   string(ext.Component),
			Value: "redisClient.hooks",
		})
		defer func() {
			span.LogKV("network", network, "addr", addr)
			span.Finish()
		}()
		return next(ctx, network, addr)
	}
}

func (s prefixHook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, s.tracer, "ProcessHook", opentracing.Tag{
			Key:   string(ext.Component),
			Value: "redisClient.hooks",
		})
		s.prefixCmdKeys(cmd)
		defer func() {
			span.LogKV("cmd", cmd.Args())
			span.Finish()
		}()
		return next(ctx, cmd)
	}
}

func (s prefixHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []redis.Cmder) error {
		for _, cmd := range cmds {
			s.prefixCmdKeys(cmd)
		}
		return next(ctx, cmds)
	}
}

// prefixCmdKeys 为 Redis 命令中的 key 参数添加前缀。
// 大多数命令 key 在 Args()[1]，但 XREAD/SUBSCRIBE/PSUBSCRIBE 等命令的 key 位置不同，需要特殊处理。
func (s prefixHook) prefixCmdKeys(cmd redis.Cmder) {
	args := cmd.Args()
	if len(args) < 2 {
		return
	}

	cmdName, ok := args[0].(string)
	if !ok {
		return
	}

	switch strings.ToUpper(cmdName) {
	case "XREAD", "XREADGROUP":
		// XREAD [COUNT n] [BLOCK ms] STREAMS key [key ...] id [id ...]
		// XREADGROUP GROUP g c [COUNT n] [BLOCK ms] STREAMS key [key ...] id [id ...]
		// 找到 STREAMS 关键字，之后的前半部分是 key
		streamsIdx := -1
		for i := 1; i < len(args); i++ {
			if str, ok := args[i].(string); ok && strings.EqualFold(str, "STREAMS") {
				streamsIdx = i
				break
			}
		}
		if streamsIdx < 0 || streamsIdx >= len(args)-1 {
			return
		}
		// STREAMS 之后有 N 个 key 和 N 个 id，各占一半
		remaining := len(args) - streamsIdx - 1
		numKeys := remaining / 2
		for i := 0; i < numKeys; i++ {
			idx := streamsIdx + 1 + i
			if key, ok := args[idx].(string); ok {
				args[idx] = s.prefixFn(key)
			}
		}

	default:
		// 大多数命令 key 在 Args()[1]
		if key, ok := args[1].(string); ok {
			args[1] = s.prefixFn(key)
		}
	}
}

func newPrefixHook(prefixFn func(key string) string, stdTracer opentracing.Tracer) redis.Hook {
	return &prefixHook{prefixFn, stdTracer}
}
