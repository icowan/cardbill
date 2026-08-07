package streamcache

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	// 默认缓存过期时间 15 分钟
	defaultExpiration = 15 * time.Minute

	// Redis key 前缀
	keyPrefixChunks = "stream:chunks:" // Sorted Set: chunk 内容
	keyPrefixStatus = "stream:status:" // Hash: 状态信息
	keyPrefixMeta   = "stream:meta:"   // Hash: 元数据
	keyPrefixStop   = "chat:stop"      // Pub/Sub: 停止控制
)

// StreamStatus 流状态
type StreamStatus string

const (
	StreamStatusPending   StreamStatus = "pending"
	StreamStatusStreaming StreamStatus = "streaming"
	StreamStatusCompleted StreamStatus = "completed"
	StreamStatusStopped   StreamStatus = "stopped"
	StreamStatusError     StreamStatus = "error"
)

// StreamMeta 流元数据
type StreamMeta struct {
	MessageUUID    string    `json:"message_uuid"`
	ConversationID uint      `json:"conversation_id"`
	UserID         string    `json:"user_id"`
	CreatedAt      time.Time `json:"created_at"`
}

// StreamChunk 流数据块
type StreamChunk struct {
	Index   int    `json:"index"`
	Content string `json:"content"`
	Event   string `json:"event"` // content_delta/tool_use/tool_result/error/done
}

// Service 流缓存服务接口
type Service interface {
	// InitStream 初始化流（发送消息时调用）
	InitStream(ctx context.Context, messageUUID string, meta StreamMeta) error

	// AppendChunk 追加数据块
	AppendChunk(ctx context.Context, messageUUID string, chunk StreamChunk) error

	// GetChunks 获取数据块（从指定索引开始）
	GetChunks(ctx context.Context, messageUUID string, fromIndex int) ([]StreamChunk, error)

	// GetAllChunks 获取所有数据块
	GetAllChunks(ctx context.Context, messageUUID string) ([]StreamChunk, error)

	// GetStatus 获取流状态
	GetStatus(ctx context.Context, messageUUID string) (StreamStatus, error)

	// SetStatus 设置流状态
	SetStatus(ctx context.Context, messageUUID string, status StreamStatus) error

	// GetMeta 获取元数据
	GetMeta(ctx context.Context, messageUUID string) (*StreamMeta, error)

	// GetFullContent 获取完整内容
	GetFullContent(ctx context.Context, messageUUID string) (string, error)

	// SetFullContent 设置完整内容（流完成时调用）
	SetFullContent(ctx context.Context, messageUUID string, content string) error

	// GetChunkCount 获取 chunk 数量
	GetChunkCount(ctx context.Context, messageUUID string) (int64, error)

	// Exists 检查流是否存在
	Exists(ctx context.Context, messageUUID string) (bool, error)

	// Delete 删除流缓存
	Delete(ctx context.Context, messageUUID string) error

	// PublishStop 发布停止信号
	PublishStop(ctx context.Context, messageUUID string) error

	// SubscribeStop 订阅停止信号
	SubscribeStop(ctx context.Context) (<-chan string, func(), error)

	// RefreshExpiration 刷新过期时间
	RefreshExpiration(ctx context.Context, messageUUID string) error
}

type service struct {
	rdb        redis.UniversalClient
	expiration time.Duration
}

