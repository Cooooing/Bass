package repository

import (
	"context"
	"time"

	"common/pkg/apperror"
	cerrors "common/proto/gen/common/errors/v1"

	contractrepository "user/internal/biz/contract/repository"

	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"

	"user/internal/biz/model"
	"user/internal/data/gen"
	"user/internal/data/gen/rbacpermission"
	"user/internal/data/gen/rbacrole"
	"user/internal/data/gen/rbacuserrole"

	"github.com/samber/lo"
)

var _ contractrepository.RbacRoleRepo = (*RbacRoleRepo)(nil)

type RbacRoleRepo struct {
	db *gen.Client
}

func NewRbacRoleRepo(db *gen.Client) contractrepository.RbacRoleRepo {
	return &RbacRoleRepo{db: db}
}

func (r *RbacRoleRepo) getClient(ctx context.Context) *gen.Client {
	if client, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return client
	}
	return r.db
}

func (r *RbacRoleRepo) Get(ctx context.Context, req *contractrepository.RbacRoleReq) (*model.RbacRole, error) {
	query, err := r.roleQuery(ctx, req)
	if err != nil {
		return nil, err
	}
	row, err := query.Only(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.role(row), nil
}

func (r *RbacRoleRepo) List(ctx context.Context, req *contractrepository.RbacRoleReq) ([]*model.RbacRole, error) {
	query, err := r.roleQuery(ctx, req)
	if err != nil {
		return nil, err
	}
	rows, err := query.Order(rbacrole.ByID()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.RbacRole, 0, len(rows))
	for _, row := range rows {
		result = append(result, &model.RbacRole{ID: row.ID, Realm: commonenum.LoginRealm(row.Realm), Name: row.Name, Description: row.Description, Enabled: row.Enabled, CreatedBy: row.CreatedBy, UpdatedBy: row.UpdatedBy, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt})
	}
	return result, nil
}

func (r *RbacRoleRepo) Map(ctx context.Context, req *contractrepository.RbacRoleReq) (map[int64]*model.RbacRole, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.RbacRole, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *RbacRoleRepo) Page(ctx context.Context, req *contractrepository.RbacRoleReq, page *commonmodel.PageReq) ([]*model.RbacRole, *commonmodel.PageResp, error) {
	page = commonmodel.NormalizePage(page)
	query, err := r.roleQuery(ctx, req)
	if err != nil {
		return nil, nil, err
	}
	total, err := query.Count(ctx)
	if err != nil {
		return nil, nil, err
	}
	rows, err := query.Order(rbacrole.ByID()).Offset(page.Offset()).Limit(page.Limit()).All(ctx)
	if err != nil {
		return nil, nil, err
	}
	result := make([]*model.RbacRole, 0, len(rows))
	for _, row := range rows {
		result = append(result, &model.RbacRole{ID: row.ID, Realm: commonenum.LoginRealm(row.Realm), Name: row.Name, Description: row.Description, Enabled: row.Enabled, CreatedBy: row.CreatedBy, UpdatedBy: row.UpdatedBy, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt})
	}
	return result, &commonmodel.PageResp{Page: page.Page, Size: page.Size, Total: int64(total)}, nil
}

func (r *RbacRoleRepo) Count(ctx context.Context, req *contractrepository.RbacRoleReq) (int, error) {
	query, err := r.roleQuery(ctx, req)
	if err != nil {
		return 0, err
	}
	return query.Count(ctx)
}

func (r *RbacRoleRepo) Exist(ctx context.Context, req *contractrepository.RbacRoleReq) (bool, error) {
	query, err := r.roleQuery(ctx, req)
	if err != nil {
		return false, err
	}
	return query.Exist(ctx)
}

func (r *RbacRoleRepo) activeRoleIDsByUser(ctx context.Context, userID int64) ([]int64, error) {
	links, err := r.getClient(ctx).RbacUserRole.Query().Where(
		rbacuserrole.UserID(userID),
		rbacuserrole.Or(rbacuserrole.ExpiresAtIsNil(), rbacuserrole.ExpiresAtGT(time.Now())),
	).All(ctx)
	if err != nil {
		return nil, err
	}
	roleIDs := make([]int64, 0, len(links))
	for _, link := range links {
		roleIDs = append(roleIDs, link.RoleID)
	}
	return roleIDs, nil
}

func (r *RbacRoleRepo) NearestUserRoleExpiry(ctx context.Context, req *contractrepository.RbacRoleNearestUserRoleExpiryReq) (*time.Time, error) {
	if req == nil || req.UserID == 0 || req.Realm == "" {
		return nil, nil
	}
	roleQuery := r.getClient(ctx).RbacRole.Query().Where(rbacrole.RealmEQ(rbacrole.Realm(req.Realm)))
	if req.RoleName != nil {
		roleQuery = roleQuery.Where(rbacrole.NameEqualFold(*req.RoleName))
	}
	if req.Enabled != nil {
		roleQuery = roleQuery.Where(rbacrole.EnabledEQ(*req.Enabled))
	}
	roleIDs, err := roleQuery.IDs(ctx)
	if err != nil || len(roleIDs) == 0 {
		return nil, err
	}
	link, err := r.getClient(ctx).RbacUserRole.Query().Where(
		rbacuserrole.UserID(req.UserID),
		rbacuserrole.RoleIDIn(roleIDs...),
		rbacuserrole.ExpiresAtGT(time.Now()),
	).Order(rbacuserrole.ByExpiresAt()).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return link.ExpiresAt, nil
}

func (r *RbacRoleRepo) ListUserIDsByRole(ctx context.Context, req *contractrepository.RbacRoleListUserIDsReq) ([]int64, error) {
	if req == nil || req.RoleID == 0 {
		return nil, nil
	}
	links, err := r.getClient(ctx).RbacUserRole.Query().Where(
		rbacuserrole.RoleID(req.RoleID),
		rbacuserrole.Or(rbacuserrole.ExpiresAtIsNil(), rbacuserrole.ExpiresAtGT(time.Now())),
	).All(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(links))
	for _, link := range links {
		ids = append(ids, link.UserID)
	}
	return ids, nil
}

func (r *RbacRoleRepo) Create(ctx context.Context, req *contractrepository.RbacRoleCreateReq) (*model.RbacRole, error) {
	client := r.getClient(ctx)
	create := client.RbacRole.Create().SetRealm(rbacrole.Realm(req.Realm)).SetName(req.Name).SetDescription(req.Description).SetEnabled(req.Enabled)
	if req.CreatedBy != nil {
		create.SetCreatedBy(*req.CreatedBy)
	}
	if req.UpdatedBy != nil {
		create.SetUpdatedBy(*req.UpdatedBy)
	}
	saved, err := create.Save(ctx)
	if err != nil {
		if gen.IsConstraintError(err) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
		return nil, err
	}
	return r.role(saved), nil
}

func (r *RbacRoleRepo) Update(ctx context.Context, req *contractrepository.RbacRoleUpdateReq) (*model.RbacRole, error) {
	update := r.getClient(ctx).RbacRole.UpdateOneID(req.ID).
		SetRealm(rbacrole.Realm(req.Realm)).
		SetName(req.Name).
		SetDescription(req.Description).
		SetUpdatedBy(req.UpdatedBy)
	if req.Enabled != nil {
		update.SetEnabled(*req.Enabled)
	}
	saved, err := update.Save(ctx)
	if err != nil {
		if gen.IsConstraintError(err) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
		}
		return nil, err
	}
	return r.role(saved), nil
}

