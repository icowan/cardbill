package wechatmsg

import (
	"context"

	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"

	"github.com/icowan/cardbill/internal/repository/types"
)

type tracing struct {
	tracer opentracing.Tracer
	next   Service
}

// NewTracing 创建链路追踪装饰器
func NewTracing(tracer opentracing.Tracer) func(Service) Service {
	return func(next Service) Service {
		return &tracing{
			tracer: tracer,
			next:   next,
		}
	}
}

func (t *tracing) Create(ctx context.Context, msg *types.WechatMessage) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatmsg.Create")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("msg_type", msg.MsgType)
	span.SetTag("from_user_name", msg.FromUserName)
	return t.next.Create(ctx, msg)
}

func (t *tracing) GetByID(ctx context.Context, id uint) (*types.WechatMessage, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatmsg.GetByID")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", id)
	return t.next.GetByID(ctx, id)
}

func (t *tracing) GetByMsgId(ctx context.Context, msgId string) (*types.WechatMessage, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatmsg.GetByMsgId")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("msg_id", msgId)
	return t.next.GetByMsgId(ctx, msgId)
}

func (t *tracing) GetByOpenID(ctx context.Context, openID string, limit int) ([]*types.WechatMessage, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatmsg.GetByOpenID")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("open_id", openID)
	span.SetTag("limit", limit)
	return t.next.GetByOpenID(ctx, openID, limit)
}

func (t *tracing) GetRecentCompletedLLMRounds(ctx context.Context, openID string, limit int) (messages []*types.WechatMessage, err error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatmsg.GetRecentCompletedLLMRounds")
	defer func() {
		span.SetTag(string(ext.Error), err != nil)
		span.Finish()
	}()
	ext.DBType.Set(span, "mysql")
	span.SetTag("open_id", openID)
	span.SetTag("limit", limit)
	return t.next.GetRecentCompletedLLMRounds(ctx, openID, limit)
}

func (t *tracing) UpdateProcessStatus(ctx context.Context, id uint, status string) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatmsg.UpdateProcessStatus")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", id)
	span.SetTag("status", status)
	return t.next.UpdateProcessStatus(ctx, id, status)
}

func (t *tracing) UpdateReply(ctx context.Context, id uint, replyContent, replyType, status string) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatmsg.UpdateReply")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", id)
	span.SetTag("reply_type", replyType)
	span.SetTag("status", status)
	return t.next.UpdateReply(ctx, id, replyContent, replyType, status)
}

func (t *tracing) UpdateForwardStatus(ctx context.Context, id uint, forwarded bool) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatmsg.UpdateForwardStatus")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", id)
	span.SetTag("forwarded", forwarded)
	return t.next.UpdateForwardStatus(ctx, id, forwarded)
}

func (t *tracing) UpdateLLMResponse(ctx context.Context, id uint, response string) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatmsg.UpdateLLMResponse")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", id)
	return t.next.UpdateLLMResponse(ctx, id, response)
}

func (t *tracing) List(ctx context.Context, msgType, eventType string, page, pageSize int) ([]*types.WechatMessage, int64, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatmsg.List")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("msg_type", msgType)
	span.SetTag("event_type", eventType)
	span.SetTag("page", page)
	span.SetTag("page_size", pageSize)
	return t.next.List(ctx, msgType, eventType, page, pageSize)
}
