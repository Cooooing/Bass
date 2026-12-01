package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"time"

	"game_idle/internal/biz/model"
)

// CharacterRepo 管理玩家角色的持久化。
type CharacterRepo interface {
	Save(ctx context.Context, character *model.Character) (*model.Character, error)
	Get(ctx context.Context, req *CharacterGetReq) (*model.Character, error)
	GetName(ctx context.Context, characterID int64) (string, error)
	List(ctx context.Context, req *CharacterGetReq) ([]*model.Character, error)
	Map(ctx context.Context, req *CharacterGetReq) (map[int64]*model.Character, error)
	Count(ctx context.Context, req *CharacterGetReq) (int, error)
	Exist(ctx context.Context, req *CharacterGetReq) (bool, error)
	Page(ctx context.Context, req *CharacterGetReq, page *commonmodel.PageReq) (*CharacterPageResp, error)
	UpdateLastOfflineAt(ctx context.Context, characterID int64, at time.Time) (bool, error)
}

type CharacterPageResp struct {
	Rows []*model.Character
	Page *commonmodel.PageResp
}

type CharacterGetReq struct {
	UserID      *int64
	CharacterID *int64
	NameKey     *string
}
