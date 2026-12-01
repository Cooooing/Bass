package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"time"

	"user/internal/biz/model"
	"user/internal/enum"
)

// LivenessRecordRepo 保存每日活跃度结算和领取状态。
type LivenessRecordRepo interface {
	Get(ctx context.Context, req *LivenessRecordReq) (*model.LivenessRecord, error)
	List(ctx context.Context, req *LivenessRecordReq) ([]*model.LivenessRecord, error)
	Map(ctx context.Context, req *LivenessRecordReq) (map[int64]*model.LivenessRecord, error)
	Page(ctx context.Context, req *LivenessRecordReq, page *commonmodel.PageReq) (*LivenessRecordPageResp, error)
	Count(ctx context.Context, req *LivenessRecordReq) (int, error)
	Exist(ctx context.Context, req *LivenessRecordReq) (bool, error)
	Save(ctx context.Context, item *model.LivenessRecord) (*model.LivenessRecord, error)
	UpdateRewardStatus(ctx context.Context, id int64, status enum.LivenessRewardStatus, claimedAt *time.Time) (*model.LivenessRecord, error)
}

type LivenessRecordPageResp struct {
	Rows []*model.LivenessRecord
	Page commonmodel.PageResp
}

type LivenessRecordReq struct {
	ID      *int64
	UserID  *int64
	UserIDs []int64
	Date    *time.Time
}
