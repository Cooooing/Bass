package repository

import (
	commonmodel "common/pkg/model"
	"context"

	"scheduler/internal/biz/model"
	schedulerenum "scheduler/internal/enum"
)

type ScheduledTaskRepo interface {
	Get(ctx context.Context, req *ScheduledTaskGetReq) (*model.ScheduledTask, error)
	List(ctx context.Context, req *ScheduledTaskGetReq) ([]*model.ScheduledTask, error)
	Map(ctx context.Context, req *ScheduledTaskGetReq) (map[int64]*model.ScheduledTask, error)
	Page(ctx context.Context, req *ScheduledTaskGetReq, page *commonmodel.PageReq) (*ScheduledTaskPageResp, error)
	Count(ctx context.Context, req *ScheduledTaskGetReq) (int, error)
	Exist(ctx context.Context, req *ScheduledTaskGetReq) (bool, error)
	Upsert(ctx context.Context, row *model.ScheduledTask) (*model.ScheduledTask, error)
	Lock(ctx context.Context, id int64) error
}

type ScheduledTaskGetReq struct {
	ID           *int64
	IDs          []int64
	HandlerNames []schedulerenum.TaskHandlerName
	HandlerName  *schedulerenum.TaskHandlerName
	Title        *string
	Enabled      *bool
}

type ScheduledTaskPageResp struct {
	Rows []*model.ScheduledTask
	Page *commonmodel.PageResp
}
