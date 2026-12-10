package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sort"
	"strings"
	"time"

	contractcache "bff_bbs_admin/internal/biz/contract/cache"
	contractrpc "bff_bbs_admin/internal/biz/contract/rpc"

	commonv1 "common/proto/gen/common/v1"

	"bff_bbs_admin/internal/biz/model"
	"bff_bbs_admin/internal/config"

	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

type AuthorizationUsecase struct {
	cache   contractcache.AuthorizationCacheRepo
	apiRepo contractrpc.AuthorizationRepo
	rbac    *RbacAuthorizationUsecase
	config  *config.Bootstrap
	logger  *slog.Logger
}

type AdminOperation struct {
	OperationCode         string
	Exists                bool
	Active                bool
	AuthorizationRequired bool
}

func NewAuthorizationUsecase(cache contractcache.AuthorizationCacheRepo, apiRepo contractrpc.AuthorizationRepo, rbac *RbacAuthorizationUsecase, config *config.Bootstrap, logger *slog.Logger) *AuthorizationUsecase {
	return &AuthorizationUsecase{cache: cache, apiRepo: apiRepo, rbac: rbac, config: config, logger: logger}
}

func (u *AuthorizationUsecase) GetOperation(ctx context.Context, requestOperation string) (*AdminOperation, error) {
	if requestOperation == "" {
		return &AdminOperation{}, nil
	}
	ttl := u.cacheTTL()
	if ttl > 0 {
		if row, found, err := u.cache.GetOperation(ctx, requestOperation); err != nil {
			u.logger.WarnContext(ctx, "authorization cache read failed; loading operation from user service", "error", err)
		} else if found {
			return &AdminOperation{OperationCode: row.OperationCode, Exists: row.Exists, Active: row.Active, AuthorizationRequired: row.AuthorizationRequired}, nil
		}
	}
	result, err := u.apiRepo.GetOperation(ctx, &contractrpc.GetAuthorizationOperationReq{OperationCode: requestOperation})
	if err != nil {
		return nil, err
	}
	row := &model.AuthorizationOperation{OperationCode: requestOperation, Exists: result.Exists, Active: result.Active, AuthorizationRequired: result.AuthorizationRequired}
	if ttl > 0 {
		if err := u.cache.SetOperation(ctx, requestOperation, row, ttl); err != nil {
			u.logger.WarnContext(ctx, "authorization cache write failed", "error", err)
		}
	}
	return &AdminOperation{OperationCode: row.OperationCode, Exists: row.Exists, Active: row.Active, AuthorizationRequired: row.AuthorizationRequired}, nil
}

func (u *AuthorizationUsecase) InvalidateOperationCatalog(ctx context.Context) error {
	return u.cache.DeleteOperations(ctx)
}

func (u *AuthorizationUsecase) InvalidateRootRole(ctx context.Context, roleName string, userID int64) {
	if err := u.cache.DeleteRootRole(ctx, roleName, userID); err != nil {
		u.logger.WarnContext(ctx, "root role cache invalidation failed", "role_name", roleName, "user_id", userID, "error", err)
	}
}

type CheckAPIAccessReq struct {
	OperationCode         string
	AuthorizationRequired bool
	UserID                int64
}

func (u *AuthorizationUsecase) CheckAPIAccess(ctx context.Context, req *CheckAPIAccessReq) (bool, error) {
	if req == nil || req.OperationCode == "" {
		return false, nil
	}
	if !req.AuthorizationRequired {
		return true, nil
	}
	if req.UserID == 0 {
		return false, nil
	}
	principal, err := u.rbac.GetPrincipal(ctx, &GetPrincipalReq{UserID: req.UserID})
	if err != nil {
		return false, err
	}
	if principal == nil {
		return false, nil
	}
	return principal.IsRoot || slices.Contains(principal.APICodes, req.OperationCode), nil
}

func (u *AuthorizationUsecase) cacheTTL() time.Duration {
	if u.config == nil || u.config.GetBusiness() == nil || u.config.GetBusiness().GetAuthorization() == nil || u.config.GetBusiness().GetAuthorization().GetPermissionCacheTtl() == nil {
		return 0
	}
	ttl := u.config.GetBusiness().GetAuthorization().GetPermissionCacheTtl().AsDuration()
	if ttl < 0 {
		return 0
	}
	return ttl
}

func (u *AuthorizationUsecase) apiOperations() []contractrpc.SyncAPIOperation {
	rows := make([]contractrpc.SyncAPIOperation, 0)
	protoregistry.GlobalFiles.RangeFiles(func(file protoreflect.FileDescriptor) bool {
		packageName := string(file.Package())
		if !strings.HasPrefix(packageName, "common.api.app.bff_bbs_admin.") && packageName != "common.api.app.common.v1" {
			return true
		}
		services := file.Services()
		for serviceIndex := range services.Len() {
			service := services.Get(serviceIndex)
			methods := service.Methods()
			for methodIndex := range methods.Len() {
				method := methods.Get(methodIndex)
				options := method.Options()
				if !proto.HasExtension(options, annotations.E_Http) {
					continue
				}
				authorizationRequired := true
				if proto.HasExtension(options, commonv1.E_AuthorizationRequired) {
					if value, ok := proto.GetExtension(options, commonv1.E_AuthorizationRequired).(bool); ok {
						authorizationRequired = value
					}
				}
				rows = append(rows, contractrpc.SyncAPIOperation{
					OperationCode:         fmt.Sprintf("/%s/%s", service.FullName(), method.Name()),
					Name:                  fmt.Sprintf("%s.%s", service.Name(), method.Name()),
					AuthorizationRequired: authorizationRequired,
				})
			}
		}
		return true
	})
	sort.Slice(rows, func(i, j int) bool { return rows[i].OperationCode < rows[j].OperationCode })
	return rows
}
