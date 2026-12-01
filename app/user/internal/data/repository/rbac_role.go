package repository

import (
	"context"
	"slices"
	"strings"
	"time"

	contractrepository "user/internal/biz/contract/repository"

	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"

	"user/internal/biz/model"
	"user/internal/data/gen"
	"user/internal/data/gen/rbacrole"
	"user/internal/data/gen/rbacuserrole"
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
	return r.roles(rows), nil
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
	return r.roles(rows), &commonmodel.PageResp{Page: page.Page, Size: page.Size, Total: int64(total)}, nil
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

func (r *RbacRoleRepo) Create(ctx context.Context, row *model.RbacRole) (*model.RbacRole, error) {
	client := r.getClient(ctx)
	create := client.RbacRole.Create().SetRealm(rbacrole.Realm(row.Realm)).SetName(row.Name).SetDescription(row.Description).SetEnabled(row.Enabled)
	if row.CreatedBy != nil {
		create.SetCreatedBy(*row.CreatedBy)
	}
	if row.UpdatedBy != nil {
		create.SetUpdatedBy(*row.UpdatedBy)
	}
	saved, err := create.Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.role(saved), nil
}

func (r *RbacRoleRepo) Update(ctx context.Context, row *model.RbacRole) (*model.RbacRole, error) {
	update := r.getClient(ctx).RbacRole.UpdateOneID(row.ID).
		SetRealm(rbacrole.Realm(row.Realm)).
		SetName(row.Name).
		SetDescription(row.Description).
		SetEnabled(row.Enabled)
	if row.UpdatedBy != nil {
		update.SetUpdatedBy(*row.UpdatedBy)
	}
	saved, err := update.Save(ctx)
	if err != nil {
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
	ids, err := r.getClient(ctx).RbacRole.Query().Where(rbacrole.IDIn(req.RoleIDs...)).QueryPermissions().IDs(ctx)
	if err != nil {
		return nil, err
	}
	return ids, nil
}

func (r *RbacRoleRepo) ReplaceRolePermissions(ctx context.Context, req *contractrepository.RbacRoleReplacePermissionsReq) error {
	if req == nil || req.RoleID == 0 {
		return nil
	}
	client := r.getClient(ctx)
	return client.RbacRole.UpdateOneID(req.RoleID).ClearPermissions().AddPermissionIDs(r.uniqueIDs(req.PermissionIDs)...).Exec(ctx)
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
	return create.Exec(ctx)
}

func (r *RbacRoleRepo) RevokeRole(ctx context.Context, req *contractrepository.RbacRoleRevokeReq) error {
	if req == nil || req.UserID == 0 || req.RoleID == 0 {
		return nil
	}
	_, err := r.getClient(ctx).RbacUserRole.Delete().Where(rbacuserrole.UserID(req.UserID), rbacuserrole.RoleID(req.RoleID)).Exec(ctx)
	return err
}

func (r *RbacRoleRepo) uniqueIDs(ids []int64) []int64 {
	if len(ids) == 0 {
		return nil
	}
	result := slices.Clone(ids)
	slices.Sort(result)
	return slices.Compact(result)
}

func (r *RbacRoleRepo) role(row *gen.RbacRole) *model.RbacRole {
	return &model.RbacRole{ID: row.ID, Realm: commonenum.LoginRealm(row.Realm), Name: row.Name, Description: row.Description, Enabled: row.Enabled, CreatedBy: row.CreatedBy, UpdatedBy: row.UpdatedBy, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}

func (r *RbacRoleRepo) roles(rows []*gen.RbacRole) []*model.RbacRole {
	result := make([]*model.RbacRole, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.role(row))
	}
	return result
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
	if len(req.IDs) > 0 {
		query = query.Where(rbacrole.IDIn(req.IDs...))
	}
	if req.Name != nil {
		query = query.Where(rbacrole.Name(*req.Name))
	}
	if req.Keyword != nil && strings.TrimSpace(*req.Keyword) != "" {
		query = query.Where(rbacrole.Or(rbacrole.NameContainsFold(strings.TrimSpace(*req.Keyword)), rbacrole.DescriptionContainsFold(strings.TrimSpace(*req.Keyword))))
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
