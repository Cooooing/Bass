package rpc

import (
	"common/pkg/apperror"
	"common/pkg/client/rpc"
	cerrors "common/proto/gen/common/errors/v1"
	gameidleenum "common/proto/gen/game_idle/enum/v1"
	gameidlev1 "common/proto/gen/game_idle/v1"
	"context"
	"time"

	contractrpc "bff_game_idle/internal/biz/contract/rpc"

	"bff_game_idle/internal/biz/model"
)

var _ contractrpc.ChatRepo = (*ChatRepo)(nil)

type ChatRepo struct {
	gameIdleClient *rpc.GameIdleClient
}

func NewChatRepo(gameIdleClient *rpc.GameIdleClient) contractrpc.ChatRepo {
	return &ChatRepo{
		gameIdleClient: gameIdleClient,
	}
}

func (r *ChatRepo) Send(ctx context.Context, req *contractrpc.SendChatMessageReq) (*model.WebSocketChatMessage, error) {
	var channelType gameidleenum.ChatChannelType
	switch req.ChannelType {
	case "world":
		channelType = gameidleenum.ChatChannelType_CHAT_CHANNEL_TYPE_WORLD
	default:
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	reply, err := r.gameIdleClient.Chat.SendChatMessage(ctx, &gameidlev1.SendChatMessage_Req{
		CharacterId:         req.CharacterID,
		ChannelType:         channelType,
		ChannelId:           req.ChannelID,
		ReceiverCharacterId: req.ReceiverCharacterID,
		Content:             req.Content,
	})
	if err != nil {
		return nil, err
	}
	row := reply.GetRow()
	var createdAt *time.Time
	if row.GetCreatedAt() != nil {
		createdAt = new(row.GetCreatedAt().AsTime())
	}
	return &model.WebSocketChatMessage{
		MessageID:           row.GetId(),
		ChannelType:         req.ChannelType,
		ChannelID:           row.GetChannelId(),
		SenderCharacterID:   row.GetSenderCharacterId(),
		SenderName:          row.GetSenderName(),
		ReceiverCharacterID: row.GetReceiverCharacterId(),
		Content:             row.GetContent(),
		CreatedAt:           createdAt,
	}, nil
}

func (r *ChatRepo) List(ctx context.Context, req *contractrpc.ListChatMessagesReq) ([]*model.WebSocketChatMessage, error) {
	var channelType gameidleenum.ChatChannelType
	switch req.ChannelType {
	case "world":
		channelType = gameidleenum.ChatChannelType_CHAT_CHANNEL_TYPE_WORLD
	default:
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	reply, err := r.gameIdleClient.Chat.ListChatMessages(ctx, &gameidlev1.ListChatMessages_Req{
		ChannelType: channelType,
		ChannelId:   req.ChannelID,
		BeforeId:    req.BeforeID,
		Size:        req.Size,
	})
	if err != nil {
		return nil, err
	}
	rows := make([]*model.WebSocketChatMessage, 0, len(reply.GetRows()))
	for _, row := range reply.GetRows() {
		var createdAt *time.Time
		if row.GetCreatedAt() != nil {
			createdAt = new(row.GetCreatedAt().AsTime())
		}
		rows = append(rows, &model.WebSocketChatMessage{
			MessageID:           row.GetId(),
			ChannelType:         req.ChannelType,
			ChannelID:           row.GetChannelId(),
			SenderCharacterID:   row.GetSenderCharacterId(),
			SenderName:          row.GetSenderName(),
			ReceiverCharacterID: row.GetReceiverCharacterId(),
			Content:             row.GetContent(),
			CreatedAt:           createdAt,
		})
	}
	return rows, nil
}
