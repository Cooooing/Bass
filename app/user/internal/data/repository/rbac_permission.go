package repository

import (
	"context"
	"strings"

	"common/pkg/apperror"
	cerrors "common/proto/gen/common/errors/v1"

	contractrepository "user/internal/biz/contract/repository"

	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"

	"user/internal/biz/model"
	"user/internal/data/gen"
	"user/internal/data/gen/rbacpermission"
	"user/internal/enum"

	entsql "entgo.io/ent/dialect/sql"

	"github.com/samber/lo"
)

var _ contractrepository.RbacPermissionRepo = (*RbacPermissionRepo)(nil)

type RbacPermissionRepo struct {
	db *gen.Client
}

func NewRbacPermissionRepo(db *gen.Client) contractrepository.RbacPermissionRepo {
	return &RbacPermissionRepo{db: db}
}

func (r *RbacPermissionRepo) Get(ctx context.Context, req *contractrepository.RbacPermissionReq) (*model.RbacPermission, error) {
	query := r.permissionQuery(ctx, req)
	if req != nil && req.ForUpdate {
		rows, err := query.Modify(func(selector *entsql.Selector) { selector.ForUpdate() }).All(ctx)
		if err != nil {
			return nil, err
		}
		if len(rows) == 0 {
			return nil, nil
		}
		return r.permission(ctx, rows[0])
	}
	row, err := query.Only(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.permission(ctx, row)
}

func (r *RbacPermissionRepo) List(ctx context.Context, req *contractrepository.RbacPermissionReq) ([]*model.RbacPermission, error) {
	rows, err := r.permissionQuery(ctx, req).Order(rbacpermission.BySort(), rbacpermission.ByID()).All(ctx)
	if err != nil {
		return nil, err
	}
	return r.permissions(ctx, rows)
}

func (r *RbacPermissionRepo) Map(ctx context.Context, req *contractrepository.RbacPermissionReq) (map[int64]*model.RbacPermission, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.RbacPermission, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *RbacPermissionRepo) Page(ctx context.Context, req *contractrepository.RbacPermissionReq, page *commonmodel.PageReq) ([]*model.RbacPermission, *commonmodel.PageResp, error) {
	page = commonmodel.NormalizePage(page)
	query := r.permissionQuery(ctx, req)
	total, err := query.Count(ctx)
	if err != nil {
		return nil, nil, err
	}
	rows, err := query.Order(rbacpermission.BySort(), rbacpermission.ByID()).Offset(page.Offset()).Limit(page.Limit()).All(ctx)
	if err != nil {
		return nil, nil, err
	}
	result, err := r.permissions(ctx, rows)
	if err != nil {
		return nil, nil, err
	}
	return result, &commonmodel.PageResp{Page: page.Page, Size: page.Size, Total: int64(total)}, nil
}

func (r *RbacPermissionRepo) Count(ctx context.Context, req *contractrepository.RbacPermissionReq) (int, error) {
	return r.permissionQuery(ctx, req).Count(ctx)
}

func (r *RbacPermissionRepo) Exist(ctx context.Context, req *contractrepository.RbacPermissionReq) (bool, error) {
	return r.permissionQuery(ctx, req).Exist(ctx)
}

func (r *RbacPermissionRepo) Create(ctx context.Context, req *contractrepository.RbacPermissionCreateReq) (*model.RbacPermission, error) {
	create := r.getClient(ctx).RbacPermission.Create().SetRealm(rbacpermission.Realm(req.Realm)).SetType(rbacpermission.Type(req.Type)).SetRoute(req.Route).SetSort(req.Sort).SetEnabled(req.Enabled).SetCreatedBy(req.CreatedBy).SetUpdatedBy(req.UpdatedBy)
	create.SetNillableDescription(req.Description)
	if req.ParentID != nil {
		create.SetParentID(*req.ParentID)
	}
	if req.Icon != nil {
		create.SetIcon(*req.Icon)
	}
	saved, err := create.Save(ctx)
	if err != nil {
		if gen.IsConstraintError(err) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
		return nil, err
	}
	return r.permission(ctx, saved)
}

func (r *RbacPermissionRepo) Update(ctx context.Context, req *contractrepository.RbacPermissionUpdateReq) (*model.RbacPermission, error) {
	update := r.getClient(ctx).RbacPermission.UpdateOneID(req.ID).SetRealm(rbacpermission.Realm(req.Realm)).SetType(rbacpermission.Type(req.Type)).SetRoute(req.Route).SetSort(req.Sort).SetUpdatedBy(req.UpdatedBy)
	if req.Description != nil {
		if strings.TrimSpace(*req.Description) == "" {
			update.ClearDescription()
		} else {
			update.SetDescription(*req.Description)
		}
	}
	if req.Enabled != nil {
		update.SetEnabled(*req.Enabled)
	}
	r.setPermissionOptionalFields(update, req)
	saved, err := update.Save(ctx)
	if err != nil {
		if gen.IsConstraintError(err) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
		return nil, err
	}
	return r.permission(ctx, saved)
}

func (r *RbacPermissionRepo) DeleteByIDs(ctx context.Context, req *contractrepository.RbacPermissionDeleteByIDsReq) error {
	if req == nil || len(req.IDs) == 0 {
		return nil
	}
	client := r.getClient(ctx)
	if err := client.RbacPermission.Update().Where(rbacpermission.IDIn(req.IDs...), rbacpermission.RealmEQ(rbacpermission.Realm(req.Realm))).ClearRoles().ClearApis().Exec(ctx); err != nil {
		return err
	}
	_, err := client.RbacPermission.Delete().Where(rbacpermission.IDIn(req.IDs...), rbacpermission.RealmEQ(rbacpermission.Realm(req.Realm))).Exec(ctx)
	return err
}

func (r *RbacPermissionRepo) ListAPIIDsByPermissions(ctx context.Context, req *contractrepository.RbacPermissionListAPIIDsReq) ([]int64, error) {
	if req == nil || len(req.PermissionIDs) == 0 {
		return nil, nil
	}
	return r.getClient(ctx).RbacPermission.Query().Where(rbacpermission.IDIn(req.PermissionIDs...)).QueryApis().IDs(ctx)
}

func (r *RbacPermissionRepo) ReplacePermissionAPIs(ctx context.Context, req *contractrepository.RbacPermissionReplaceAPIsReq) error {
	if req == nil || req.PermissionID == 0 {
		return nil
	}
	return r.getClient(ctx).RbacPermission.UpdateOneID(req.PermissionID).ClearApis().AddAPIIDs(lo.Uniq(req.APIIDs)...).Exec(ctx)
}

func (r *RbacPermissionRepo) permissionQuery(ctx context.Context, req *contractrepository.RbacPermissionReq) *gen.RbacPermissionQuery {
	query := r.getClient(ctx).RbacPermission.Query()
	if req == nil {
		return query
	}
	query = query.Where(rbacpermission.RealmEQ(rbacpermission.Realm(req.Realm)))
	if req.ID != nil {
		query = query.Where(rbacpermission.ID(*req.ID))
	}
	if req.ParentID != nil {
		query = query.Where(rbacpermission.ParentID(*req.ParentID))
	}
	if req.IDs != nil {
		query = query.Where(rbacpermission.IDIn(req.IDs...))
	}
	if req.Route != nil {
		query = query.Where(rbacpermission.RouteEQ(strings.TrimSpace(*req.Route)))
	}
	if req.PermissionType != nil {
		query = query.Where(rbacpermission.TypeEQ(rbacpermission.Type(*req.PermissionType)))
	}
	if req.Enabled != nil {
		query = query.Where(rbacpermission.EnabledEQ(*req.Enabled))
	}
	return query
}

func (r *RbacPermissionRepo) getClient(ctx context.Context) *gen.Client {
	if client, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return client
	}
	return r.db
}

