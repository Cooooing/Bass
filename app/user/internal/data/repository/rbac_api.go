package repository

import (
	"context"
	"strings"

	contractrepository "user/internal/biz/contract/repository"

	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"

	"user/internal/biz/model"
	"user/internal/data/gen"
	"user/internal/data/gen/rbacapi"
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
	return r.api(row), nil
}

func (r *RbacAPIRepo) List(ctx context.Context, req *contractrepository.RbacAPIReq) ([]*model.RbacAPI, error) {
	rows, err := r.apiQuery(ctx, req).Order(rbacapi.ByOperationCode()).All(ctx)
	if err != nil {
		return nil, err
	}
	return r.apis(rows), nil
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
	return r.apis(rows), &commonmodel.PageResp{Page: page.Page, Size: page.Size, Total: int64(total)}, nil
}

func (r *RbacAPIRepo) Count(ctx context.Context, req *contractrepository.RbacAPIReq) (int, error) {
	return r.apiQuery(ctx, req).Count(ctx)
}

func (r *RbacAPIRepo) Exist(ctx context.Context, req *contractrepository.RbacAPIReq) (bool, error) {
	return r.apiQuery(ctx, req).Exist(ctx)
}

func (r *RbacAPIRepo) Create(ctx context.Context, row *model.RbacAPI) (*model.RbacAPI, error) {
	saved, err := r.getClient(ctx).RbacAPI.Create().
		SetRealm(rbacapi.Realm(row.Realm)).
		SetOperationCode(row.OperationCode).
		SetName(row.Name).
		SetAuthorizationRequired(row.AuthorizationRequired).
		SetActive(row.Active).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.api(saved), nil
}

func (r *RbacAPIRepo) Update(ctx context.Context, row *model.RbacAPI) (*model.RbacAPI, error) {
	saved, err := r.getClient(ctx).RbacAPI.UpdateOneID(row.ID).
		SetRealm(rbacapi.Realm(row.Realm)).
		SetOperationCode(row.OperationCode).
		SetName(row.Name).
		SetAuthorizationRequired(row.AuthorizationRequired).
		SetActive(row.Active).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.api(saved), nil
}

func (r *RbacAPIRepo) DeleteByIDs(ctx context.Context, req *contractrepository.RbacAPIDeleteByIDsReq) error {
	if req == nil || len(req.IDs) == 0 {
		return nil
	}
	client := r.getClient(ctx)
	if err := client.RbacAPI.Update().Where(rbacapi.IDIn(req.IDs...), rbacapi.RealmEQ(rbacapi.Realm(req.Realm))).ClearPermissions().Exec(ctx); err != nil {
		return err
	}
	_, err := client.RbacAPI.Delete().Where(rbacapi.IDIn(req.IDs...), rbacapi.RealmEQ(rbacapi.Realm(req.Realm))).Exec(ctx)
	return err
}

func (r *RbacAPIRepo) SyncAPIs(ctx context.Context, req *contractrepository.RbacAPISyncReq) error {
	if req == nil {
		return nil
	}
	client := r.getClient(ctx)
	operationCodes := make([]string, 0, len(req.Rows))
	for _, item := range req.Rows {
		operationCodes = append(operationCodes, item.OperationCode)
		existing, err := r.Get(ctx, &contractrepository.RbacAPIReq{Realm: req.Realm, OperationCode: &item.OperationCode})
		if err != nil {
			return err
		}
		item.Realm = req.Realm
		item.Active = true
		if existing == nil {
			if _, err = r.Create(ctx, item); err != nil {
				return err
			}
			continue
		}
		item.ID = existing.ID
		if _, err = r.Update(ctx, item); err != nil {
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
	if len(req.IDs) > 0 {
		query = query.Where(rbacapi.IDIn(req.IDs...))
	}
	if req.OperationCode != nil {
		query = query.Where(rbacapi.OperationCode(*req.OperationCode))
	}
	if req.Keyword != nil && strings.TrimSpace(*req.Keyword) != "" {
		keyword := strings.TrimSpace(*req.Keyword)
		query = query.Where(rbacapi.Or(rbacapi.NameContainsFold(keyword), rbacapi.OperationCodeContainsFold(keyword)))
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

func (r *RbacAPIRepo) api(row *gen.RbacAPI) *model.RbacAPI {
	return &model.RbacAPI{ID: row.ID, Realm: commonenum.LoginRealm(row.Realm), OperationCode: row.OperationCode, Name: row.Name, AuthorizationRequired: row.AuthorizationRequired, Active: row.Active, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}

func (r *RbacAPIRepo) apis(rows []*gen.RbacAPI) []*model.RbacAPI {
	result := make([]*model.RbacAPI, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.api(row))
	}
	return result
}
