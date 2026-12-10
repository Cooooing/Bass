package rpc

import (
	"context"

	commonmodel "common/pkg/model"

	"bff_bbs_admin/internal/biz/model"
)

type RbacAPIRepo interface {
	SyncAPIs(ctx context.Context, req *SyncAPIsReq) error
	PageAPIs(ctx context.Context, page *commonmodel.PageReq, req *PageAPIsReq) (*model.RbacAPIPage, error)
	DeleteAPIs(ctx context.Context, req *DeleteAPIsReq) error
}

type SyncAPIsReq struct {
	Realm string
	Rows  []SyncAPIOperation
}

type SyncAPIOperation struct {
	OperationCode         string
	Name                  string
	AuthorizationRequired bool
}
type PageAPIsReq struct {
	Realm                 string
	Name                  *string
	OperationCode         *string
	AuthorizationRequired *bool
	Active                *bool
}

type DeleteAPIsReq struct {
	Realm string
	IDs   []int64
}
