package usecase

import (
	"common/pkg/apperror"
	cerrors "common/proto/gen/common/errors/v1"
	"context"
	"strings"

	contractrepository "game_idle/internal/biz/contract/repository"

	"game_idle/internal/biz/model"
	"game_idle/internal/enum"
)

type ChatUsecase struct {
	characterRepo   contractrepository.CharacterRepo
	chatMessageRepo contractrepository.ChatMessageRepo
	eventUsecase    *GameIdleEventUsecase
	maxRuneLen      int
}

func NewChatUsecase(
	characterRepo contractrepository.CharacterRepo,
	chatMessageRepo contractrepository.ChatMessageRepo,
	eventUsecase *GameIdleEventUsecase,
) *ChatUsecase {
	return &ChatUsecase{
		characterRepo:   characterRepo,
		chatMessageRepo: chatMessageRepo,
		eventUsecase:    eventUsecase,
		maxRuneLen:      500,
	}
}

type SendMessageReq struct {
	CharacterID         int64
	ChannelType         enum.ChatChannelType
	ChannelID           string
	ReceiverCharacterID *int64
	Content             string
}

func (u *ChatUsecase) Send(ctx context.Context, req *SendMessageReq) (*model.ChatMessage, error) {
	content := strings.TrimSpace(req.Content)
	if content == "" || len([]rune(content)) > u.maxRuneLen {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_GAME_IDLE_CHAT_MESSAGE_INVALID)
	}
	senderName, err := u.characterRepo.GetName(ctx, req.CharacterID)
	if err != nil {
		return nil, err
	}
	channelType := req.ChannelType
	channelID := strings.TrimSpace(req.ChannelID)
	if channelType == "" || channelID == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_GAME_IDLE_CHAT_MESSAGE_INVALID)
	}
	message, err := u.chatMessageRepo.Create(ctx, &model.ChatMessage{
		ChannelType:         channelType,
		ChannelID:           channelID,
		SenderCharacterID:   req.CharacterID,
		ReceiverCharacterID: req.ReceiverCharacterID,
		Content:             content,
		Status:              enum.ChatMessageStatusNormal,
	})
	if err != nil {
		return nil, err
	}
	message.SenderName = senderName
	return message, u.eventUsecase.PublishChatMessage(ctx, message)
}

type ListMessagesReq struct {
	ChannelType enum.ChatChannelType
	ChannelID   string
	BeforeID    int64
	Size        int
}

func (u *ChatUsecase) List(ctx context.Context, req *ListMessagesReq) ([]*model.ChatMessage, error) {
	size := req.Size
	if size <= 0 || size > 100 {
		size = 50
	}
	channelType := req.ChannelType
	channelID := strings.TrimSpace(req.ChannelID)
	if channelType == "" || channelID == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_GAME_IDLE_CHAT_MESSAGE_INVALID)
	}
	messages, err := u.chatMessageRepo.List(ctx, &contractrepository.ChatMessageListReq{
		ChannelType: channelType,
		ChannelID:   channelID,
		BeforeID:    req.BeforeID,
		Size:        size,
	})
	if err != nil {
		return nil, err
	}
	characterNames := make(map[int64]string)
	for _, message := range messages {
		if _, ok := characterNames[message.SenderCharacterID]; ok {
			continue
		}
		name, err := u.characterRepo.GetName(ctx, message.SenderCharacterID)
		if err != nil {
			return nil, err
		}
		characterNames[message.SenderCharacterID] = name
	}
	for _, message := range messages {
		message.SenderName = characterNames[message.SenderCharacterID]
	}
	return messages, nil
}
