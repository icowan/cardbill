package wechatmsg

import (
	"context"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/icowan/cardbill/internal/repository/types"
)

func TestGetRecentCompletedLLMRoundsReturnsNewestCompletedRounds(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&types.WechatMessage{}))

	store := New(db)
	for i := 1; i <= 12; i++ {
		require.NoError(t, store.Create(context.Background(), &types.WechatMessage{
			MsgId:         string(rune('a' + i)),
			MsgType:       types.WechatMsgTypeText,
			FromUserName:  "open-id",
			ToUserName:    "account",
			CreateTime:    int64(i),
			Content:       "user message",
			LLMProcessed:  true,
			LLMResponse:   "assistant response",
			ProcessStatus: types.WechatProcessStatusReplied,
		}))
	}
	require.NoError(t, store.Create(context.Background(), &types.WechatMessage{
		MsgType:       types.WechatMsgTypeText,
		FromUserName:  "open-id",
		ToUserName:    "account",
		CreateTime:    13,
		Content:       "unfinished",
		LLMProcessed:  false,
		ProcessStatus: types.WechatProcessStatusReceived,
	}))
	require.NoError(t, store.Create(context.Background(), &types.WechatMessage{
		MsgType:       types.WechatMsgTypeText,
		FromUserName:  "open-id",
		ToUserName:    "account",
		CreateTime:    14,
		Content:       "LLM persisted but reply incomplete",
		LLMProcessed:  true,
		LLMResponse:   "incomplete response",
		ProcessStatus: types.WechatProcessStatusReceived,
	}))
	require.NoError(t, store.Create(context.Background(), &types.WechatMessage{
		MsgType:      types.WechatMsgTypeText,
		FromUserName: "other-open-id",
		ToUserName:   "account",
		CreateTime:   15,
		Content:      "other user",
		LLMProcessed: true,
		LLMResponse:  "other response",
	}))

	rounds, err := store.GetRecentCompletedLLMRounds(context.Background(), "open-id", 10)
	require.NoError(t, err)
	require.Len(t, rounds, 10)
	for i, round := range rounds {
		require.Equal(t, string(rune('a'+12-i)), round.MsgId)
	}

	empty, err := store.GetRecentCompletedLLMRounds(context.Background(), "open-id", 0)
	require.NoError(t, err)
	require.Empty(t, empty)
}
