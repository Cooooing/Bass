package usecase

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"common/pkg/apperror"

	contractcache "bff_bbs_admin/internal/biz/contract/cache"
	contractrpc "bff_bbs_admin/internal/biz/contract/rpc"

	commonenum "common/pkg/enum"
	cerrors "common/proto/gen/common/errors/v1"

	"bff_bbs_admin/internal/biz/model"
	"bff_bbs_admin/internal/config"
)

type RbacAuthorizationUsecase struct {
	repo     contractrpc.RbacAuthorizationRepo
	roleRepo contractrpc.RbacRoleRepo
	cache    contractcache.AuthorizationCacheRepo
	config   *config.Bootstrap
	logger   *slog.Logger
}

func NewRbacAuthorizationUsecase(repo contractrpc.RbacAuthorizationRepo, roleRepo contractrpc.RbacRoleRepo, cache contractcache.AuthorizationCacheRepo, config *config.Bootstrap, logger *slog.Logger) *RbacAuthorizationUsecase {
	return &RbacAuthorizationUsecase{repo: repo, roleRepo: roleRepo, cache: cache, config: config, logger: logger}
}

type GetPrincipalReq struct {
	UserID int64
}

func (u *RbacAuthorizationUsecase) GetPrincipal(ctx context.Context, req *GetPrincipalReq) (*model.RbacPrincipal, error) {
	if req == nil || req.UserID == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	rootRoleName := ""
	if u.config != nil && u.config.GetBusiness() != nil && u.config.GetBusiness().GetAuthorization() != nil && u.config.GetBusiness().GetAuthorization().GetRootRole() != nil {
		rootRoleName = strings.ToLower(strings.TrimSpace(u.config.GetBusiness().GetAuthorization().GetRootRole().GetName()))
	}
	isRoot := false
	if rootRoleName != "" {
		ttl := time.Duration(0)
		if u.config != nil && u.config.GetBusiness() != nil && u.config.GetBusiness().GetAuthorization() != nil && u.config.GetBusiness().GetAuthorization().GetPermissionCacheTtl() != nil {
			ttl = u.config.GetBusiness().GetAuthorization().GetPermissionCacheTtl().AsDuration()
		}
		found := false
		if ttl > 0 {
			cached, cacheFound, err := u.cache.GetRootRole(ctx, rootRoleName, req.UserID)
			if err != nil {
				u.logger.WarnContext(ctx, "root role cache read failed; checking user service", "error", err)
			} else {
				found = cacheFound
				isRoot = cached
			}
		}
		if !found {
			var err error
			var expiresAt *time.Time
			isRoot, expiresAt, err = u.roleRepo.ExistRole(ctx, &contractrpc.ExistRoleReq{Realm: commonenum.LoginRealmBBSAdmin.String(), Name: rootRoleName, UserID: req.UserID, Enabled: true})
			if err != nil {
				return nil, err
			}
			if isRoot && expiresAt != nil {
				ttl = min(ttl, time.Until(*expiresAt))
			}
			if cacheErr := u.cache.SetRootRole(ctx, rootRoleName, req.UserID, isRoot, ttl); cacheErr != nil {
				u.logger.WarnContext(ctx, "root role cache write failed", "error", cacheErr)
			}
		}
	}
	principal, err := u.repo.GetPrincipal(ctx, &contractrpc.GetPrincipalReq{UserID: req.UserID, IsRoot: isRoot})
	if principal != nil {
		principal.IsRoot = isRoot
	}
	return principal, err
}
