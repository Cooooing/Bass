package service

import (
	"context"
	"strings"

	"common/pkg/apperror"
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	cerrors "common/proto/gen/common/errors/v1"
	v1 "common/proto/gen/user/v1"

	"user/internal/biz/model"
	"user/internal/biz/usecase"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type RbacAPIService struct {
	v1.UnimplementedRbacAPIServiceServer
	rbacAPIUsecase *usecase.RbacAPIUsecase
}

func NewRbacAPIService(rbacAPIUsecase *usecase.RbacAPIUsecase) *RbacAPIService {
	return &RbacAPIService{rbacAPIUsecase: rbacAPIUsecase}
}

func (s *RbacAPIService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterRbacAPIServiceServer(gs, s)
}

func (s *RbacAPIService) RegisterHTTP(hs *http.Server) {}

func (s *RbacAPIService) SyncAPIs(ctx context.Context, req *v1.SyncAPIs_Req) (*v1.SyncAPIs_Resp, error) {
	if req == nil || len(req.GetRows()) == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	rows := make([]usecase.SyncAPIOperation, 0, len(req.GetRows()))
	for _, row := range req.GetRows() {
		if row == nil {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		rows = append(rows, usecase.SyncAPIOperation{OperationCode: strings.TrimSpace(row.GetOperationCode()), Name: strings.TrimSpace(row.GetName()), AuthorizationRequired: row.GetAuthorizationRequired()})
	}
	if err := s.rbacAPIUsecase.SyncAPIs(ctx, &usecase.SyncAPIsReq{Realm: realm, Rows: rows}); err != nil {
		return nil, err
	}
	return &v1.SyncAPIs_Resp{}, nil
}

func (s *RbacAPIService) PageAPIs(ctx context.Context, req *v1.PageAPIs_Req) (*v1.PageAPIs_Resp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	name := s.trimOptional(req.Name)
	operationCode := s.trimOptional(req.OperationCode)
	rows, page, err := s.rbacAPIUsecase.PageAPIs(ctx, &usecase.PageAPIsReq{Page: commonmodel.PageReqFromProto(req.GetPage()), Realm: realm, Name: name, OperationCode: operationCode, AuthorizationRequired: req.AuthorizationRequired, Active: req.Active})
	if err != nil {
		return nil, err
	}
	resp := &v1.PageAPIs_Resp{Rows: make([]*v1.RbacApi, 0, len(rows)), Page: page.ToProto()}
	for _, row := range rows {
		resp.Rows = append(resp.Rows, s.toProtoAPI(row))
	}
	return resp, nil
}

func (s *RbacAPIService) trimOptional(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func (s *RbacAPIService) DeleteAPIs(ctx context.Context, req *v1.DeleteAPIs_Req) (*v1.DeleteAPIs_Resp, error) {
	if req == nil || len(req.GetIds()) == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	realm, ok := commonenum.LoginRealmMap.ToEnum(req.GetRealm())
	if !ok {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if err := s.rbacAPIUsecase.DeleteAPIs(ctx, &usecase.DeleteAPIsReq{Realm: realm, IDs: req.GetIds()}); err != nil {
		return nil, err
	}
	return &v1.DeleteAPIs_Resp{}, nil
}

func (s *RbacAPIService) toProtoAPI(row *model.RbacAPI) *v1.RbacApi {
	if row == nil {
		return nil
	}
	resp := &v1.RbacApi{Id: row.ID, Realm: commonenum.LoginRealmMap.MustToProto(row.Realm), OperationCode: row.OperationCode, Name: row.Name, AuthorizationRequired: row.AuthorizationRequired, Active: row.Active}
	if row.CreatedAt != nil {
		resp.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		resp.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	return resp
}
