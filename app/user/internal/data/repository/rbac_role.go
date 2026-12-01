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

func (r *RbacRoleRepo) GetRole(ctx context.Context, realm commonenum.LoginRealm, roleID int64) (*model.RbacRole, error) {
	row, err := r.getClient(ctx).RbacRole.Query().Where(rbacrole.ID(roleID), rbacrole.RealmEQ(rbacrole.Realm(realm))).Only(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.role(row), nil
}

func (r *RbacRoleRepo) GetRoleByName(ctx context.Context, realm commonenum.LoginRealm, name string) (*model.RbacRole, error) {
	row, err := r.getClient(ctx).RbacRole.Query().Where(rbacrole.RealmEQ(rbacrole.Realm(realm)), rbacrole.Name(name)).Only(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.role(row), nil
}

func (r *RbacRoleRepo) ListRoles(ctx context.Context, realm commonenum.LoginRealm) ([]*model.RbacRole, error) {
	rows, err := r.getClient(ctx).RbacRole.Query().Where(rbacrole.RealmEQ(rbacrole.Realm(realm))).Order(rbacrole.ByID()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.RbacRole, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.role(row))
	}
	return result, nil
}

func (r *RbacRoleRepo) PageRoles(ctx context.Context, realm commonenum.LoginRealm, page *commonmodel.PageReq, keyword string) ([]*model.RbacRole, *commonmodel.PageResp, error) {
	page = commonmodel.NormalizePage(page)
	query := r.getClient(ctx).RbacRole.Query().Where(rbacrole.RealmEQ(rbacrole.Realm(realm)))
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		query = query.Where(rbacrole.Or(rbacrole.NameContainsFold(keyword), rbacrole.DescriptionContainsFold(keyword)))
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
		result = append(result, r.role(row))
	}
	return result, &commonmodel.PageResp{Page: page.Page, Size: page.Size, Total: int64(total)}, nil
}

func (r *RbacRoleRepo) ListRolesByUser(ctx context.Context, realm commonenum.LoginRealm, userID int64) ([]*model.RbacRole, error) {
	links, err := r.getClient(ctx).RbacUserRole.Query().Where(
		rbacuserrole.UserID(userID),
		rbacuserrole.Or(rbacuserrole.ExpiresAtIsNil(), rbacuserrole.ExpiresAtGT(time.Now())),
	).All(ctx)
	if err != nil || len(links) == 0 {
		return nil, err
	}
	roleIDs := make([]int64, 0, len(links))
	for _, link := range links {
		roleIDs = append(roleIDs, link.RoleID)
	}
	rows, err := r.getClient(ctx).RbacRole.Query().Where(rbacrole.IDIn(roleIDs...), rbacrole.RealmEQ(rbacrole.Realm(realm))).Order(rbacrole.ByID()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.RbacRole, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.role(row))
	}
	return result, nil
}

func (r *RbacRoleRepo) PageRolesByUser(ctx context.Context, realm commonenum.LoginRealm, userID int64, page *commonmodel.PageReq) ([]*model.RbacRole, *commonmodel.PageResp, error) {
	page = commonmodel.NormalizePage(page)
	roleIDs, err := r.activeRoleIDsByUser(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	if len(roleIDs) == 0 {
		return []*model.RbacRole{}, &commonmodel.PageResp{Page: page.Page, Size: page.Size}, nil
	}
	query := r.getClient(ctx).RbacRole.Query().Where(rbacrole.IDIn(roleIDs...), rbacrole.RealmEQ(rbacrole.Realm(realm)))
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
		result = append(result, r.role(row))
	}
	return result, &commonmodel.PageResp{Page: page.Page, Size: page.Size, Total: int64(total)}, nil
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

func (r *RbacRoleRepo) ListUserIDsByRole(ctx context.Context, roleID int64) ([]int64, error) {
	links, err := r.getClient(ctx).RbacUserRole.Query().Where(
		rbacuserrole.RoleID(roleID),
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

func (r *RbacRoleRepo) SaveRole(ctx context.Context, row *model.RbacRole) (*model.RbacRole, error) {
	client := r.getClient(ctx)
	if row.ID != 0 {
		update := client.RbacRole.UpdateOneID(row.ID).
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

func (r *RbacRoleRepo) DeleteRole(ctx context.Context, realm commonenum.LoginRealm, roleID int64) error {
	client := r.getClient(ctx)
	if err := client.RbacRole.UpdateOneID(roleID).ClearPermissions().Exec(ctx); err != nil {
		return err
	}
	if _, err := client.RbacUserRole.Delete().Where(rbacuserrole.RoleID(roleID)).Exec(ctx); err != nil {
		return err
	}
	_, err := client.RbacRole.Delete().Where(rbacrole.ID(roleID), rbacrole.RealmEQ(rbacrole.Realm(realm))).Exec(ctx)
	return err
}

func (r *RbacRoleRepo) ListPermissionIDsByRole(ctx context.Context, roleIDs []int64) ([]int64, error) {
	if len(roleIDs) == 0 {
		return nil, nil
	}
	ids, err := r.getClient(ctx).RbacRole.Query().Where(rbacrole.IDIn(roleIDs...)).QueryPermissions().IDs(ctx)
	if err != nil {
		return nil, err
	}
	return ids, nil
}

func (r *RbacRoleRepo) ReplaceRolePermissions(ctx context.Context, roleID int64, permissionIDs []int64) error {
	client := r.getClient(ctx)
	return client.RbacRole.UpdateOneID(roleID).ClearPermissions().AddPermissionIDs(r.uniqueIDs(permissionIDs)...).Exec(ctx)
}

func (r *RbacRoleRepo) GrantRole(ctx context.Context, userID int64, roleID int64, grantedBy int64, expiresAt *time.Time) error {
	client := r.getClient(ctx)
	exists, err := client.RbacUserRole.Query().Where(rbacuserrole.UserID(userID), rbacuserrole.RoleID(roleID)).Exist(ctx)
	if err != nil {
		return err
	}
	if exists {
		update := client.RbacUserRole.Update().Where(rbacuserrole.UserID(userID), rbacuserrole.RoleID(roleID)).SetGrantedBy(grantedBy)
		if expiresAt == nil {
			update.ClearExpiresAt()
		} else {
			update.SetExpiresAt(*expiresAt)
		}
		_, err = update.Save(ctx)
		return err
	}
	create := client.RbacUserRole.Create().SetUserID(userID).SetRoleID(roleID).SetGrantedBy(grantedBy)
	if expiresAt != nil {
		create.SetExpiresAt(*expiresAt)
	}
	return create.Exec(ctx)
}

func (r *RbacRoleRepo) RevokeRole(ctx context.Context, userID int64, roleID int64) error {
	_, err := r.getClient(ctx).RbacUserRole.Delete().Where(rbacuserrole.UserID(userID), rbacuserrole.RoleID(roleID)).Exec(ctx)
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
