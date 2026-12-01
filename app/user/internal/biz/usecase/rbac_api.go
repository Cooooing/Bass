package usecase

import (
	"context"
	"strings"

	contractcache "user/internal/biz/contract/cache"
	contractrepository "user/internal/biz/contract/repository"

	"common/pkg/apperror"
	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	cerrors "common/proto/gen/common/errors/v1"

	"user/internal/biz/model"
)

type RbacAPIUsecase struct {
	tx            utilent.TxFunc
	apiRepo       contractrepository.RbacAPIRepo
	authCacheRepo contractcache.AuthCacheRepo
}

func NewRbacAPIUsecase(tx utilent.TxFunc, apiRepo contractrepository.RbacAPIRepo, authCacheRepo contractcache.AuthCacheRepo) *RbacAPIUsecase {
	return &RbacAPIUsecase{tx: tx, apiRepo: apiRepo, authCacheRepo: authCacheRepo}
}

func (u *RbacAPIUsecase) SyncAPIs(ctx context.Context, rows []*model.RbacAPI) error {
	if len(rows) == 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
	}
	for _, row := range rows {
		if row == nil || strings.TrimSpace(row.OperationCode) == "" || strings.TrimSpace(row.Name) == "" {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
		row.Realm = commonenum.LoginRealmBBSAdmin
	}
	if err := u.tx(ctx, func(txCtx context.Context) error {
		return u.apiRepo.SyncAPIs(txCtx, &contractrepository.RbacAPISyncReq{Realm: commonenum.LoginRealmBBSAdmin, Rows: rows})
	}); err != nil {
		return err
	}
	_ = u.authCacheRepo.DeleteAllAdminAuthorizations(ctx, commonenum.LoginRealmBBSAdmin)
	return nil
}

// PageAPIsReq 描述管理端接口目录分页查询条件。
type PageAPIsReq struct {
	Page                  *commonmodel.PageReq
	Keyword               string
	AuthorizationRequired *bool
	Active                *bool
}

func (u *RbacAPIUsecase) PageAPIs(ctx context.Context, req *PageAPIsReq) ([]*model.RbacAPI, *commonmodel.PageResp, error) {
	if req == nil {
		req = &PageAPIsReq{}
	}
	return u.apiRepo.Page(ctx, &contractrepository.RbacAPIReq{
		Realm:                 commonenum.LoginRealmBBSAdmin,
		Keyword:               new(strings.TrimSpace(req.Keyword)),
		AuthorizationRequired: req.AuthorizationRequired,
		Active:                req.Active,
	}, req.Page)
}
