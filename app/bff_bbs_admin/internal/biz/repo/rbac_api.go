package repo

import (
	"context"

	commonmodel "common/pkg/model"

	"bff_bbs_admin/internal/biz/model"
)

type RbacAPIRepo interface {
	SyncAPIs(ctx context.Context, req *SyncAPIsReq) error
	PageAPIs(ctx context.Context, page *commonmodel.PageReq, req *PageAPIsReq) (*model.RbacAPIPage, error)
}

type SyncAPIsReq struct{ Rows []*model.RbacAPI }
type PageAPIsReq struct {
	Keyword               string
	AuthorizationRequired *bool
	Active                *bool
}
