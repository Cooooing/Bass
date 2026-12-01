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

func (r *RbacAPIRepo) getClient(ctx context.Context) *gen.Client {
	if client, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return client
	}
	return r.db
}

func (r *RbacAPIRepo) ListAPIs(ctx context.Context, realm commonenum.LoginRealm) ([]*model.RbacAPI, error) {
	rows, err := r.getClient(ctx).RbacAPI.Query().Where(rbacapi.RealmEQ(rbacapi.Realm(realm))).Order(rbacapi.ByOperationCode()).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.RbacAPI, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.api(row))
	}
	return result, nil
}

func (r *RbacAPIRepo) PageAPIs(ctx context.Context, realm commonenum.LoginRealm, page *commonmodel.PageReq, keyword string, authorizationRequired *bool, active *bool) ([]*model.RbacAPI, *commonmodel.PageResp, error) {
	page = commonmodel.NormalizePage(page)
	query := r.getClient(ctx).RbacAPI.Query().Where(rbacapi.RealmEQ(rbacapi.Realm(realm)))
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		query = query.Where(rbacapi.Or(rbacapi.NameContainsFold(keyword), rbacapi.OperationCodeContainsFold(keyword)))
	}
	if authorizationRequired != nil {
		query = query.Where(rbacapi.AuthorizationRequiredEQ(*authorizationRequired))
	}
	if active != nil {
		query = query.Where(rbacapi.ActiveEQ(*active))
	}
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
		result = append(result, r.api(row))
	}
	return result, &commonmodel.PageResp{Page: page.Page, Size: page.Size, Total: int64(total)}, nil
}

func (r *RbacAPIRepo) GetAPIByOperation(ctx context.Context, realm commonenum.LoginRealm, operationCode string) (*model.RbacAPI, error) {
	row, err := r.getClient(ctx).RbacAPI.Query().Where(rbacapi.RealmEQ(rbacapi.Realm(realm)), rbacapi.OperationCode(operationCode)).Only(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.api(row), nil
}

func (r *RbacAPIRepo) GetAPIsByIDs(ctx context.Context, realm commonenum.LoginRealm, apiIDs []int64) ([]*model.RbacAPI, error) {
	if len(apiIDs) == 0 {
		return nil, nil
	}
	rows, err := r.getClient(ctx).RbacAPI.Query().Where(rbacapi.IDIn(apiIDs...), rbacapi.RealmEQ(rbacapi.Realm(realm))).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.RbacAPI, 0, len(rows))
	for _, row := range rows {
		result = append(result, r.api(row))
	}
	return result, nil
}

func (r *RbacAPIRepo) SyncAPIs(ctx context.Context, realm commonenum.LoginRealm, rows []*model.RbacAPI) error {
	client := r.getClient(ctx)
	operationCodes := make([]string, 0, len(rows))
	for _, item := range rows {
		operationCodes = append(operationCodes, item.OperationCode)
		existing, err := client.RbacAPI.Query().Where(rbacapi.RealmEQ(rbacapi.Realm(realm)), rbacapi.OperationCode(item.OperationCode)).Only(ctx)
		if gen.IsNotFound(err) {
			if err = client.RbacAPI.Create().SetRealm(rbacapi.Realm(realm)).SetOperationCode(item.OperationCode).SetName(item.Name).SetAuthorizationRequired(item.AuthorizationRequired).SetActive(true).Exec(ctx); err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		if err = client.RbacAPI.UpdateOneID(existing.ID).SetName(item.Name).SetAuthorizationRequired(item.AuthorizationRequired).SetActive(true).Exec(ctx); err != nil {
			return err
		}
	}
	update := client.RbacAPI.Update().Where(rbacapi.RealmEQ(rbacapi.Realm(realm)))
	if len(operationCodes) > 0 {
		update = update.Where(rbacapi.OperationCodeNotIn(operationCodes...))
	}
	_, err := update.SetActive(false).Save(ctx)
	return err
}

func (r *RbacAPIRepo) api(row *gen.RbacAPI) *model.RbacAPI {
	return &model.RbacAPI{ID: row.ID, Realm: commonenum.LoginRealm(row.Realm), OperationCode: row.OperationCode, Name: row.Name, AuthorizationRequired: row.AuthorizationRequired, Active: row.Active, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}
