package stream

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	// 默认 Stream 过期时间 15 分钟
	defaultStreamExpiration = 15 * time.Minute
	// 完整内容过期时间 30 分钟（比 Stream 更长，作为回退）
	defaultContentExpiration = 30 * time.Minute

	// Redis key 前缀
	keyPrefixStream  = "stream:msg:"     // Stream: 事件流
	keyPrefixContent = "stream:content:" // String: 完整内容
	keyPrefixStop    = "chat:stop"       // Pub/Sub: 停止控制

	// XREAD BLOCK 超时（毫秒）
	blockTimeout = 3 * time.Second

	// Stream 最大长度（近似裁剪）
	maxStreamLen int64 = 10000
)

// Event 流事件
type Event struct {
	ID      string `json:"-"`       // Redis Stream entry ID（如 "1709123456789-0"）
	Index   int    `json:"index"`   // 事件序号
	Type    string `json:"type"`    // content_delta, tool_use, tool_result, error, done
	Content string `json:"content"` // 文本内容或 JSON 数据
}

// Service 流服务接口
type Service interface {
	// Publish 写入一个事件到消息流（XADD）
	Publish(ctx context.Context, messageUUID string, event Event) error

	// Subscribe 订阅消息流，返回事件 channel（XREAD BLOCK，无轮询）
	// fromIndex=0 从头读，fromIndex>0 跳过前 N 条
	Subscribe(ctx context.Context, messageUUID string, fromIndex int) (<-chan Event, error)

	// GetEvents 一次性获取所有事件（XRANGE，用于重放）
	GetEvents(ctx context.Context, messageUUID string, fromIndex int) ([]Event, error)

	// Close 标记流结束并存储完整内容（原子操作：写 done 事件 + 设置 full_content）
	Close(ctx context.Context, messageUUID string, fullContent string) error

	// SetFullContent 设置完整内容
	SetFullContent(ctx context.Context, messageUUID string, content string) error

	// GetFullContent 获取完整内容
	GetFullContent(ctx context.Context, messageUUID string) (string, error)

	// PublishStop 发布停止信号
	PublishStop(ctx context.Context, messageUUID string) error

	// SubscribeStop 订阅停止信号
	SubscribeStop(ctx context.Context) (<-chan string, func(), error)

	// Delete 删除流
	Delete(ctx context.Context, messageUUID string) error

	// Exists 检查流是否存在
	Exists(ctx context.Context, messageUUID string) (bool, error)
}

type service struct {
	rdb               redis.UniversalClient
	streamExpiration  time.Duration
	contentExpiration time.Duration
}

