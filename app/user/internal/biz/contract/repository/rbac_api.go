package repository

import (
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	"context"

	"user/internal/biz/model"
)

type RbacAPIRepo interface {
	ListAPIs(ctx context.Context, realm commonenum.LoginRealm) ([]*model.RbacAPI, error)
	PageAPIs(ctx context.Context, realm commonenum.LoginRealm, page *commonmodel.PageReq, keyword string, authorizationRequired *bool, active *bool) ([]*model.RbacAPI, *commonmodel.PageResp, error)
	GetAPIByOperation(ctx context.Context, realm commonenum.LoginRealm, operationCode string) (*model.RbacAPI, error)
	GetAPIsByIDs(ctx context.Context, realm commonenum.LoginRealm, apiIDs []int64) ([]*model.RbacAPI, error)
	SyncAPIs(ctx context.Context, realm commonenum.LoginRealm, rows []*model.RbacAPI) error
}
