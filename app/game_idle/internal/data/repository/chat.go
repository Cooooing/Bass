package repository

import (
	commonmodel "common/pkg/model"
	"context"

	contractrepository "game_idle/internal/biz/contract/repository"

	"game_idle/internal/biz/model"
	"game_idle/internal/data/gen"
	chatmessageent "game_idle/internal/data/gen/chatmessage"
	"game_idle/internal/enum"
)

var _ contractrepository.ChatMessageRepo = (*ChatMessageRepo)(nil)

type ChatMessageRepo struct {
	db *gen.Client
}

func NewChatMessageRepo(db *gen.Client) contractrepository.ChatMessageRepo {
	return &ChatMessageRepo{db: db}
}

func (r *ChatMessageRepo) Create(ctx context.Context, message *model.ChatMessage) (*model.ChatMessage, error) {
	create := r.db.ChatMessage.Create().
		SetChannelType(chatmessageent.ChannelType(message.ChannelType)).
		SetChannelID(message.ChannelID).
		SetSenderCharacterID(message.SenderCharacterID).
		SetContent(message.Content).
		SetStatus(chatmessageent.Status(message.Status))
	if message.ReceiverCharacterID != nil {
		create.SetReceiverCharacterID(*message.ReceiverCharacterID)
	}
	row, err := create.Save(ctx)
	if err != nil {
		return nil, err
	}
	return &model.ChatMessage{
		ID:                  row.ID,
		ChannelType:         enum.ChatChannelType(row.ChannelType),
		ChannelID:           row.ChannelID,
		SenderCharacterID:   row.SenderCharacterID,
		ReceiverCharacterID: row.ReceiverCharacterID,
		Content:             row.Content,
		Status:              enum.ChatMessageStatus(row.Status),
		CreatedAt:           row.CreatedAt,
		UpdatedAt:           row.UpdatedAt,
		DeletedAt:           row.DeletedAt,
	}, nil
}

func (r *ChatMessageRepo) Get(ctx context.Context, req *contractrepository.ChatMessageListReq) (*model.ChatMessage, error) {
	if req == nil || req.ID == nil {
		return nil, nil
	}
	rows, err := r.List(ctx, &contractrepository.ChatMessageListReq{ChannelType: req.ChannelType, ChannelID: req.ChannelID, BeforeID: *req.ID + 1, Size: 1})
	if err != nil || len(rows) == 0 || rows[0].ID != *req.ID {
		return nil, err
	}
	return rows[0], nil
}

func (r *ChatMessageRepo) Map(ctx context.Context, req *contractrepository.ChatMessageListReq) (map[int64]*model.ChatMessage, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.ChatMessage, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *ChatMessageRepo) Count(ctx context.Context, req *contractrepository.ChatMessageListReq) (int, error) {
	if req == nil {
		return 0, nil
	}
	query := r.db.ChatMessage.Query().Where(
		chatmessageent.ChannelTypeEQ(chatmessageent.ChannelType(req.ChannelType)),
		chatmessageent.ChannelIDEQ(req.ChannelID),
		chatmessageent.StatusEQ(chatmessageent.Status(enum.ChatMessageStatusNormal)),
		chatmessageent.DeletedAtIsNil(),
	)
	if req.BeforeID > 0 {
		query = query.Where(chatmessageent.IDLT(req.BeforeID))
	}
	return query.Count(ctx)
}

func (r *ChatMessageRepo) Exist(ctx context.Context, req *contractrepository.ChatMessageListReq) (bool, error) {
	count, err := r.Count(ctx, req)
	return count > 0, err
}

func (r *ChatMessageRepo) Page(ctx context.Context, req *contractrepository.ChatMessageListReq, pageReq *commonmodel.PageReq) (*contractrepository.ChatMessagePageResp, error) {
	if req == nil {
		return &contractrepository.ChatMessagePageResp{}, nil
	}
	page := commonmodel.NormalizePage(pageReq)
	pageRequest := *req
	pageRequest.Size = page.Limit()
	rows, err := r.List(ctx, &pageRequest)
	if err != nil {
		return nil, err
	}
	count, err := r.Count(ctx, req)
	if err != nil {
		return nil, err
	}
	return &contractrepository.ChatMessagePageResp{Rows: rows, Page: &commonmodel.PageResp{Total: int64(count), Page: page.Page, Size: page.Size}}, nil
}

func (r *ChatMessageRepo) List(ctx context.Context, req *contractrepository.ChatMessageListReq) ([]*model.ChatMessage, error) {
	query := r.db.ChatMessage.Query().
		Where(
			chatmessageent.ChannelTypeEQ(chatmessageent.ChannelType(req.ChannelType)),
			chatmessageent.ChannelIDEQ(req.ChannelID),
			chatmessageent.StatusEQ(chatmessageent.Status(enum.ChatMessageStatusNormal)),
			chatmessageent.DeletedAtIsNil(),
		)
	if req.BeforeID > 0 {
		query = query.Where(chatmessageent.IDLT(req.BeforeID))
	}
	rows, err := query.Order(gen.Desc(chatmessageent.FieldID)).Limit(req.Size).All(ctx)
	if err != nil {
		return nil, err
	}
	messages := make([]*model.ChatMessage, 0, len(rows))
	for _, row := range rows {
		messages = append(messages, &model.ChatMessage{
			ID:                  row.ID,
			ChannelType:         enum.ChatChannelType(row.ChannelType),
			ChannelID:           row.ChannelID,
			SenderCharacterID:   row.SenderCharacterID,
			ReceiverCharacterID: row.ReceiverCharacterID,
			Content:             row.Content,
			Status:              enum.ChatMessageStatus(row.Status),
			CreatedAt:           row.CreatedAt,
			UpdatedAt:           row.UpdatedAt,
			DeletedAt:           row.DeletedAt,
		})
	}
	return messages, nil
}