func (r *RbacRoleRepo) DeleteByIDs(ctx context.Context, req *contractrepository.RbacRoleDeleteByIDsReq) error {
	if req == nil || len(req.IDs) == 0 {
		return nil
	}
	client := r.getClient(ctx)
	if err := client.RbacRole.Update().Where(rbacrole.IDIn(req.IDs...), rbacrole.RealmEQ(rbacrole.Realm(req.Realm))).ClearPermissions().Exec(ctx); err != nil {
		return err
	}
	if _, err := client.RbacUserRole.Delete().Where(rbacuserrole.RoleIDIn(req.IDs...)).Exec(ctx); err != nil {
		return err
	}
	_, err := client.RbacRole.Delete().Where(rbacrole.IDIn(req.IDs...), rbacrole.RealmEQ(rbacrole.Realm(req.Realm))).Exec(ctx)
	return err
}

func (r *RbacRoleRepo) ListPermissionIDsByRole(ctx context.Context, req *contractrepository.RbacRoleListPermissionIDsReq) ([]int64, error) {
	if req == nil || len(req.RoleIDs) == 0 {
		return nil, nil
	}
	return r.getClient(ctx).RbacRole.Query().Where(rbacrole.IDIn(req.RoleIDs...), rbacrole.RealmEQ(rbacrole.Realm(req.Realm))).QueryPermissions().Where(rbacpermission.RealmEQ(rbacpermission.Realm(req.Realm))).IDs(ctx)
}

