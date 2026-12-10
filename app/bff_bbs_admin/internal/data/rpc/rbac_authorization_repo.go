package rpc

import (
	"context"
	"strings"

	contractrpc "bff_bbs_admin/internal/biz/contract/rpc"

	"common/pkg/client/rpc"
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	userenum "common/proto/gen/user/enum/v1"
	userv1 "common/proto/gen/user/v1"

	"bff_bbs_admin/internal/biz/model"
	"bff_bbs_admin/internal/config"

	"google.golang.org/protobuf/types/known/durationpb"
)

var _ contractrpc.RbacAuthorizationRepo = (*RbacAuthorizationRepo)(nil)
var _ contractrpc.AuthorizationRepo = (*RbacAuthorizationRepo)(nil)

type RbacAuthorizationRepo struct {
	config     *config.Bootstrap
	userClient *rpc.UserClient
}

func NewRbacAuthorizationRepo(config *config.Bootstrap, userClient *rpc.UserClient) contractrpc.RbacAuthorizationRepo {
	return &RbacAuthorizationRepo{config: config, userClient: userClient}
}

func NewAuthorizationRepo(config *config.Bootstrap, userClient *rpc.UserClient) contractrpc.AuthorizationRepo {
	return &RbacAuthorizationRepo{config: config, userClient: userClient}
}

func (r *RbacAuthorizationRepo) GetPrincipal(ctx context.Context, req *contractrpc.GetPrincipalReq) (*model.RbacPrincipal, error) {
	resp, err := r.userClient.RbacAuthorization.GetPrincipal(ctx, &userv1.GetPrincipal_Req{UserId: req.UserID, CacheTtl: r.permissionCacheTTL(), IsRoot: req.IsRoot, Realm: commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealmBBSAdmin)})
	if err != nil {
		return nil, err
	}
	result := &model.RbacPrincipal{Roles: make([]*model.RbacRole, 0, len(resp.GetRoles())), Permissions: make([]*model.RbacPermission, 0, len(resp.GetPermissions()))}
	for _, row := range resp.GetRoles() {
		result.Roles = append(result.Roles, r.roleFromUser(row))
	}
	for _, row := range resp.GetPermissions() {
		result.Permissions = append(result.Permissions, r.permissionFromUser(row))
	}
	result.APICodes = resp.GetApiCodes()
	return result, nil
}

func (r *RbacAuthorizationRepo) GetOperation(ctx context.Context, req *contractrpc.GetAuthorizationOperationReq) (*contractrpc.GetAuthorizationOperationResp, error) {
	operationCode := req.OperationCode
	result, err := r.userClient.RbacAPI.PageAPIs(ctx, &userv1.PageAPIs_Req{
		Page:          (&commonmodel.PageReq{Page: 1, Size: 1}).ToProto(),
		Realm:         commonenum.LoginRealmMap.MustToProto(commonenum.LoginRealmBBSAdmin),
		OperationCode: &operationCode,
	})
	if err != nil {
		return nil, err
	}
	if len(result.GetRows()) == 0 {
		return &contractrpc.GetAuthorizationOperationResp{}, nil
	}
	row := result.GetRows()[0]
	return &contractrpc.GetAuthorizationOperationResp{Exists: true, Active: row.GetActive(), AuthorizationRequired: row.GetAuthorizationRequired()}, nil
}

func (r *RbacAuthorizationRepo) permissionCacheTTL() *durationpb.Duration {
	if r.config == nil || r.config.GetBusiness() == nil || r.config.GetBusiness().GetAuthorization() == nil {
		return nil
	}
	if r.config.GetBusiness().GetAuthorization().GetPermissionCacheTtl() == nil {
		return nil
	}
	return r.config.GetBusiness().GetAuthorization().GetPermissionCacheTtl()
}

func (r *RbacAuthorizationRepo) roleFromUser(row *userv1.RbacRole) *model.RbacRole {
	if row == nil {
		return nil
	}
	realm, _ := commonenum.LoginRealmMap.ToEnum(row.GetRealm())
	return &model.RbacRole{ID: row.GetId(), Realm: realm, Name: row.GetName()}
}

func (r *RbacAuthorizationRepo) permissionFromUser(row *userv1.RbacPermission) *model.RbacPermission {
	if row == nil {
		return nil
	}
	return &model.RbacPermission{ID: row.GetId(), Type: r.permissionType(row.GetType()), ParentID: row.ParentId, Route: row.GetRoute(), Icon: row.Icon, Sort: row.GetSort()}
}

func (r *RbacAuthorizationRepo) permissionType(value userenum.RbacPermissionType) string {
	return strings.TrimPrefix(strings.ToLower(value.String()), "rbac_permission_type_")
}
