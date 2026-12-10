package rpc

import (
	"context"

	contractrpc "bff_bbs_admin/internal/biz/contract/rpc"

	"common/pkg/client/rpc"
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	userv1 "common/proto/gen/user/v1"

	"bff_bbs_admin/internal/biz/model"
)

var _ contractrpc.RbacAPIRepo = (*RbacAPIRepo)(nil)

type RbacAPIRepo struct {
	userClient *rpc.UserClient
}

func NewRbacAPIRepo(userClient *rpc.UserClient) contractrpc.RbacAPIRepo {
	return &RbacAPIRepo{userClient: userClient}
}

func (r *RbacAPIRepo) SyncAPIs(ctx context.Context, req *contractrpc.SyncAPIsReq) error {
	requestRows := make([]*userv1.SyncAPIs_Req_Operation, 0, len(req.Rows))
	for _, row := range req.Rows {
		requestRows = append(requestRows, &userv1.SyncAPIs_Req_Operation{OperationCode: row.OperationCode, Name: row.Name, AuthorizationRequired: row.AuthorizationRequired})
	}
	_, err := r.userClient.RbacAPI.SyncAPIs(ctx, &userv1.SyncAPIs_Req{Realm: commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealm(req.Realm)), Rows: requestRows})
	return err
}

func (r *RbacAPIRepo) PageAPIs(ctx context.Context, page *commonmodel.PageReq, req *contractrpc.PageAPIsReq) (*model.RbacAPIPage, error) {
	resp, err := r.userClient.RbacAPI.PageAPIs(ctx, &userv1.PageAPIs_Req{Page: page.ToProto(), Realm: commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealm(req.Realm)), Name: req.Name, OperationCode: req.OperationCode, AuthorizationRequired: req.AuthorizationRequired, Active: req.Active})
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

func (r *RbacAPIRepo) DeleteAPIs(ctx context.Context, req *contractrpc.DeleteAPIsReq) error {
	_, err := r.userClient.RbacAPI.DeleteAPIs(ctx, &userv1.DeleteAPIs_Req{
		Realm: commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealm(req.Realm)),
		Ids:   req.IDs,
	})
	return err
}

func (r *RbacAPIRepo) apiFromUser(row *userv1.RbacApi) *model.RbacAPI {
	if row == nil {
		return nil
	}
	realm, _ := commonenum.LoginRealmMap.ToEnum(row.GetRealm())
	return &model.RbacAPI{ID: row.GetId(), Realm: realm, OperationCode: row.GetOperationCode(), Name: row.GetName(), AuthorizationRequired: row.GetAuthorizationRequired(), Active: row.GetActive()}
}