func (r *RbacRoleRepo) MapPermissionIDsByRole(ctx context.Context, req *contractrepository.RbacRoleMapPermissionIDsReq) (map[int64][]int64, error) {
	if req == nil || len(req.RoleIDs) == 0 {
		return map[int64][]int64{}, nil
	}
	rows, err := r.getClient(ctx).RbacRole.Query().Where(rbacrole.IDIn(req.RoleIDs...), rbacrole.RealmEQ(rbacrole.Realm(req.Realm))).WithPermissions(func(query *gen.RbacPermissionQuery) {
		query.Where(rbacpermission.RealmEQ(rbacpermission.Realm(req.Realm)))
	}).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make(map[int64][]int64, len(rows))
	for _, row := range rows {
		permissionIDs := make([]int64, 0, len(row.Edges.Permissions))
		for _, permission := range row.Edges.Permissions {
			permissionIDs = append(permissionIDs, permission.ID)
		}
		result[row.ID] = permissionIDs
	}
	return result, nil
}

func (r *RbacRoleRepo) PageUserRoles(ctx context.Context, req *contractrepository.RbacRolePageUserRolesReq, page *commonmodel.PageReq) ([]*model.RbacUserRole, *commonmodel.PageResp, error) {
	if req == nil || req.UserID == 0 {
		return []*model.RbacUserRole{}, &commonmodel.PageResp{}, nil
	}
	roleIDs, err := r.getClient(ctx).RbacRole.Query().Where(rbacrole.RealmEQ(rbacrole.Realm(req.Realm))).IDs(ctx)
	if err != nil {
		return nil, nil, err
	}
	page = commonmodel.NormalizePage(page)
	if len(roleIDs) == 0 {
		return []*model.RbacUserRole{}, &commonmodel.PageResp{Page: page.Page, Size: page.Size}, nil
	}
	query := r.getClient(ctx).RbacUserRole.Query().Where(
		rbacuserrole.UserID(req.UserID),
		rbacuserrole.RoleIDIn(roleIDs...),
		rbacuserrole.Or(rbacuserrole.ExpiresAtIsNil(), rbacuserrole.ExpiresAtGT(time.Now())),
	)
	total, err := query.Count(ctx)
	if err != nil {
		return nil, nil, err
	}
	links, err := query.Order(rbacuserrole.ByID()).Offset(page.Offset()).Limit(page.Limit()).All(ctx)
	if err != nil {
		return nil, nil, err
	}
	linkRoleIDs := make([]int64, 0, len(links))
	for _, link := range links {
		linkRoleIDs = append(linkRoleIDs, link.RoleID)
	}
	roles, err := r.Map(ctx, &contractrepository.RbacRoleReq{Realm: req.Realm, IDs: linkRoleIDs})
	if err != nil {
		return nil, nil, err
	}
	rows := make([]*model.RbacUserRole, 0, len(links))
	for _, link := range links {
		if role := roles[link.RoleID]; role != nil {
			rows = append(rows, &model.RbacUserRole{Role: role, GrantedBy: link.GrantedBy, ExpiresAt: link.ExpiresAt, CreatedAt: link.CreatedAt, UpdatedAt: link.UpdatedAt})
		}
	}
	return rows, &commonmodel.PageResp{Page: page.Page, Size: page.Size, Total: int64(total)}, nil
}

func (r *RbacRoleRepo) ReplaceRolePermissions(ctx context.Context, req *contractrepository.RbacRoleReplacePermissionsReq) error {
	if req == nil || req.RoleID == 0 {
		return nil
	}
	client := r.getClient(ctx)
	return client.RbacRole.Update().Where(rbacrole.ID(req.RoleID)).ClearPermissions().AddPermissionIDs(lo.Uniq(req.PermissionIDs)...).SetUpdatedBy(req.UpdatedBy).Exec(ctx)
}

func (r *RbacRoleRepo) ReplaceUserRoles(ctx context.Context, req *contractrepository.RbacRoleReplaceUserRolesReq) error {
	if req == nil || req.UserID == 0 {
		return nil
	}
	roleIDs, err := r.getClient(ctx).RbacRole.Query().Where(rbacrole.RealmEQ(rbacrole.Realm(req.Realm))).IDs(ctx)
	if err != nil {
		return err
	}
	if len(roleIDs) > 0 {
		if _, err = r.getClient(ctx).RbacUserRole.Delete().Where(rbacuserrole.UserID(req.UserID), rbacuserrole.RoleIDIn(roleIDs...)).Exec(ctx); err != nil {
			return err
		}
	}
	for _, assignment := range req.Assignments {
		create := r.getClient(ctx).RbacUserRole.Create().SetUserID(req.UserID).SetRoleID(assignment.RoleID).SetGrantedBy(assignment.GrantedBy)
		if assignment.ExpiresAt != nil {
			create.SetExpiresAt(*assignment.ExpiresAt)
		}
		if err = create.Exec(ctx); err != nil {
			if gen.IsConstraintError(err) {
				return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_INVALID)
			}
			return err
		}
	}
	return nil
}

