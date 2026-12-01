package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"badge/internal/biz/model"
)

// UserBadgeRepo persists a user's display state and awarded badge facts.
type UserBadgeRepo interface {
	Get(ctx context.Context, req *UserBadgeGetReq) (*model.UserBadge, error)
	List(ctx context.Context, req *UserBadgeGetReq) ([]*model.UserBadge, error)
	Map(ctx context.Context, req *UserBadgeGetReq) (map[int64]*model.UserBadge, error)
	Page(ctx context.Context, req *UserBadgeGetReq, page *commonmodel.PageReq) (*UserBadgePageResp, error)
	Count(ctx context.Context, req *UserBadgeGetReq) (int, error)
	Exist(ctx context.Context, req *UserBadgeGetReq) (bool, error)
	Grant(ctx context.Context, userBadges []*model.UserBadge) ([]*model.UserBadge, error)
	Revoke(ctx context.Context, userBadges []*model.UserBadge) (int, error)
	UpdatePresentation(ctx context.Context, req *UserBadgeUpdatePresentationReq) (*model.UserBadge, error)
}

// UserBadgeGetReq describes reusable user badge query conditions.
type UserBadgeGetReq struct {
	UserID     *int64
	BadgeID    *int64
	Displayed  *bool
	ActiveOnly bool
}

// UserBadgeUpdatePresentationReq 描述用户徽章展示状态和排序的修改条件。
type UserBadgeUpdatePresentationReq struct {
	UserID       int64
	BadgeID      int64
	Displayed    bool
	DisplayOrder int32
}

// UserBadgePageResp combines a user badge page with paging metadata.
type UserBadgePageResp struct {
	Rows []*model.UserBadge
	Page *commonmodel.PageResp
}
