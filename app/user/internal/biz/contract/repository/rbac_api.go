package repository

import (
	"context"

	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"

	"user/internal/biz/model"
)

type RbacAPIRepo interface {
	Create(ctx context.Context, row *model.RbacAPI) (*model.RbacAPI, error)
	Update(ctx context.Context, row *model.RbacAPI) (*model.RbacAPI, error)
	DeleteByIDs(ctx context.Context, req *RbacAPIDeleteByIDsReq) error

	Get(ctx context.Context, req *RbacAPIReq) (*model.RbacAPI, error)
	List(ctx context.Context, req *RbacAPIReq) ([]*model.RbacAPI, error)
	Map(ctx context.Context, req *RbacAPIReq) (map[int64]*model.RbacAPI, error)
	Page(ctx context.Context, req *RbacAPIReq, page *commonmodel.PageReq) ([]*model.RbacAPI, *commonmodel.PageResp, error)
	Count(ctx context.Context, req *RbacAPIReq) (int, error)
	Exist(ctx context.Context, req *RbacAPIReq) (bool, error)

	SyncAPIs(ctx context.Context, req *RbacAPISyncReq) error
}

// RbacAPIReq 收敛接口目录实体的可组合筛选条件。
type RbacAPIReq struct {
	Realm                 commonenum.LoginRealm
	IDs                   []int64
	ID                    *int64
	OperationCode         *string
	Keyword               *string
	AuthorizationRequired *bool
	Active                *bool
}

// RbacAPIDeleteByIDsReq 描述同一登录域内待删除的接口标识。
type RbacAPIDeleteByIDsReq struct {
	Realm commonenum.LoginRealm
	IDs   []int64
}

// RbacAPISyncReq 描述管理端接口目录的全量同步数据。
type RbacAPISyncReq struct {
	Realm commonenum.LoginRealm
	Rows  []*model.RbacAPI
}
