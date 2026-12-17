package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"scheduler/internal/biz/model"
)

type ScheduledTaskVersionRepo interface {
	Create(ctx context.Context, task *model.ScheduledTask) (*model.ScheduledTaskVersion, error)
	EnsureInitial(ctx context.Context, task *model.ScheduledTask) (bool, error)
	LatestVersion(ctx context.Context, taskID int64) (int64, error)
	Get(ctx context.Context, req *ScheduledTaskVersionGetReq) (*model.ScheduledTaskVersion, error)
	List(ctx context.Context, req *ScheduledTaskVersionGetReq) ([]*model.ScheduledTaskVersion, error)
	Map(ctx context.Context, req *ScheduledTaskVersionGetReq) (map[int64]*model.ScheduledTaskVersion, error)
	Page(ctx context.Context, req *ScheduledTaskVersionGetReq, page *commonmodel.PageReq) (*ScheduledTaskVersionPageResp, error)
	Count(ctx context.Context, req *ScheduledTaskVersionGetReq) (int, error)
	Exist(ctx context.Context, req *ScheduledTaskVersionGetReq) (bool, error)
}

type ScheduledTaskVersionGetReq struct {
	ID               *int64
	IDs              []int64
	ScheduledTaskID  *int64
	ScheduledTaskIDs []int64
	Version          *int64
	Versions         []int64
}

type ScheduledTaskVersionPageResp struct {
	Rows []*model.ScheduledTaskVersion
	Page *commonmodel.PageResp
}