func (r *RbacRoleRepo) GrantRole(ctx context.Context, req *contractrepository.RbacRoleGrantReq) error {
	if req == nil || req.UserID == 0 || req.RoleID == 0 || req.GrantedBy == 0 {
		return nil
	}
	client := r.getClient(ctx)
	exists, err := client.RbacUserRole.Query().Where(rbacuserrole.UserID(req.UserID), rbacuserrole.RoleID(req.RoleID)).Exist(ctx)
	if err != nil {
		return err
	}
	if exists {
		update := client.RbacUserRole.Update().Where(rbacuserrole.UserID(req.UserID), rbacuserrole.RoleID(req.RoleID)).SetGrantedBy(req.GrantedBy)
		if req.ExpiresAt == nil {
			update.ClearExpiresAt()
		} else {
			update.SetExpiresAt(*req.ExpiresAt)
		}
		_, err = update.Save(ctx)
		return err
	}
	create := client.RbacUserRole.Create().SetUserID(req.UserID).SetRoleID(req.RoleID).SetGrantedBy(req.GrantedBy)
	if req.ExpiresAt != nil {
		create.SetExpiresAt(*req.ExpiresAt)
	}
	if err := create.Exec(ctx); err != nil {
		if !gen.IsConstraintError(err) {
			return err
		}
		exists, lookupErr := client.RbacUserRole.Query().Where(rbacuserrole.UserID(req.UserID), rbacuserrole.RoleID(req.RoleID)).Exist(ctx)
		if lookupErr != nil || !exists {
			return err
		}
		update := client.RbacUserRole.Update().Where(rbacuserrole.UserID(req.UserID), rbacuserrole.RoleID(req.RoleID)).SetGrantedBy(req.GrantedBy)
		if req.ExpiresAt == nil {
			update.ClearExpiresAt()
		} else {
			update.SetExpiresAt(*req.ExpiresAt)
		}
		_, err = update.Save(ctx)
		return err
	}
	return nil
}

func (r *RbacRoleRepo) RevokeRole(ctx context.Context, req *contractrepository.RbacRoleRevokeReq) error {
	if req == nil || req.UserID == 0 || req.RoleID == 0 {
		return nil
	}
	_, err := r.getClient(ctx).RbacUserRole.Delete().Where(rbacuserrole.UserID(req.UserID), rbacuserrole.RoleID(req.RoleID)).Exec(ctx)
	return err
}

func (r *RbacRoleRepo) role(row *gen.RbacRole) *model.RbacRole {
	return &model.RbacRole{ID: row.ID, Realm: commonenum.LoginRealm(row.Realm), Name: row.Name, Description: row.Description, Enabled: row.Enabled, CreatedBy: row.CreatedBy, UpdatedBy: row.UpdatedBy, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}

func (r *RbacRoleRepo) roleQuery(ctx context.Context, req *contractrepository.RbacRoleReq) (*gen.RbacRoleQuery, error) {
	query := r.getClient(ctx).RbacRole.Query()
	if req == nil {
		return query, nil
	}
	query = query.Where(rbacrole.RealmEQ(rbacrole.Realm(req.Realm)))
	if req.ID != nil {
		query = query.Where(rbacrole.ID(*req.ID))
	}
	if req.IDs != nil {
		query = query.Where(rbacrole.IDIn(req.IDs...))
	}
	if req.Name != nil {
		query = query.Where(rbacrole.NameEqualFold(*req.Name))
	}
	if req.Enabled != nil {
		query = query.Where(rbacrole.EnabledEQ(*req.Enabled))
	}
	if req.UserID == nil {
		return query, nil
	}
	roleIDs, err := r.activeRoleIDsByUser(ctx, *req.UserID)
	if err != nil {
		return nil, err
	}
	if len(roleIDs) == 0 {
		return query.Where(rbacrole.ID(-1)), nil
	}
	return query.Where(rbacrole.IDIn(roleIDs...)), nil
}
