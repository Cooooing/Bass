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

	"github.com/samber/lo"
)

type RbacAPIUsecase struct {
	tx            utilent.TxFunc
	apiRepo       contractrepository.RbacAPIRepo
	authCacheRepo contractcache.AuthCacheRepo
}

func NewRbacAPIUsecase(tx utilent.TxFunc, apiRepo contractrepository.RbacAPIRepo, authCacheRepo contractcache.AuthCacheRepo) *RbacAPIUsecase {
	return &RbacAPIUsecase{tx: tx, apiRepo: apiRepo, authCacheRepo: authCacheRepo}
}

type SyncAPIsReq struct {
	Realm commonenum.LoginRealm
	Rows  []SyncAPIOperation
}

type SyncAPIOperation struct {
	OperationCode         string
	Name                  string
	AuthorizationRequired bool
}

func (u *RbacAPIUsecase) SyncAPIs(ctx context.Context, req *SyncAPIsReq) error {
	if req == nil || len(req.Rows) == 0 || req.Realm == "" {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	rows := make([]contractrepository.RbacAPISyncOperation, 0, len(req.Rows))
	for _, row := range req.Rows {
		if strings.TrimSpace(row.OperationCode) == "" || strings.TrimSpace(row.Name) == "" {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
		rows = append(rows, contractrepository.RbacAPISyncOperation{OperationCode: row.OperationCode, Name: row.Name, AuthorizationRequired: row.AuthorizationRequired})
	}
	if err := u.tx(ctx, func(txCtx context.Context) error {
		return u.apiRepo.SyncAPIs(txCtx, &contractrepository.RbacAPISyncReq{Realm: req.Realm, Rows: rows})
	}); err != nil {
		return err
	}
	if err := u.authCacheRepo.DeleteAllAuthorizations(ctx, req.Realm); err != nil {
		slog.Default().WarnContext(ctx, "authorization cache invalidation failed", "realm", req.Realm.String(), "error", err)
	}
	return nil
}

// PageAPIsReq 描述管理端接口目录分页查询条件。
type PageAPIsReq struct {
	Page                  *commonmodel.PageReq
	Realm                 commonenum.LoginRealm
	Name                  *string
	OperationCode         *string
	AuthorizationRequired *bool
	Active                *bool
}

func (u *RbacAPIUsecase) PageAPIs(ctx context.Context, req *PageAPIsReq) ([]*model.RbacAPI, *commonmodel.PageResp, error) {
	if req == nil {
		req = &PageAPIsReq{}
	}
	return u.apiRepo.Page(ctx, &contractrepository.RbacAPIReq{
		Realm:                 req.Realm,
		Name:                  req.Name,
		OperationCode:         req.OperationCode,
		AuthorizationRequired: req.AuthorizationRequired,
		Active:                req.Active,
	}, req.Page)
}

// DeleteAPIsReq 描述同一登录域中待删除的 API 目录项。
type DeleteAPIsReq struct {
	Realm commonenum.LoginRealm
	IDs   []int64
}

func (u *RbacAPIUsecase) DeleteAPIs(ctx context.Context, req *DeleteAPIsReq) error {
	if req == nil || req.Realm == "" || len(req.IDs) == 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	ids := lo.Uniq(req.IDs)
	for _, id := range ids {
		if id <= 0 {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
	}
	if err := u.tx(ctx, func(txCtx context.Context) error {
		rows, err := u.apiRepo.List(txCtx, &contractrepository.RbacAPIReq{Realm: req.Realm, IDs: ids, ForUpdate: true})
		if err != nil {
			return err
		}
		if len(rows) != len(ids) {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
		for _, row := range rows {
			if row.Active {
				return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
			}
		}
		return u.apiRepo.DeleteByIDs(txCtx, &contractrepository.RbacAPIDeleteByIDsReq{Realm: req.Realm, IDs: ids})
	}); err != nil {
		return err
	}
	if err := u.authCacheRepo.DeleteAllAuthorizations(ctx, req.Realm); err != nil {
		slog.Default().WarnContext(ctx, "authorization cache invalidation failed", "realm", req.Realm.String(), "error", err)
	}
	return nil
}
