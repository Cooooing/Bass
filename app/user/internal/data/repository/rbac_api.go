package repository

import (
	"context"
	"fmt"
	"strings"

	contractrepository "user/internal/biz/contract/repository"

	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"

	entsql "entgo.io/ent/dialect/sql"

	"user/internal/biz/model"
	"user/internal/data/gen"
	"user/internal/data/gen/rbacapi"

	"github.com/samber/lo"
)

var _ contractrepository.RbacAPIRepo = (*RbacAPIRepo)(nil)

type RbacAPIRepo struct {
	db *gen.Client
}

func NewRbacAPIRepo(db *gen.Client) contractrepository.RbacAPIRepo {
	return &RbacAPIRepo{db: db}
}

func (r *RbacAPIRepo) Get(ctx context.Context, req *contractrepository.RbacAPIReq) (*model.RbacAPI, error) {
	row, err := r.apiQuery(ctx, req).Only(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &model.RbacAPI{ID: row.ID, Realm: commonenum.LoginRealm(row.Realm), OperationCode: row.OperationCode, Name: row.Name, AuthorizationRequired: row.AuthorizationRequired, Active: row.Active, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}, nil
}

func (r *RbacAPIRepo) List(ctx context.Context, req *contractrepository.RbacAPIReq) ([]*model.RbacAPI, error) {
	query := r.apiQuery(ctx, req)
	var rows []*gen.RbacAPI
	var err error
	if req != nil && req.ForUpdate {
		rows, err = query.Modify(func(selector *entsql.Selector) { selector.ForUpdate() }).Order(rbacapi.ByOperationCode()).All(ctx)
	} else {
		rows, err = query.Order(rbacapi.ByOperationCode()).All(ctx)
	}
	if err != nil {
		return nil, err
	}
	result := make([]*model.RbacAPI, 0, len(rows))
	for _, row := range rows {
		result = append(result, &model.RbacAPI{ID: row.ID, Realm: commonenum.LoginRealm(row.Realm), OperationCode: row.OperationCode, Name: row.Name, AuthorizationRequired: row.AuthorizationRequired, Active: row.Active, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt})
	}
	return result, nil
}

func (r *RbacAPIRepo) Map(ctx context.Context, req *contractrepository.RbacAPIReq) (map[int64]*model.RbacAPI, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.RbacAPI, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *RbacAPIRepo) Page(ctx context.Context, req *contractrepository.RbacAPIReq, page *commonmodel.PageReq) ([]*model.RbacAPI, *commonmodel.PageResp, error) {
	page = commonmodel.NormalizePage(page)
	query := r.apiQuery(ctx, req)
	total, err := query.Count(ctx)
	if err != nil {
		return nil, nil, err
	}
	rows, err := query.Order(rbacapi.ByOperationCode()).Offset(page.Offset()).Limit(page.Limit()).All(ctx)
	if err != nil {
		return nil, nil, err
	}
	result := make([]*model.RbacAPI, 0, len(rows))
	for _, row := range rows {
		result = append(result, &model.RbacAPI{ID: row.ID, Realm: commonenum.LoginRealm(row.Realm), OperationCode: row.OperationCode, Name: row.Name, AuthorizationRequired: row.AuthorizationRequired, Active: row.Active, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt})
	}
	return result, &commonmodel.PageResp{Page: page.Page, Size: page.Size, Total: int64(total)}, nil
}

func (r *RbacAPIRepo) Count(ctx context.Context, req *contractrepository.RbacAPIReq) (int, error) {
	return r.apiQuery(ctx, req).Count(ctx)
}

func (r *RbacAPIRepo) Exist(ctx context.Context, req *contractrepository.RbacAPIReq) (bool, error) {
	return r.apiQuery(ctx, req).Exist(ctx)
}

func (r *RbacAPIRepo) DeleteByIDs(ctx context.Context, req *contractrepository.RbacAPIDeleteByIDsReq) error {
	if req == nil || len(req.IDs) == 0 {
		return nil
	}
	client := r.getClient(ctx)
	if err := client.RbacAPI.Update().Where(rbacapi.IDIn(req.IDs...), rbacapi.RealmEQ(rbacapi.Realm(req.Realm)), rbacapi.ActiveEQ(false)).ClearPermissions().Exec(ctx); err != nil {
		return err
	}
	deleted, err := client.RbacAPI.Delete().Where(rbacapi.IDIn(req.IDs...), rbacapi.RealmEQ(rbacapi.Realm(req.Realm)), rbacapi.ActiveEQ(false)).Exec(ctx)
	if err != nil {
		return err
	}
	if deleted != len(req.IDs) {
		return fmt.Errorf("delete inactive API rows: expected %d, deleted %d", len(req.IDs), deleted)
	}
	return nil
}

func (r *RbacAPIRepo) SyncAPIs(ctx context.Context, req *contractrepository.RbacAPISyncReq) error {
	if req == nil {
		return nil
	}
	client := r.getClient(ctx)
	operationCodes := make([]string, 0, len(req.Rows))
	for _, item := range req.Rows {
		operationCodes = append(operationCodes, item.OperationCode)
	}
	operationCodes = lo.Uniq(operationCodes)
	for _, item := range req.Rows {
		if err := client.RbacAPI.Create().
			SetRealm(rbacapi.Realm(req.Realm)).
			SetOperationCode(item.OperationCode).
			SetName(item.Name).
			SetAuthorizationRequired(item.AuthorizationRequired).
			SetActive(true).
			OnConflict(entsql.ConflictColumns(rbacapi.FieldRealm, rbacapi.FieldOperationCode)).
			Update(func(update *gen.RbacAPIUpsert) {
				update.UpdateName()
				update.UpdateAuthorizationRequired()
				update.UpdateActive()
				update.UpdateUpdatedAt()
			}).
			Exec(ctx); err != nil {
			return err
		}
	}
	update := client.RbacAPI.Update().Where(rbacapi.RealmEQ(rbacapi.Realm(req.Realm)))
	if len(operationCodes) > 0 {
		update = update.Where(rbacapi.OperationCodeNotIn(operationCodes...))
	}
	_, err := update.SetActive(false).Save(ctx)
	return err
}

func (r *RbacAPIRepo) apiQuery(ctx context.Context, req *contractrepository.RbacAPIReq) *gen.RbacAPIQuery {
	query := r.getClient(ctx).RbacAPI.Query()
	if req == nil {
		return query
	}
	query = query.Where(rbacapi.RealmEQ(rbacapi.Realm(req.Realm)))
	if req.ID != nil {
		query = query.Where(rbacapi.ID(*req.ID))
	}
	if req.IDs != nil {
		query = query.Where(rbacapi.IDIn(req.IDs...))
	}
	if req.OperationCodes != nil {
		query = query.Where(rbacapi.OperationCodeIn(req.OperationCodes...))
	}
	if req.OperationCode != nil {
		query = query.Where(rbacapi.OperationCode(*req.OperationCode))
	}
	if req.Name != nil {
		query = query.Where(rbacapi.NameContainsFold(strings.TrimSpace(*req.Name)))
	}
	if req.AuthorizationRequired != nil {
		query = query.Where(rbacapi.AuthorizationRequiredEQ(*req.AuthorizationRequired))
	}
	if req.Active != nil {
		query = query.Where(rbacapi.ActiveEQ(*req.Active))
	}
	return query
}

func (r *RbacAPIRepo) getClient(ctx context.Context) *gen.Client {
	if client, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return client
	}
	return r.db
}