func (r *RbacPermissionRepo) setPermissionOptionalFields(update *gen.RbacPermissionUpdateOne, req *contractrepository.RbacPermissionUpdateReq) {
	if req.ParentID == nil {
		update.ClearParentID()
	} else {
		update.SetParentID(*req.ParentID)
	}
	if req.Icon == nil {
		update.ClearIcon()
	} else {
		update.SetIcon(*req.Icon)
	}
}

func (r *RbacPermissionRepo) permission(ctx context.Context, row *gen.RbacPermission) (*model.RbacPermission, error) {
	item := &model.RbacPermission{ID: row.ID, Realm: commonenum.LoginRealm(row.Realm), Description: row.Description, Type: enum.RbacPermissionType(row.Type), ParentID: row.ParentID, Route: row.Route, Icon: row.Icon, Sort: row.Sort, Enabled: row.Enabled, CreatedBy: row.CreatedBy, UpdatedBy: row.UpdatedBy, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
	apiIDs, err := r.permissionAPIIDs(ctx, []int64{row.ID})
	if err != nil {
		return nil, err
	}
	item.APIIDs = apiIDs[row.ID]
	return item, nil
}

func (r *RbacPermissionRepo) permissions(ctx context.Context, rows []*gen.RbacPermission) ([]*model.RbacPermission, error) {
	permissionIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		permissionIDs = append(permissionIDs, row.ID)
	}
	apiIDs, err := r.permissionAPIIDs(ctx, permissionIDs)
	if err != nil {
		return nil, err
	}
	result := make([]*model.RbacPermission, 0, len(rows))
	for _, row := range rows {
		item := &model.RbacPermission{ID: row.ID, Realm: commonenum.LoginRealm(row.Realm), Description: row.Description, Type: enum.RbacPermissionType(row.Type), ParentID: row.ParentID, Route: row.Route, Icon: row.Icon, Sort: row.Sort, Enabled: row.Enabled, CreatedBy: row.CreatedBy, UpdatedBy: row.UpdatedBy, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
		item.APIIDs = apiIDs[row.ID]
		result = append(result, item)
	}
	return result, nil
}

func (r *RbacPermissionRepo) permissionAPIIDs(ctx context.Context, permissionIDs []int64) (map[int64][]int64, error) {
	result := make(map[int64][]int64, len(permissionIDs))
	if len(permissionIDs) == 0 {
		return result, nil
	}
	rows, err := r.getClient(ctx).RbacPermission.Query().Where(rbacpermission.IDIn(permissionIDs...)).WithApis().All(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		for _, api := range row.Edges.Apis {
			result[row.ID] = append(result[row.ID], api.ID)
		}
	}
	return result, nil
}
