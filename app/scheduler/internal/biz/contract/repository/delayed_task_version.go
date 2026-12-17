package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"scheduler/internal/biz/model"
)

type DelayedTaskVersionRepo interface {
	Create(ctx context.Context, task *model.DelayedTask) (*model.DelayedTaskVersion, error)
	EnsureInitial(ctx context.Context, task *model.DelayedTask) (bool, error)
	LatestVersion(ctx context.Context, taskID int64) (int64, error)
	Get(ctx context.Context, req *DelayedTaskVersionGetReq) (*model.DelayedTaskVersion, error)
	List(ctx context.Context, req *DelayedTaskVersionGetReq) ([]*model.DelayedTaskVersion, error)
	Map(ctx context.Context, req *DelayedTaskVersionGetReq) (map[int64]*model.DelayedTaskVersion, error)
	Page(ctx context.Context, req *DelayedTaskVersionGetReq, page *commonmodel.PageReq) (*DelayedTaskVersionPageResp, error)
	Count(ctx context.Context, req *DelayedTaskVersionGetReq) (int, error)
	Exist(ctx context.Context, req *DelayedTaskVersionGetReq) (bool, error)
}

type DelayedTaskVersionGetReq struct {
	ID             *int64
	IDs            []int64
	DelayedTaskID  *int64
	DelayedTaskIDs []int64
	Version        *int64
	Versions       []int64
}

type DelayedTaskVersionPageResp struct {
	Rows []*model.DelayedTaskVersion
	Page *commonmodel.PageResp
}
