package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"time"

	"content/internal/biz/model"
)

// ArticleLotteryClosedError 表示开奖已结束或报名窗口关闭。
type ArticleLotteryClosedError struct{}

func (*ArticleLotteryClosedError) Error() string {
	return "article lottery is closed"
}

// ArticleLotteryRepo 保存抽奖配置、报名和开奖结果。
type ArticleLotteryRepo interface {
	SaveDraft(ctx context.Context, articleID int64, draft *model.ArticleLotteryDraft) error
	DeleteDraft(ctx context.Context, articleID int64) error
	Get(ctx context.Context, req *ArticleLotteryReq) (*model.ArticleLottery, error)
	List(ctx context.Context, req *ArticleLotteryReq) ([]*model.ArticleLottery, error)
	Map(ctx context.Context, req *ArticleLotteryReq) (map[int64]*model.ArticleLottery, error)
	Page(ctx context.Context, req *ArticleLotteryReq, page *commonmodel.PageReq) (*ArticleLotteryPageResp, error)
	Count(ctx context.Context, req *ArticleLotteryReq) (int, error)
	Exist(ctx context.Context, req *ArticleLotteryReq) (bool, error)
	SetEntry(ctx context.Context, req *ArticleLotterySetEntryReq) error
	Draw(ctx context.Context, articleID int64, now time.Time) ([]*ArticleLotteryWinner, error)
	ListParticipantUserIDs(ctx context.Context, articleID int64) ([]int64, error)
}

// ArticleLotteryWinner 是一次开奖产生的中奖记录。
type ArticleLotteryWinner struct {
	PrizeID int64
	UserID  int64
}

type ArticleLotterySetEntryReq struct {
	LotteryID int64
	UserID    int64
	Entered   bool
	Now       time.Time
}

type ArticleLotteryReq struct {
	ArticleID  *int64
	ArticleIDs []int64
	ViewerID   int64
}

type ArticleLotteryPageResp struct {
	Rows []*model.ArticleLottery
	Page *commonmodel.PageResp
}
