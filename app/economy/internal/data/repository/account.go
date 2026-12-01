package repository

import (
	"common/pkg/apperror"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	cerrors "common/proto/gen/common/errors/v1"
	"context"

	contractrepository "economy/internal/biz/contract/repository"

	"economy/internal/biz/model"
	"economy/internal/data/gen"
	accountant "economy/internal/data/gen/account"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"
)

var _ contractrepository.AccountRepo = (*AccountRepo)(nil)

type AccountRepo struct {
	db *gen.Client
}

func NewAccountRepo(db *gen.Client) contractrepository.AccountRepo {
	return &AccountRepo{db: db}
}

func (r *AccountRepo) getClient(ctx context.Context) *gen.Client {
	if tx, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return tx
	}
	return r.db
}

func (r *AccountRepo) Ensure(ctx context.Context, userID int64) (*model.Account, error) {
	client := r.getClient(ctx)
	row, err := client.Account.Query().
		Where(accountant.UserIDEQ(userID), accountant.DeletedAtIsNil()).
		Only(ctx)
	if err == nil {
		return r.accountModel(row), nil
	}
	if !gen.IsNotFound(err) {
		return nil, err
	}
	row, err = client.Account.Create().SetUserID(userID).Save(ctx)
	if gen.IsConstraintError(err) {
		row, err = client.Account.Query().
			Where(accountant.UserIDEQ(userID), accountant.DeletedAtIsNil()).
			Only(ctx)
	}
	if err != nil {
		return nil, err
	}
	return r.accountModel(row), nil
}

func (r *AccountRepo) Save(ctx context.Context, account *model.Account) (*model.Account, error) {
	save, err := r.getClient(ctx).Account.Create().
		SetUserID(account.UserID).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.accountModel(save), nil
}

func (r *AccountRepo) UpdateBalance(ctx context.Context, req *contractrepository.AccountUpdateBalanceReq) (*model.Account, error) {
	update := r.getClient(ctx).Account.Update().Where(accountant.UserIDEQ(req.UserID), accountant.DeletedAtIsNil())
	if req.BalanceMin != nil {
		update = update.Where(accountant.BalanceGTE(*req.BalanceMin))
	}
	if req.FrozenMin != nil {
		update = update.Where(accountant.FrozenBalanceGTE(*req.FrozenMin))
	}
	if req.AvailableMin != nil {
		update = update.Where(func(selector *sql.Selector) {
			selector.Where(sql.P(func(builder *sql.Builder) {
				builder.Ident(selector.C(accountant.FieldBalance)).WriteString(" - ").
					Ident(selector.C(accountant.FieldFrozenBalance)).WriteString(" >= ").Arg(*req.AvailableMin)
			}))
		})
	}
	if req.BalanceDelta != 0 {
		update = update.AddBalance(req.BalanceDelta)
	}
	if req.FrozenDelta != 0 {
		update = update.AddFrozenBalance(req.FrozenDelta)
	}
	if req.IncomeDelta != 0 {
		update = update.AddTotalIncome(req.IncomeDelta)
	}
	if req.ExpenseDelta != 0 {
		update = update.AddTotalExpense(req.ExpenseDelta)
	}
	count, err := update.Save(ctx)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_ECONOMY_INSUFFICIENT_BALANCE)
	}
	return r.Get(ctx, &contractrepository.AccountGetReq{UserID: new(req.UserID)})
}

func (r *AccountRepo) Get(ctx context.Context, req *contractrepository.AccountGetReq) (*model.Account, error) {
	query := r.getClient(ctx).Account.Query()
	query = r.getQuery(query, req)
	row, err := query.First(ctx)
	if gen.IsNotFound(err) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_NOT_FOUND)
	}
	if err != nil {
		return nil, err
	}
	return r.accountModel(row), nil
}

func (*AccountRepo) accountModel(row *gen.Account) *model.Account {
	return &model.Account{ID: row.ID, UserID: row.UserID, Balance: row.Balance, FrozenBalance: row.FrozenBalance, TotalIncome: row.TotalIncome, TotalExpense: row.TotalExpense, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, DeletedAt: row.DeletedAt}
}

func (r *AccountRepo) List(ctx context.Context, req *contractrepository.AccountGetReq) ([]*model.Account, error) {
	query := r.getClient(ctx).Account.Query()
	query = r.getQuery(query, req)
	rows, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(rows, func(row *gen.Account, _ int) *model.Account {
		return &model.Account{
			ID:            row.ID,
			UserID:        row.UserID,
			Balance:       row.Balance,
			FrozenBalance: row.FrozenBalance,
			TotalIncome:   row.TotalIncome,
			TotalExpense:  row.TotalExpense,
			CreatedAt:     row.CreatedAt,
			UpdatedAt:     row.UpdatedAt,
			DeletedAt:     row.DeletedAt,
		}
	}), nil
}

func (r *AccountRepo) Map(ctx context.Context, req *contractrepository.AccountGetReq) (map[int64]*model.Account, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	return lo.SliceToMap(rows, func(row *model.Account) (int64, *model.Account) { return row.UserID, row }), nil
}

func (r *AccountRepo) Count(ctx context.Context, req *contractrepository.AccountGetReq) (int, error) {
	query := r.getClient(ctx).Account.Query()
	query = r.getQuery(query, req)
	return query.Count(ctx)
}

func (r *AccountRepo) Exist(ctx context.Context, req *contractrepository.AccountGetReq) (bool, error) {
	count, err := r.Count(ctx, req)
	return count > 0, err
}

func (r *AccountRepo) Page(ctx context.Context, req *contractrepository.AccountGetReq, pageReq *commonmodel.PageReq) (*contractrepository.AccountPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getClient(ctx).Account.Query()
	query = r.getQuery(query, req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := query.Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	return &contractrepository.AccountPageResp{
		Rows: lo.Map(rows, func(row *gen.Account, _ int) *model.Account {
			return &model.Account{
				ID:            row.ID,
				UserID:        row.UserID,
				Balance:       row.Balance,
				FrozenBalance: row.FrozenBalance,
				TotalIncome:   row.TotalIncome,
				TotalExpense:  row.TotalExpense,
				CreatedAt:     row.CreatedAt,
				UpdatedAt:     row.UpdatedAt,
				DeletedAt:     row.DeletedAt,
			}
		}),
		Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size},
	}, nil
}

func (r *AccountRepo) getQuery(query *gen.AccountQuery, req *contractrepository.AccountGetReq) *gen.AccountQuery {
	query = query.Where(accountant.DeletedAtIsNil())
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(accountant.IDEQ(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(accountant.IDIn(req.IDs...))
	}
	if req.UserID != nil {
		query = query.Where(accountant.UserIDEQ(*req.UserID))
	}
	if len(req.UserIDs) > 0 {
		query = query.Where(accountant.UserIDIn(req.UserIDs...))
	}
	return query
}
