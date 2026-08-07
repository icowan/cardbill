package session

import (
	"github.com/go-kit/log"
	"github.com/icowan/cardbill/internal/repository"
)

const appName = "cardbill"

// Service 实现 ADK session.Service 接口，映射到现有 chat_conversations + chat_messages 表。
type Service struct {
	repo   repository.Repository
	logger log.Logger
}

// New 创建 session service。
func New(repo repository.Repository, logger log.Logger) *Service {
	return &Service{repo: repo, logger: logger}
}

// Create 通过 SessionID（=conversationUUID）查 DB 已有对话，构造内存 session 对象。
// 如果对话不存在，返回错误（对话由 chat service 预先创建）。
//func (s *Service) Create(_ context.Context, req *adksession.CreateRequest) (*adksession.CreateResponse, error) {
//	sess := &localSession{
//		id:        req.SessionID,
//		appName:   req.AppName,
//		userID:    req.UserID,
//		state:     make(map[string]any),
//		updatedAt: time.Now(),
//	}
//	if req.State != nil {
//		for k, v := range req.State {
//			sess.state[k] = v
//		}
//	}
//	return &adksession.CreateResponse{Session: sess}, nil
//}
//
//// Get 查 DB 对话 + 最近 N 条消息，转换为 session.Event 列表。
//func (s *Service) Get(ctx context.Context, req *adksession.GetRequest) (*adksession.GetResponse, error) {
//	conv, err := s.repo.Chat().GetConversationByUUID(ctx, req.SessionID)
//	if err != nil {
//		return nil, fmt.Errorf("get conversation %s: %w", req.SessionID, err)
//	}
//
//	// 获取历史消息
//	limit := 40
//	if req.NumRecentEvents > 0 {
//		limit = req.NumRecentEvents
//	}
//	msgs, err := s.repo.Chat().GetRecentMessages(ctx, conv.ID, limit)
//	if err != nil {
//		return nil, fmt.Errorf("get messages for conversation %d: %w", conv.ID, err)
//	}
//
//	events := s.convertMessagesToEvents(msgs)
//
//	sess := &localSession{
//		id:        conv.UUID,
//		appName:   appName,
//		userID:    fmt.Sprintf("%d", conv.AccountID),
//		events:    events,
//		state:     make(map[string]any),
//		updatedAt: conv.UpdatedAt,
//	}
//
//	return &adksession.GetResponse{Session: sess}, nil
//}
//
//// List 列出用户的所有对话（简化实现，不返回 events）。
//func (s *Service) List(ctx context.Context, req *adksession.ListRequest) (*adksession.ListResponse, error) {
//	accountID, err := strconv.ParseUint(req.UserID, 10, 64)
//	if err != nil {
//		return nil, fmt.Errorf("parse userID %q as accountID: %w", req.UserID, err)
//	}
//	convs, _, err := s.repo.Chat().ListConversations(ctx, uint(accountID), 0, 100, "")
//	if err != nil {
//		return nil, fmt.Errorf("list conversations: %w", err)
//	}
//
//	sessions := make([]adksession.Session, 0, len(convs))
//	for _, conv := range convs {
//		sessions = append(sessions, &localSession{
//			id:        conv.UUID,
//			appName:   appName,
//			userID:    fmt.Sprintf("%d", conv.AccountID),
//			state:     make(map[string]any),
//			updatedAt: conv.UpdatedAt,
//		})
//	}
//
//	return &adksession.ListResponse{Sessions: sessions}, nil
//}
//
//// Delete 删除对话。
//func (s *Service) Delete(ctx context.Context, req *adksession.DeleteRequest) error {
//	conv, err := s.repo.Chat().GetConversationByUUID(ctx, req.SessionID)
//	if err != nil {
//		return fmt.Errorf("get conversation for delete: %w", err)
//	}
//	return s.repo.Chat().DeleteConversation(ctx, conv.ID)
//}
//
//// AppendEvent 将 ADK event 映射到现有 DB 表。
//// 策略：
////   - partial events: 跳过
////   - user events: 跳过（user message 已在 SendMessage 中预创建）
////   - assistant final text: 跳过（由 chat service 统一在 processLLMResponse 中更新）
////   - function call / function response events: 跳过（由 BeforeToolCallback/AfterToolCallback 处理）
////
//// 此实现是"薄包装"：AppendEvent 主要维护内存 session 状态一致性，
//// 实际 DB 持久化由 chat service 侧的 callbacks 驱动。
//func (s *Service) AppendEvent(_ context.Context, sess adksession.Session, event *adksession.Event) error {
//	if event == nil {
//		return nil
//	}
//	if event.Partial {
//		return nil
//	}
//
//	ls, ok := sess.(*localSession)
//	if !ok {
//		return fmt.Errorf("unexpected session type %T", sess)
//	}
//
//	ls.mu.Lock()
//	defer ls.mu.Unlock()
//
//	// 更新 session state from event delta
//	if event.Actions.StateDelta != nil && ls.state != nil {
//		for k, v := range event.Actions.StateDelta {
//			ls.state[k] = v
//		}
//	}
//
//	ls.events = append(ls.events, event)
//	ls.updatedAt = event.Timestamp
//
//	return nil
//}
//
//// convertMessagesToEvents 将 chat_messages 转换为 ADK session.Event 列表。
//func (s *Service) convertMessagesToEvents(msgs []types.ChatMessage) []*adksession.Event {
//	events := make([]*adksession.Event, 0, len(msgs))
//	for _, msg := range msgs {
//		event := s.convertMessageToEvent(msg)
//		if event != nil {
//			events = append(events, event)
//		}
//	}
//	return events
//}
//
//func (s *Service) convertMessageToEvent(msg types.ChatMessage) *adksession.Event {
//	event := &adksession.Event{
//		ID:        msg.UUID,
//		Timestamp: msg.CreatedAt,
//		Actions:   adksession.EventActions{StateDelta: make(map[string]any)},
//	}
//
//	switch msg.Role {
//	case types.ChatMessageRoleUser:
//		event.Author = "user"
//		event.LLMResponse = model.LLMResponse{
//			Content: &genai.Content{
//				Role:  "user",
//				Parts: []*genai.Part{{Text: msg.Content}},
//			},
//		}
//
//	case types.ChatMessageRoleAssistant:
//		event.Author = "chat_agent"
//		parts := []*genai.Part{{Text: msg.Content}}
//
//		// 如果有 tool_calls，解析并添加 FunctionCall parts
//		if msg.ToolCalls != "" && msg.ToolCalls != "null" {
//			var toolCalls []toolCallRecord
//			if err := json.Unmarshal([]byte(msg.ToolCalls), &toolCalls); err == nil {
//				for _, tc := range toolCalls {
//					parts = append(parts, &genai.Part{
//						FunctionCall: &genai.FunctionCall{
//							ID:   tc.ID,
//							Name: tc.Name,
//							Args: tc.Args,
//						},
//					})
//				}
//			}
//		}
//
//		event.LLMResponse = model.LLMResponse{
//			Content: &genai.Content{
//				Role:  "model",
//				Parts: parts,
//			},
//		}
//
//	case types.ChatMessageRoleSystem:
//		// system 消息不转为 event（instruction 由 agent config 处理）
//		return nil
//
//	case types.ChatMessageRoleTool:
//		// tool response 消息
//		event.Author = "chat_agent"
//		var responseContent map[string]any
//		if err := json.Unmarshal([]byte(msg.Content), &responseContent); err != nil {
//			responseContent = map[string]any{"result": msg.Content}
//		}
//		event.LLMResponse = model.LLMResponse{
//			Content: &genai.Content{
//				Role: "user", // ADK uses "user" role for function responses
//				Parts: []*genai.Part{{
//					FunctionResponse: &genai.FunctionResponse{
//						Name:     msg.ContentType, // tool name stored in content_type for tool messages
//						Response: responseContent,
//					},
//				}},
//			},
//		}
//
//	default:
//		_ = level.Warn(s.logger).Log("msg", "unknown message role", "role", msg.Role, "msgID", msg.ID)
//		return nil
//	}
//
//	return event
//}

// toolCallRecord 用于解析 chat_messages.tool_calls JSON。
type toolCallRecord struct {
	ID   string         `json:"id"`
	Name string         `json:"name"`
	Args map[string]any `json:"args"`
}

//var _ adksession.Service = (*Service)(nil)
