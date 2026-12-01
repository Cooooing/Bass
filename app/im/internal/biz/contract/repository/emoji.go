package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"im/internal/biz/model"
)

// EmojiGroupRepo 存取表情分组及其表情项事实。
type EmojiGroupRepo interface {
	Get(ctx context.Context, req *EmojiGroupReq) (*model.EmojiGroup, error)
	List(ctx context.Context, req *EmojiGroupReq) ([]*model.EmojiGroup, error)
	Map(ctx context.Context, req *EmojiGroupReq) (map[int64]*model.EmojiGroup, error)
	Page(ctx context.Context, req *EmojiGroupReq, page *commonmodel.PageReq) (*EmojiGroupPageResp, error)
	Count(ctx context.Context, req *EmojiGroupReq) (int, error)
	Exist(ctx context.Context, req *EmojiGroupReq) (bool, error)
	Create(ctx context.Context, group *model.EmojiGroup) (*model.EmojiGroup, error)
	Rename(ctx context.Context, userID, groupID int64, name string) (*model.EmojiGroup, error)
	Delete(ctx context.Context, userID, groupID int64) error
	CreateItem(ctx context.Context, item *model.EmojiItem) (*model.EmojiItem, error)
	RenameItem(ctx context.Context, userID, itemID int64, name string) (*model.EmojiItem, error)
	ReorderGroups(ctx context.Context, userID int64, groupIDs []int64) error
	ReorderItems(ctx context.Context, userID int64, groupID *int64, itemIDs []int64) error
	DeleteItem(ctx context.Context, userID, itemID int64) error
	MoveItem(ctx context.Context, userID, itemID, groupID int64) (*model.EmojiItem, error)
}

type EmojiGroupReq struct {
	UserID      int64
	GroupID     *int64
	GroupIDs    []int64
	Name        *string
	Keyword     string
	DefaultOnly bool
}

type EmojiGroupPageResp struct {
	Rows []*model.EmojiGroup
	Page *commonmodel.PageResp
}
