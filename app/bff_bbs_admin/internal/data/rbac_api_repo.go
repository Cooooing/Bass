package data

import (
	"context"

	"common/pkg/client/rpc"
	commonmodel "common/pkg/model"
	userv1 "common/proto/gen/user/v1"

	"bff_bbs_admin/internal/biz/model"
	"bff_bbs_admin/internal/biz/repo"
)

var _ repo.RbacAPIRepo = (*RbacAPIRepo)(nil)

type RbacAPIRepo struct {
	userClient *rpc.UserClient
}

func NewRbacAPIRepo(userClient *rpc.UserClient) repo.RbacAPIRepo {
	return &RbacAPIRepo{userClient: userClient}
}

func (r *RbacAPIRepo) SyncAPIs(ctx context.Context, req *repo.SyncAPIsReq) error {
	requestRows := make([]*userv1.RbacApi, 0, len(req.Rows))
	for _, row := range req.Rows {
		requestRows = append(requestRows, &userv1.RbacApi{OperationCode: row.OperationCode, Name: row.Name, AuthorizationRequired: row.AuthorizationRequired, Active: row.Active})
	}
	_, err := r.userClient.RbacAPI.SyncAPIs(ctx, &userv1.SyncAPIs_Req{Rows: requestRows})
	return err
}

func (r *RbacAPIRepo) PageAPIs(ctx context.Context, page *commonmodel.PageReq, req *repo.PageAPIsReq) (*model.RbacAPIPage, error) {
	resp, err := r.userClient.RbacAPI.PageAPIs(ctx, &userv1.PageAPIs_Req{Page: page.ToProto(), Keyword: req.Keyword, AuthorizationRequired: req.AuthorizationRequired, Active: req.Active})
	if err != nil {
		return nil, err
	}
	result := &model.RbacAPIPage{Rows: make([]*model.RbacAPI, 0, len(resp.GetRows()))}
	for _, row := range resp.GetRows() {
		result.Rows = append(result.Rows, r.apiFromUser(row))
	}
	if value := resp.GetPage(); value != nil {
		result.Page = value.GetPage()
		result.Size = value.GetSize()
		result.Total = value.GetTotal()
	}
	return result, nil
}

func (r *RbacAPIRepo) apiFromUser(row *userv1.RbacApi) *model.RbacAPI {
	if row == nil {
		return nil
	}
	return &model.RbacAPI{ID: row.GetId(), OperationCode: row.GetOperationCode(), Name: row.GetName(), AuthorizationRequired: row.GetAuthorizationRequired(), Active: row.GetActive()}
}
