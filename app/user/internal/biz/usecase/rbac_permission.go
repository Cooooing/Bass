package usecase

import (
	"context"
	"log/slog"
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

	"github.com/samber/lo"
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

// PagePermissionsReq 描述管理端权限目录分页查询条件。
type PagePermissionsReq struct {
	Page           *commonmodel.PageReq
	Realm          commonenum.LoginRealm
	Route          *string
	PermissionType *enum.RbacPermissionType
	Enabled        *bool
}

func (u *RbacPermissionUsecase) PagePermissions(ctx context.Context, req *PagePermissionsReq) ([]*model.RbacPermission, *commonmodel.PageResp, error) {
	if req == nil {
		req = &PagePermissionsReq{}
	}
	rootType := enum.RbacPermissionTypeRootMenu
	menuType := enum.RbacPermissionTypeMenu
	buttonType := enum.RbacPermissionTypeButton
	roots, err := u.permissionRepo.List(ctx, &contractrepository.RbacPermissionReq{Realm: req.Realm, PermissionType: &rootType})
	if err != nil {
		return nil, nil, err
	}
	menus, err := u.permissionRepo.List(ctx, &contractrepository.RbacPermissionReq{Realm: req.Realm, PermissionType: &menuType})
	if err != nil {
		return nil, nil, err
	}
	buttons, err := u.permissionRepo.List(ctx, &contractrepository.RbacPermissionReq{Realm: req.Realm, PermissionType: &buttonType})
	if err != nil {
		return nil, nil, err
	}
	roots = u.permissionTree(roots, menus, buttons, req)
	page := commonmodel.NormalizePage(req.Page)
	start := min(page.Offset(), len(roots))
	end := min(start+page.Limit(), len(roots))
	return roots[start:end], &commonmodel.PageResp{Page: page.Page, Size: page.Size, Total: int64(len(roots))}, nil
}

func (u *RbacPermissionUsecase) permissionTree(roots, menus, buttons []*model.RbacPermission, req *PagePermissionsReq) []*model.RbacPermission {
	rootByID := make(map[int64]*model.RbacPermission, len(roots))
	menuByID := make(map[int64]*model.RbacPermission, len(menus))
	for _, root := range roots {
		rootCopy := *root
		rootCopy.Children = nil
		rootByID[root.ID] = &rootCopy
	}
	for _, menu := range menus {
		if menu.ParentID == nil || rootByID[*menu.ParentID] == nil {
			continue
		}
		menuCopy := *menu
		menuCopy.Children = nil
		menuByID[menu.ID] = &menuCopy
		rootByID[*menu.ParentID].Children = append(rootByID[*menu.ParentID].Children, &menuCopy)
	}
	for _, button := range buttons {
		if button.ParentID == nil || menuByID[*button.ParentID] == nil {
			continue
		}
		buttonCopy := *button
		buttonCopy.Children = nil
		menuByID[*button.ParentID].Children = append(menuByID[*button.ParentID].Children, &buttonCopy)
	}

	filteredRoots := make([]*model.RbacPermission, 0, len(roots))
	for _, root := range roots {
		filteredRoot := *rootByID[root.ID]
		filteredRoot.Children = nil
		for _, menu := range rootByID[root.ID].Children {
			filteredMenu := *menu
			filteredMenu.Children = nil
			buttonsMatched := false
			for _, button := range menu.Children {
				if u.permissionMatches(button, req) {
					filteredMenu.Children = append(filteredMenu.Children, button)
					buttonsMatched = true
				}
			}
			if u.permissionMatches(menu, req) || buttonsMatched {
				filteredRoot.Children = append(filteredRoot.Children, &filteredMenu)
			}
		}
		if u.permissionMatches(root, req) || len(filteredRoot.Children) > 0 {
			filteredRoots = append(filteredRoots, &filteredRoot)
		}
	}
	return filteredRoots
}

func (u *RbacPermissionUsecase) permissionMatches(permission *model.RbacPermission, req *PagePermissionsReq) bool {
	query := ""
	if req.Route != nil {
		query = strings.ToLower(strings.TrimSpace(*req.Route))
	}
	return (req.PermissionType == nil || permission.Type == *req.PermissionType) &&
		(req.Enabled == nil || permission.Enabled == *req.Enabled) &&
		(query == "" || strings.Contains(strings.ToLower(permission.Route), query))
}

func (u *RbacPermissionUsecase) validatePermission(ctx context.Context, req *UpsertPermissionReq) error {
	if req == nil || strings.TrimSpace(req.Route) == "" {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	var expectedChildType enum.RbacPermissionType
	if req.Type == enum.RbacPermissionTypeRootMenu {
		if req.ParentID != nil {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
		expectedChildType = enum.RbacPermissionTypeMenu
	} else {
		if (req.Type != enum.RbacPermissionTypeMenu && req.Type != enum.RbacPermissionTypeButton) || req.ParentID == nil || *req.ParentID == req.ID {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
		expectedParentType := enum.RbacPermissionTypeRootMenu
		expectedChildType = enum.RbacPermissionTypeButton
		if req.Type == enum.RbacPermissionTypeButton {
			expectedParentType = enum.RbacPermissionTypeMenu
			expectedChildType = ""
		}
		parent, err := u.permissionRepo.Get(ctx, &contractrepository.RbacPermissionReq{Realm: req.Realm, ID: new(*req.ParentID), ForUpdate: true})
		if err != nil {
			return err
		}
		if parent == nil || parent.Type != expectedParentType {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
	}
	if req.ID == 0 {
		return nil
	}
	children, err := u.permissionRepo.List(ctx, &contractrepository.RbacPermissionReq{Realm: req.Realm, ParentID: &req.ID})
	if err != nil {
		return err
	}
	if (expectedChildType == "" && len(children) > 0) || !lo.EveryBy(children, func(child *model.RbacPermission) bool { return child.Type == expectedChildType }) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	return nil
}

type UpsertPermissionReq struct {
	ID          int64
	Realm       commonenum.LoginRealm
	Description *string
	Type        enum.RbacPermissionType
	ParentID    *int64
	Route       string
	Icon        *string
	Sort        int
	Enabled     *bool
	APIIDs      []int64
	OperatorID  int64
}

func (u *RbacPermissionUsecase) UpsertPermission(ctx context.Context, req *UpsertPermissionReq) (*model.RbacPermission, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	req.Route = strings.TrimSpace(req.Route)
	if req.Route == "" {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	if req.Description != nil {
		description := strings.TrimSpace(*req.Description)
		req.Description = &description
	}
	if req.OperatorID == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	var saved *model.RbacPermission
	err := u.tx(ctx, func(txCtx context.Context) error {
		if req.ID != 0 {
			existing, err := u.permissionRepo.Get(txCtx, &contractrepository.RbacPermissionReq{Realm: req.Realm, ID: new(req.ID), ForUpdate: true})
			if err != nil {
				return err
			}
			if existing == nil {
				return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
			}
		}
		if err := u.validatePermission(txCtx, req); err != nil {
			return err
		}
		if err := u.validatePermissionAPIIDs(txCtx, req.Realm, req.APIIDs); err != nil {
			return err
		}
		var err error
		if req.ID == 0 {
			enabled := req.Enabled == nil || *req.Enabled
			description := req.Description
			if description != nil && *description == "" {
				description = nil
			}
			saved, err = u.permissionRepo.Create(txCtx, &contractrepository.RbacPermissionCreateReq{Realm: req.Realm, Description: description, Type: req.Type, ParentID: req.ParentID, Route: req.Route, Icon: req.Icon, Sort: req.Sort, Enabled: enabled, CreatedBy: req.OperatorID, UpdatedBy: req.OperatorID})
		} else {
			saved, err = u.permissionRepo.Update(txCtx, &contractrepository.RbacPermissionUpdateReq{ID: req.ID, Realm: req.Realm, Description: req.Description, Type: req.Type, ParentID: req.ParentID, Route: req.Route, Icon: req.Icon, Sort: req.Sort, Enabled: req.Enabled, UpdatedBy: req.OperatorID})
		}
		if err != nil {
			return err
		}
		return u.permissionRepo.ReplacePermissionAPIs(txCtx, &contractrepository.RbacPermissionReplaceAPIsReq{PermissionID: saved.ID, APIIDs: req.APIIDs})
	})
	if err != nil {
		return nil, err
	}
	if err := u.authCacheRepo.DeleteAllAuthorizations(ctx, req.Realm); err != nil {
		slog.Default().WarnContext(ctx, "authorization cache invalidation failed", "realm", req.Realm.String(), "error", err)
	}
	return saved, nil
}

func (u *RbacPermissionUsecase) DeletePermission(ctx context.Context, realm commonenum.LoginRealm, permissionID int64) error {
	if err := u.tx(ctx, func(txCtx context.Context) error {
		permission, err := u.permissionRepo.Get(txCtx, &contractrepository.RbacPermissionReq{Realm: realm, ID: new(permissionID), ForUpdate: true})
		if err != nil {
			return err
		}
		if permission == nil {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
		hasChildren, err := u.permissionRepo.Exist(txCtx, &contractrepository.RbacPermissionReq{Realm: realm, ParentID: &permissionID})
		if err != nil {
			return err
		}
		if hasChildren {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
		return u.permissionRepo.DeleteByIDs(txCtx, &contractrepository.RbacPermissionDeleteByIDsReq{Realm: realm, IDs: []int64{permissionID}})
	}); err != nil {
		return err
	}
	if err := u.authCacheRepo.DeleteAllAuthorizations(ctx, realm); err != nil {
		slog.Default().WarnContext(ctx, "authorization cache invalidation failed", "realm", realm.String(), "error", err)
	}
	return nil
}

func (u *RbacPermissionUsecase) validatePermissionAPIIDs(ctx context.Context, realm commonenum.LoginRealm, apiIDs []int64) error {
	if len(apiIDs) == 0 {
		return nil
	}
	apis, err := u.apiRepo.List(ctx, &contractrepository.RbacAPIReq{Realm: realm, IDs: apiIDs})
	if err != nil {
		return err
	}
	if len(apis) != len(lo.Uniq(apiIDs)) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	for _, api := range apis {
		if !api.Active || !api.AuthorizationRequired {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
	}
	return nil
}
