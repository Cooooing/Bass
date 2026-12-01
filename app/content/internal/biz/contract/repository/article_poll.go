package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"content/internal/biz/model"
)

// ArticlePollRepo 保存投票配置、选项及不可修改的投票记录。
type ArticlePollRepo interface {
	SaveDraft(ctx context.Context, articleID int64, draft *model.ArticlePollDraft) error
	DeleteDraft(ctx context.Context, articleID int64) error
	Get(ctx context.Context, req *ArticlePollReq) (*model.ArticlePoll, error)
	List(ctx context.Context, req *ArticlePollReq) ([]*model.ArticlePoll, error)
	Map(ctx context.Context, req *ArticlePollReq) (map[int64]*model.ArticlePoll, error)
	Page(ctx context.Context, req *ArticlePollReq, page *commonmodel.PageReq) (*ArticlePollPageResp, error)
	Count(ctx context.Context, req *ArticlePollReq) (int, error)
	Exist(ctx context.Context, req *ArticlePollReq) (bool, error)
	Vote(ctx context.Context, articleID, userID int64, optionIDs []int64) error
	ListParticipantUserIDs(ctx context.Context, articleID int64) ([]int64, error)
}

type ArticlePollReq struct {
	ArticleID  *int64
	ArticleIDs []int64
	ViewerID   int64
}

type ArticlePollPageResp struct {
	Rows []*model.ArticlePoll
	Page *commonmodel.PageResp
}
