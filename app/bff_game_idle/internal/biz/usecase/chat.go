package usecase

import (
	"context"

	contractrpc "bff_game_idle/internal/biz/contract/rpc"

	"bff_game_idle/internal/biz/model"
)

type ChatUsecase struct {
	chatRepo contractrpc.ChatRepo
}

func NewChatUsecase(chatRepo contractrpc.ChatRepo) *ChatUsecase {
	return &ChatUsecase{
		chatRepo: chatRepo,
	}
}

type SendChatMessageReq struct {
	CharacterID         int64
	ChannelType         string
	ChannelID           string
	ReceiverCharacterID int64
	Content             string
}

func (u *ChatUsecase) Send(ctx context.Context, req *SendChatMessageReq) (*model.WebSocketChatMessage, error) {
	return u.chatRepo.Send(ctx, &contractrpc.SendChatMessageReq{
		CharacterID:         req.CharacterID,
		ChannelType:         req.ChannelType,
		ChannelID:           req.ChannelID,
		ReceiverCharacterID: req.ReceiverCharacterID,
		Content:             req.Content,
	})
}

type ListChatMessagesReq struct {
	ChannelType string
	ChannelID   string
	BeforeID    int64
	Size        int32
}

func (u *ChatUsecase) List(ctx context.Context, req *ListChatMessagesReq) ([]*model.WebSocketChatMessage, error) {
	return u.chatRepo.List(ctx, &contractrpc.ListChatMessagesReq{
		ChannelType: req.ChannelType,
		ChannelID:   req.ChannelID,
		BeforeID:    req.BeforeID,
		Size:        req.Size,
	})
}
