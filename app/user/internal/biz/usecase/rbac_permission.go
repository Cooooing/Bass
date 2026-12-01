package usecase

import (
	"context"
	"slices"
	"strings"

	contractcache "user/internal/biz/contract/cache"
	contractrepository "user/internal/biz/contract/repository"

	"common/pkg/apperror"
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	cerrors "common/proto/gen/common/errors/v1"

	"user/internal/biz/model"
	"user/internal/enum"
)

type RbacPermissionUsecase struct {
	tx             utilent.TxFunc
	permissionRepo contractrepository.RbacPermissionRepo
	apiRepo        contractrepository.RbacAPIRepo
	authCacheRepo  contractcache.AuthCacheRepo
}

func NewRbacPermissionUsecase(tx utilent.TxFunc, permissionRepo contractrepository.RbacPermissionRepo, apiRepo contractrepository.RbacAPIRepo, authCacheRepo contractcache.AuthCacheRepo) *RbacPermissionUsecase {
	return &RbacPermissionUsecase{tx: tx, permissionRepo: permissionRepo, apiRepo: apiRepo, authCacheRepo: authCacheRepo}
}

func (u *RbacPermissionUsecase) PagePermissions(ctx context.Context, page *commonmodel.PageReq, keyword string, permissionType *enum.RbacPermissionType) ([]*model.RbacPermission, *commonmodel.PageResp, error) {
	return u.permissionRepo.PagePermissions(ctx, commonenum.LoginRealmBBSAdmin, page, keyword, permissionType)
}

func (u *RbacPermissionUsecase) UpsertPermission(ctx context.Context, row *model.RbacPermission, operatorID int64) (*model.RbacPermission, error) {
	if err := u.validatePermission(ctx, row); err != nil {
		return nil, err
	}
	if operatorID == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if row.ID != 0 {
		existing, err := u.permissionRepo.GetPermission(ctx, commonenum.LoginRealmBBSAdmin, row.ID)
		if err != nil || existing == nil || existing.Code != row.Code {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
	}
	if err := u.validatePermissionAPIIDs(ctx, row.APIIDs); err != nil {
		return nil, err
	}
	row.UpdatedBy = new(operatorID)
	row.Realm = commonenum.LoginRealmBBSAdmin
	if row.ID == 0 {
		row.CreatedBy = new(operatorID)
	}
	var saved *model.RbacPermission
	err := u.tx(ctx, func(txCtx context.Context) error {
		var err error
		saved, err = u.permissionRepo.SavePermission(txCtx, row)
		if err != nil {
			return err
		}
		return u.permissionRepo.ReplacePermissionAPIs(txCtx, saved.ID, row.APIIDs)
	})
	if err != nil {
		return nil, err
	}
	_ = u.authCacheRepo.DeleteAllAdminAuthorizations(ctx, commonenum.LoginRealmBBSAdmin)
	return saved, nil
}

func (u *RbacPermissionUsecase) DeletePermission(ctx context.Context, permissionID int64) error {
	all, err := u.permissionRepo.ListPermissions(ctx, commonenum.LoginRealmBBSAdmin)
	if err != nil {
		return err
	}
	found := false
	for _, permission := range all {
		if permission.ID == permissionID {
			found = true
		}
		if permission.ParentID != nil && *permission.ParentID == permissionID {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
	}
	if !found {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if err = u.tx(ctx, func(txCtx context.Context) error {
		return u.permissionRepo.DeletePermission(txCtx, commonenum.LoginRealmBBSAdmin, permissionID)
	}); err != nil {
		return err
	}
	_ = u.authCacheRepo.DeleteAllAdminAuthorizations(ctx, commonenum.LoginRealmBBSAdmin)
	return nil
}

func (u *RbacPermissionUsecase) validatePermission(ctx context.Context, row *model.RbacPermission) error {
	if row == nil || strings.TrimSpace(row.Code) == "" || strings.TrimSpace(row.Name) == "" {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if row.Type == enum.RbacPermissionTypeRootMenu {
		if row.ParentID != nil {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
		return nil
	}
	if row.Type != enum.RbacPermissionTypeMenu && row.Type != enum.RbacPermissionTypeButton || row.ParentID == nil || *row.ParentID == row.ID {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	parent, err := u.permissionRepo.GetPermission(ctx, commonenum.LoginRealmBBSAdmin, *row.ParentID)
	if err != nil || parent == nil || parent.Type == enum.RbacPermissionTypeButton {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	for current := parent; current.ParentID != nil; {
		if *current.ParentID == row.ID {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
		current, err = u.permissionRepo.GetPermission(ctx, commonenum.LoginRealmBBSAdmin, *current.ParentID)
		if err != nil || current == nil {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
	}
	return nil
}

func (u *RbacPermissionUsecase) validatePermissionAPIIDs(ctx context.Context, apiIDs []int64) error {
	apis, err := u.apiRepo.GetAPIsByIDs(ctx, commonenum.LoginRealmBBSAdmin, apiIDs)
	if err != nil || len(apis) != len(u.uniqueInt64(apiIDs)) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	for _, api := range apis {
		if !api.Active || !api.AuthorizationRequired {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
	}
	return nil
}

func (u *RbacPermissionUsecase) uniqueInt64(values []int64) []int64 {
	if len(values) == 0 {
		return nil
	}
	rows := slices.Clone(values)
	slices.Sort(rows)
	return slices.Compact(rows)
}