// New 创建流缓存服务
func New(rdb redis.UniversalClient, opts ...Option) Service {
	s := &service{
		rdb:        rdb,
		expiration: defaultExpiration,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Option 配置选项
type Option func(*service)

// WithExpiration 设置过期时间
func WithExpiration(d time.Duration) Option {
	return func(s *service) {
		s.expiration = d
	}
}

func (s *service) chunksKey(messageUUID string) string {
	return keyPrefixChunks + messageUUID
}

func (s *service) statusKey(messageUUID string) string {
	return keyPrefixStatus + messageUUID
}

func (s *service) metaKey(messageUUID string) string {
	return keyPrefixMeta + messageUUID
}

func (s *service) InitStream(ctx context.Context, messageUUID string, meta StreamMeta) error {
	pipe := s.rdb.Pipeline()

	// 设置元数据
	metaData, err := json.Marshal(meta)
	if err != nil {
		return fmt.Errorf("marshal meta: %w", err)
	}
	pipe.HSet(ctx, s.metaKey(messageUUID), "data", string(metaData))
	pipe.Expire(ctx, s.metaKey(messageUUID), s.expiration)

	// 设置初始状态
	pipe.HSet(ctx, s.statusKey(messageUUID), map[string]interface{}{
		"status":     string(StreamStatusPending),
		"updated_at": time.Now().Unix(),
	})
	pipe.Expire(ctx, s.statusKey(messageUUID), s.expiration)

	_, err = pipe.Exec(ctx)
	return err
}

func (s *service) AppendChunk(ctx context.Context, messageUUID string, chunk StreamChunk) error {
	chunkData, err := json.Marshal(chunk)
	if err != nil {
		return fmt.Errorf("marshal chunk: %w", err)
	}

	pipe := s.rdb.Pipeline()

	// 添加 chunk 到 Sorted Set（使用 index 作为 score）
	pipe.ZAdd(ctx, s.chunksKey(messageUUID), redis.Z{
		Score:  float64(chunk.Index),
		Member: string(chunkData),
	})
	pipe.Expire(ctx, s.chunksKey(messageUUID), s.expiration)

	// 更新状态为 streaming
	pipe.HSet(ctx, s.statusKey(messageUUID), map[string]interface{}{
		"status":     string(StreamStatusStreaming),
		"updated_at": time.Now().Unix(),
	})

	_, err = pipe.Exec(ctx)
	return err
}

func (s *service) GetChunks(ctx context.Context, messageUUID string, fromIndex int) ([]StreamChunk, error) {
	// 使用 ZRANGEBYSCORE 获取指定范围的 chunks
	results, err := s.rdb.ZRangeByScore(ctx, s.chunksKey(messageUUID), &redis.ZRangeBy{
		Min: strconv.Itoa(fromIndex),
		Max: "+inf",
	}).Result()
	if err != nil {
		return nil, err
	}

	chunks := make([]StreamChunk, 0, len(results))
	for _, data := range results {
		var chunk StreamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue // 跳过解析失败的数据
		}
		chunks = append(chunks, chunk)
	}

	return chunks, nil
}

func (s *service) GetAllChunks(ctx context.Context, messageUUID string) ([]StreamChunk, error) {
	return s.GetChunks(ctx, messageUUID, 0)
}

func (s *service) GetStatus(ctx context.Context, messageUUID string) (StreamStatus, error) {
	status, err := s.rdb.HGet(ctx, s.statusKey(messageUUID), "status").Result()
	if err == redis.Nil {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return StreamStatus(status), nil
}

func (s *service) SetStatus(ctx context.Context, messageUUID string, status StreamStatus) error {
	return s.rdb.HSet(ctx, s.statusKey(messageUUID), map[string]interface{}{
		"status":     string(status),
		"updated_at": time.Now().Unix(),
	}).Err()
}

func (s *service) GetMeta(ctx context.Context, messageUUID string) (*StreamMeta, error) {
	data, err := s.rdb.HGet(ctx, s.metaKey(messageUUID), "data").Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var meta StreamMeta
	if err := json.Unmarshal([]byte(data), &meta); err != nil {
		return nil, fmt.Errorf("unmarshal meta: %w", err)
	}
	return &meta, nil
}

func (s *service) GetFullContent(ctx context.Context, messageUUID string) (string, error) {
	content, err := s.rdb.HGet(ctx, s.statusKey(messageUUID), "full_content").Result()
	if err == redis.Nil {
		return "", nil
	}
	return content, err
}

func (s *service) SetFullContent(ctx context.Context, messageUUID string, content string) error {
	return s.rdb.HSet(ctx, s.statusKey(messageUUID), "full_content", content).Err()
}

func (s *service) GetChunkCount(ctx context.Context, messageUUID string) (int64, error) {
	return s.rdb.ZCard(ctx, s.chunksKey(messageUUID)).Result()
}

func (s *service) Exists(ctx context.Context, messageUUID string) (bool, error) {
	count, err := s.rdb.Exists(ctx, s.statusKey(messageUUID)).Result()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *service) Delete(ctx context.Context, messageUUID string) error {
	return s.rdb.Del(ctx,
		s.chunksKey(messageUUID),
		s.statusKey(messageUUID),
		s.metaKey(messageUUID),
	).Err()
}

func (s *service) PublishStop(ctx context.Context, messageUUID string) error {
	return s.rdb.Publish(ctx, keyPrefixStop, messageUUID).Err()
}

func (s *service) SubscribeStop(ctx context.Context) (<-chan string, func(), error) {
	pubsub := s.rdb.Subscribe(ctx, keyPrefixStop)

	// 等待订阅确认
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
				// 如果 channel 满了，丢弃消息
			}
		}
	}()

	cleanup := func() {
		pubsub.Close()
	}

	return ch, cleanup, nil
}

func (s *service) RefreshExpiration(ctx context.Context, messageUUID string) error {
	pipe := s.rdb.Pipeline()
	pipe.Expire(ctx, s.chunksKey(messageUUID), s.expiration)
	pipe.Expire(ctx, s.statusKey(messageUUID), s.expiration)
	pipe.Expire(ctx, s.metaKey(messageUUID), s.expiration)
	_, err := pipe.Exec(ctx)
	return err
}
