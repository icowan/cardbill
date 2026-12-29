package wechatcallback

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/icowan/cardbill/internal/repository"
	"github.com/icowan/cardbill/internal/repository/types"
	"github.com/icowan/cardbill/internal/repository/wechatmsg"
)

type callbackLLMStub struct {
	calls    int
	inputs   []*LLMInput
	response string
	err      error
}

func (s *callbackLLMStub) Process(_ context.Context, _ string, input *LLMInput) (string, error) {
	s.calls++
	s.inputs = append(s.inputs, input)
	return s.response, s.err
}

type callbackMessageStore struct {
	messages       map[string]*types.WechatMessage
	nextID         uint
	updateReplyErr error
	wechatmsg.Service
}

func newCallbackMessageStore() *callbackMessageStore {
	return &callbackMessageStore{messages: make(map[string]*types.WechatMessage)}
}

func (s *callbackMessageStore) Create(_ context.Context, message *types.WechatMessage) error {
	if message.ID == 0 {
		s.nextID++
		message.ID = s.nextID
	}
	copy := *message
	s.messages[message.MsgId] = &copy
	return nil
}

func (s *callbackMessageStore) GetByMsgId(_ context.Context, msgID string) (*types.WechatMessage, error) {
	message, ok := s.messages[msgID]
	if !ok {
		return nil, errors.New("message not found")
	}
	copy := *message
	return &copy, nil
}

func (s *callbackMessageStore) UpdateLLMResponse(_ context.Context, id uint, response string) error {
	for _, message := range s.messages {
		if message.ID == id {
			message.LLMProcessed = true
			message.LLMResponse = response
			return nil
		}
	}
	return errors.New("message not found")
}

func (s *callbackMessageStore) UpdateReply(_ context.Context, id uint, content, replyType, status string) error {
	if s.updateReplyErr != nil {
		return s.updateReplyErr
	}
	for _, message := range s.messages {
		if message.ID == id {
			message.ReplyContent = content
			message.ReplyType = replyType
			message.ProcessStatus = status
			return nil
		}
	}
	return errors.New("message not found")
}

func TestHandleMessageReusesLLMReplyAfterFinalPersistenceFailure(t *testing.T) {
	messageStore := newCallbackMessageStore()
	messageStore.updateReplyErr = errors.New("reply persistence failed")
	store := callbackRepositoryStub{messageStore: messageStore}
	llm := &callbackLLMStub{response: "LLM reply"}
	svc, err := New(
		WithCallbackToken("callback-token"),
		WithRepository(store),
		WithLLMHandler(llm),
	)
	require.NoError(t, err)

	message := &WechatMessage{
		MsgId:        43,
		FromUserName: "open-id",
		ToUserName:   "account",
		MsgType:      types.WechatMsgTypeText,
		Content:      "重复消息",
	}
	first, err := svc.HandleMessage(context.Background(), "open-id", message, "<xml></xml>")
	require.NoError(t, err)
	second, err := svc.HandleMessage(context.Background(), "open-id", message, "<xml></xml>")
	require.NoError(t, err)
	require.Contains(t, first.ReplyXML, "LLM reply")
	require.Contains(t, second.ReplyXML, "LLM reply")
	require.Equal(t, 1, llm.calls)
}

type callbackRepositoryStub struct {
	repository.Repository
	messageStore wechatmsg.Service
}

func (s callbackRepositoryStub) WechatMsg() wechatmsg.Service {
	return s.messageStore
}

func TestHandleMessageKeepsStaticReplyWhenLLMFails(t *testing.T) {
	llm := &callbackLLMStub{err: context.Canceled}
	svc, err := New(
		WithCallbackToken("callback-token"),
		WithLLMHandler(llm),
	)
	require.NoError(t, err)

	response, err := svc.HandleMessage(context.Background(), "open-id", &WechatMessage{
		MsgId:        1,
		FromUserName: "open-id",
		ToUserName:   "account",
		MsgType:      types.WechatMsgTypeText,
		Content:      "你好",
	}, "<xml></xml>")
	require.NoError(t, err)
	require.True(t, response.Success)
	require.Contains(t, response.ReplyXML, "感谢您的消息")
	require.Equal(t, 1, llm.calls)
}

func TestHandleMessageReusesPersistedReplyForSequentialDuplicate(t *testing.T) {
	store := callbackRepositoryStub{messageStore: newCallbackMessageStore()}
	llm := &callbackLLMStub{response: "LLM reply"}
	svc, err := New(
		WithCallbackToken("callback-token"),
		WithRepository(store),
		WithLLMHandler(llm),
	)
	require.NoError(t, err)

	message := &WechatMessage{
		MsgId:        42,
		FromUserName: "open-id",
		ToUserName:   "account",
		MsgType:      types.WechatMsgTypeText,
		Content:      "重复消息",
	}
	first, err := svc.HandleMessage(context.Background(), "open-id", message, "<xml></xml>")
	require.NoError(t, err)
	second, err := svc.HandleMessage(context.Background(), "open-id", message, "<xml></xml>")
	require.NoError(t, err)
	require.Equal(t, first.MessageID, second.MessageID)
	require.Contains(t, second.ReplyXML, "LLM reply")
	require.Equal(t, 1, llm.calls)
}

func TestHandleMessagePassesRecognitionAndImageInputsToLLM(t *testing.T) {
	llm := &callbackLLMStub{response: "回复"}
	svc, err := New(WithCallbackToken("callback-token"), WithLLMHandler(llm))
	require.NoError(t, err)

	_, err = svc.HandleMessage(context.Background(), "open-id", &WechatMessage{
		FromUserName: "open-id",
		ToUserName:   "account",
		MsgType:      types.WechatMsgTypeVoice,
		Recognition:  "语音识别",
	}, "")
	require.NoError(t, err)
	_, err = svc.HandleMessage(context.Background(), "open-id", &WechatMessage{
		FromUserName: "open-id",
		ToUserName:   "account",
		MsgType:      types.WechatMsgTypeImage,
		PicUrl:       "https://wechat.example/image.jpg",
	}, "")
	require.NoError(t, err)
	require.Len(t, llm.inputs, 2)
	require.Equal(t, "语音识别", llm.inputs[0].Content)
	require.Equal(t, "https://wechat.example/image.jpg", llm.inputs[1].PicUrl)
}

func TestServeHTTPRejectsEncryptedRequestWithoutAESKey(t *testing.T) {
	svc, err := New()
	require.NoError(t, err)
	request := httptest.NewRequest(http.MethodPost, "/callback?encrypt_type=aes", nil)
	_, err = svc.ServeHTTP(context.Background(), request)
	require.Error(t, err)
	require.Contains(t, err.Error(), "AES key")
}

func TestEncodeServeHTTPResponseForwardsStatus(t *testing.T) {
	recorder := httptest.NewRecorder()
	response := &http.Response{
		StatusCode: http.StatusBadGateway,
		Header:     http.Header{"X-Upstream": []string{"wechat"}},
		Body:       http.NoBody,
	}
	require.NoError(t, encodeServeHTTPResponse(context.Background(), recorder, response))
	require.Equal(t, http.StatusBadGateway, recorder.Code)
	require.Equal(t, "wechat", recorder.Header().Get("X-Upstream"))
}
