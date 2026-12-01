package service

import (
	"context"
	"strings"

	commonmodel "common/pkg/model"
	adminv1 "common/proto/gen/bff_bbs_admin/v1"
	commonv1 "common/proto/gen/common/v1"

	"bff_bbs_admin/internal/biz/model"
	"bff_bbs_admin/internal/biz/usecase"
)

func (s *AdminRbacService) PageAPIs(ctx context.Context, req *adminv1.PageAPIs_Req) (*adminv1.PageAPIs_Resp, error) {
	result, err := s.apiUsecase.PageAPIs(ctx, commonmodel.PageReqFromProto(req.GetPage()), &usecase.PageAPIsReq{Keyword: strings.TrimSpace(req.GetKeyword()), AuthorizationRequired: req.AuthorizationRequired, Active: req.Active})
	if err != nil {
		return nil, err
	}
	resp := &adminv1.PageAPIs_Resp{Rows: make([]*adminv1.Api, 0, len(result.Rows)), Page: &commonv1.PageResp{Total: result.Total, Page: result.Page, Size: result.Size}}
	for _, row := range result.Rows {
		resp.Rows = append(resp.Rows, s.apiToProto(row))
	}
	return resp, nil
}

func (s *AdminRbacService) apiToProto(row *model.RbacAPI) *adminv1.Api {
	if row == nil {
		return nil
	}
	return &adminv1.Api{Id: row.ID, OperationCode: row.OperationCode, Name: row.Name, AuthorizationRequired: row.AuthorizationRequired, Active: row.Active}
}