// New 创建流服务
func New(rdb redis.UniversalClient, opts ...Option) Service {
	s := &service{
		rdb:               rdb,
		streamExpiration:  defaultStreamExpiration,
		contentExpiration: defaultContentExpiration,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Option 配置选项
type Option func(*service)

// WithStreamExpiration 设置 Stream 过期时间
func WithStreamExpiration(d time.Duration) Option {
	return func(s *service) {
		s.streamExpiration = d
	}
}

// WithContentExpiration 设置完整内容过期时间
func WithContentExpiration(d time.Duration) Option {
	return func(s *service) {
		s.contentExpiration = d
	}
}

func (s *service) streamKey(messageUUID string) string {
	return keyPrefixStream + messageUUID
}

func (s *service) contentKey(messageUUID string) string {
	return keyPrefixContent + messageUUID
}

func (s *service) Publish(ctx context.Context, messageUUID string, event Event) error {
	key := s.streamKey(messageUUID)

	pipe := s.rdb.Pipeline()
	pipe.XAdd(ctx, &redis.XAddArgs{
		Stream: key,
		MaxLen: maxStreamLen,
		Approx: true,
		Values: map[string]interface{}{
			"index":   event.Index,
			"type":    event.Type,
			"content": event.Content,
		},
	})
	pipe.Expire(ctx, key, s.streamExpiration)

	_, err := pipe.Exec(ctx)
	return err
}

func (s *service) Subscribe(ctx context.Context, messageUUID string, fromIndex int) (<-chan Event, error) {
	key := s.streamKey(messageUUID)
	ch := make(chan Event, 100)

	go func() {
		defer close(ch)

		// 1. 先用 XRANGE 获取已有事件
		lastID := "0-0"
		events, err := s.xrangeEvents(ctx, key)
		if err != nil {
			slog.Warn("[stream.Subscribe] xrangeEvents failed", "key", key, "err", err)
		} else {
			slog.Debug("[stream.Subscribe] xrangeEvents ok", "key", key, "count", len(events))
			for _, ev := range events {
				if ev.Index < fromIndex {
					lastID = ev.ID
					continue
				}
				select {
				case ch <- ev:
				case <-ctx.Done():
					slog.Warn("[stream.Subscribe] ctx done during xrange send", "key", key, "index", ev.Index)
					return
				}
				lastID = ev.ID
				if ev.Type == "done" || ev.Type == "error" {
					slog.Debug("[stream.Subscribe] got terminal event in xrange", "key", key, "type", ev.Type)
					return
				}
			}
		}

		// 2. 用 XREAD BLOCK 等待新事件
		for {
			select {
			case <-ctx.Done():
				slog.Debug("[stream.Subscribe] ctx done before xread", "key", key)
				return
			default:
			}

			streams, err := s.rdb.XRead(ctx, &redis.XReadArgs{
				Streams: []string{key, lastID},
				Block:   blockTimeout,
				Count:   100,
			}).Result()

			if err != nil {
				if err == redis.Nil {
					// BLOCK 超时，检查流是否还存在
					exists, existsErr := s.rdb.Exists(ctx, key).Result()
					if existsErr != nil || exists == 0 {
						slog.Debug("[stream.Subscribe] stream gone after block timeout", "key", key)
						return
					}
					continue
				}
				if ctx.Err() != nil {
					slog.Debug("[stream.Subscribe] ctx cancelled during xread", "key", key, "ctxErr", ctx.Err())
					return
				}
				// Redis 错误，退出让调用方 fallback
				slog.Warn("[stream.Subscribe] xread error, exiting", "key", key, "lastID", lastID, "block", blockTimeout, "err", err)
				return
			}

			for _, stream := range streams {
				for _, msg := range stream.Messages {
					ev := parseStreamMessage(msg)
					lastID = msg.ID
					select {
					case ch <- ev:
					case <-ctx.Done():
						slog.Debug("[stream.Subscribe] ctx done during xread send", "key", key)
						return
					}
					if ev.Type == "done" || ev.Type == "error" {
						slog.Debug("[stream.Subscribe] got terminal event in xread", "key", key, "type", ev.Type)
						return
					}
				}
			}
		}
	}()

	return ch, nil
}

func (s *service) GetEvents(ctx context.Context, messageUUID string, fromIndex int) ([]Event, error) {
	events, err := s.xrangeEvents(ctx, s.streamKey(messageUUID))
	if err != nil {
		return nil, err
	}

	if fromIndex <= 0 {
		return events, nil
	}

	// 按 index 过滤
	filtered := make([]Event, 0, len(events))
	for _, ev := range events {
		if ev.Index >= fromIndex {
			filtered = append(filtered, ev)
		}
	}
	return filtered, nil
}

func (s *service) Close(ctx context.Context, messageUUID string, fullContent string) error {
	key := s.streamKey(messageUUID)
	contentKey := s.contentKey(messageUUID)

	// 获取当前 stream 长度作为 done 事件的 index
	length, _ := s.rdb.XLen(ctx, key).Result()

	pipe := s.rdb.Pipeline()

	// 写入 done 事件
	pipe.XAdd(ctx, &redis.XAddArgs{
		Stream: key,
		MaxLen: maxStreamLen,
		Approx: true,
		Values: map[string]interface{}{
			"index":   length,
			"type":    "done",
			"content": "",
		},
	})
	pipe.Expire(ctx, key, s.streamExpiration)

	// 存储完整内容（独立 key，TTL 更长）
	if fullContent != "" {
		pipe.Set(ctx, contentKey, fullContent, s.contentExpiration)
	}

	_, err := pipe.Exec(ctx)
	return err
}

func (s *service) SetFullContent(ctx context.Context, messageUUID string, content string) error {
	return s.rdb.Set(ctx, s.contentKey(messageUUID), content, s.contentExpiration).Err()
}

func (s *service) GetFullContent(ctx context.Context, messageUUID string) (string, error) {
	content, err := s.rdb.Get(ctx, s.contentKey(messageUUID)).Result()
	if err == redis.Nil {
		return "", nil
	}
	return content, err
}

func (s *service) PublishStop(ctx context.Context, messageUUID string) error {
	return s.rdb.Publish(ctx, keyPrefixStop, messageUUID).Err()
}

func (s *service) SubscribeStop(ctx context.Context) (<-chan string, func(), error) {
	pubsub := s.rdb.Subscribe(ctx, keyPrefixStop)

	_, err := pubsub.Receive(ctx)
	if err != nil {
		return nil, nil, err
	}

	ch := make(chan string, 100)
	go func() {
		defer close(ch)
		for msg := range pubsub.Channel() {
			select {
			case ch <- msg.Payload:
			default:
			}
		}
	}()

	cleanup := func() {
		pubsub.Close()
	}

	return ch, cleanup, nil
}

func (s *service) Delete(ctx context.Context, messageUUID string) error {
	return s.rdb.Del(ctx,
		s.streamKey(messageUUID),
		s.contentKey(messageUUID),
	).Err()
}

func (s *service) Exists(ctx context.Context, messageUUID string) (bool, error) {
	count, err := s.rdb.Exists(ctx, s.streamKey(messageUUID)).Result()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// xrangeEvents 从 Redis Stream 获取所有事件
func (s *service) xrangeEvents(ctx context.Context, key string) ([]Event, error) {
	messages, err := s.rdb.XRange(ctx, key, "-", "+").Result()
	if err != nil {
		return nil, err
	}

	events := make([]Event, 0, len(messages))
	for _, msg := range messages {
		events = append(events, parseStreamMessage(msg))
	}
	return events, nil
}

// parseStreamMessage 解析 Redis Stream 消息为 Event
func parseStreamMessage(msg redis.XMessage) Event {
	ev := Event{ID: msg.ID}

	if v, ok := msg.Values["index"]; ok {
		if idx, err := strconv.Atoi(fmt.Sprint(v)); err == nil {
			ev.Index = idx
		}
	}
	if v, ok := msg.Values["type"]; ok {
		ev.Type = fmt.Sprint(v)
	}
	if v, ok := msg.Values["content"]; ok {
		ev.Content = fmt.Sprint(v)
	}

	return ev
}
