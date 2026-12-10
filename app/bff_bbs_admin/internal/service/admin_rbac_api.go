package service

import (
	"context"

	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	adminuserv1 "common/proto/gen/bff_bbs_admin/user/v1"
	commonv1 "common/proto/gen/common/v1"

	"bff_bbs_admin/internal/biz/model"
	"bff_bbs_admin/internal/biz/usecase"
)

func (s *AdminRbacService) PageAPIs(ctx context.Context, req *adminuserv1.PageAPIs_Req) (*adminuserv1.PageAPIs_Resp, error) {
	if req == nil {
		return nil, s.invalidArgument()
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	result, err := s.apiUsecase.PageAPIs(ctx, commonmodel.PageReqFromProto(req.GetPage()), &usecase.PageAPIsReq{Realm: realm.String(), Name: req.Name, OperationCode: req.OperationCode, AuthorizationRequired: req.AuthorizationRequired, Active: req.Active})
	if err != nil {
		return nil, err
	}
	resp := &adminuserv1.PageAPIs_Resp{Rows: make([]*adminuserv1.Api, 0, len(result.Rows)), Page: &commonv1.PageResp{Total: result.Total, Page: result.Page, Size: result.Size}}
	for _, row := range result.Rows {
		resp.Rows = append(resp.Rows, s.apiToProto(row))
	}
	return resp, nil
}

func (s *AdminRbacService) DeleteAPIs(ctx context.Context, req *adminuserv1.DeleteAPIs_Req) (*adminuserv1.DeleteAPIs_Resp, error) {
	if req == nil || len(req.GetIds()) == 0 {
		return nil, s.invalidArgument()
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, s.invalidArgument()
	}
	if err := s.apiUsecase.DeleteAPIs(ctx, &usecase.DeleteAPIsReq{Realm: realm.String(), IDs: req.GetIds()}); err != nil {
		return nil, err
	}
	return &adminuserv1.DeleteAPIs_Resp{}, nil
}

func (s *AdminRbacService) apiToProto(row *model.RbacAPI) *adminuserv1.Api {
	if row == nil {
		return nil
	}
	return &adminuserv1.Api{Id: row.ID, Realm: commonenum.LoginRealmMap.MustToProto(row.Realm), OperationCode: row.OperationCode, Name: row.Name, AuthorizationRequired: row.AuthorizationRequired, Active: row.Active}
}
