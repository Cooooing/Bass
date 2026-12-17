package repository

import (
	"common/pkg/apperror"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	cerrors "common/proto/gen/common/errors/v1"
	"context"

	contractrepository "user/internal/biz/contract/repository"

	"user/internal/biz/model"
	"user/internal/config"
	"user/internal/data/gen"
	"user/internal/data/gen/account"
	"user/internal/enum"
)

var _ contractrepository.AccountRepo = (*AccountRepo)(nil)

type AccountRepo struct {
	conf *config.Bootstrap
	db   *gen.Client
}

func NewAccountRepo(
	conf *config.Bootstrap,
	db *gen.Client,
) contractrepository.AccountRepo {
	return &AccountRepo{
		conf: conf,
		db:   db,
	}
}

func (r *AccountRepo) getClient(ctx context.Context) *gen.Client {
	if c, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return c
	}
	return r.db
}

func (r *AccountRepo) Create(ctx context.Context, account *model.Account) (*model.Account, error) {
	return r.create(ctx, account)
}

func (r *AccountRepo) Update(ctx context.Context, account *model.Account) (*model.Account, error) {
	return r.update(ctx, account)
}

func (r *AccountRepo) UpdateProfile(ctx context.Context, profile *model.AccountProfileUpdate) (*model.Account, error) {
	return r.updateProfile(ctx, profile)
}

func (r *AccountRepo) UpdateName(ctx context.Context, userID int64, name string) error {
	_, err := r.getClient(ctx).Account.UpdateOneID(userID).
		SetName(name).
		Save(ctx)
	if gen.IsNotFound(err) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NOT_FOUND)
	}
	return err
}

func (r *AccountRepo) UpdatePassword(ctx context.Context, userID int64, passwordHash string) error {
	_, err := r.getClient(ctx).Account.UpdateOneID(userID).
		SetPassword(passwordHash).
		Save(ctx)
	if gen.IsNotFound(err) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NOT_FOUND)
	}
	return err
}

func (r *AccountRepo) UpdateEmail(ctx context.Context, userID int64, email string) error {
	_, err := r.getClient(ctx).Account.UpdateOneID(userID).
		SetEmail(email).
		Save(ctx)
	if gen.IsNotFound(err) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NOT_FOUND)
	}
	return err
}

func (r *AccountRepo) UpdatePhone(ctx context.Context, userID int64, phone string) error {
	_, err := r.getClient(ctx).Account.UpdateOneID(userID).
		SetPhone(phone).
		Save(ctx)
	if gen.IsNotFound(err) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NOT_FOUND)
	}
	return err
}
func (r *AccountRepo) AddStat(ctx context.Context, req *contractrepository.AccountAddStatReq) (*model.Account, error) {
	return r.addStat(ctx, req.UserID, req.StatType, req.Num)
}

func (r *AccountRepo) UpdateStatus(ctx context.Context, userID int64, status enum.AccountStatus) (*model.Account, error) {
	return r.updateStatus(ctx, userID, status)
}

func (r *AccountRepo) UnbanBanned(ctx context.Context, userIDs []int64) error {
	return r.unbanBanned(ctx, userIDs)
}

func (r *AccountRepo) ExistsByAccount(ctx context.Context, account string) (bool, error) {
	return r.existsByAccount(ctx, account)
}

func (r *AccountRepo) Get(ctx context.Context, req *contractrepository.AccountGetReq) (*model.Account, error) {
	return r.get(ctx, req)
}

func (r *AccountRepo) List(ctx context.Context, req *contractrepository.AccountGetReq) ([]*model.Account, error) {
	return r.list(ctx, req)
}

func (r *AccountRepo) Map(ctx context.Context, req *contractrepository.AccountGetReq) (map[int64]*model.Account, error) {
	return r.mapRows(ctx, req)
}

func (r *AccountRepo) Count(ctx context.Context, req *contractrepository.AccountGetReq) (int, error) {
	return r.count(ctx, req)
}

func (r *AccountRepo) Page(ctx context.Context, req *contractrepository.AccountGetReq, page *commonmodel.PageReq) (*contractrepository.AccountPageResp, error) {
	rows, pageResp, err := r.page(ctx, page, req)
	if err != nil {
		return nil, err
	}
	resp := commonmodel.PageResp{}
	if pageResp != nil {
		resp = commonmodel.PageResp{
			Total: pageResp.Total,
			Page:  pageResp.Page,
			Size:  pageResp.Size,
		}
	}
	return &contractrepository.AccountPageResp{
		Rows: rows,
		Page: resp,
	}, nil
}

func (r *AccountRepo) Exist(ctx context.Context, req *contractrepository.AccountGetReq) (bool, error) {
	return r.getQuery(r.getClient(ctx).Account.Query(), req).Exist(ctx)
}

func (r *AccountRepo) create(ctx context.Context, u *model.Account) (*model.Account, error) {
	tx := r.getClient(ctx)
	created, err := tx.Account.Create().
		SetName(u.Name).
		SetPassword(u.Password).
		SetNillableEmail(u.Email).
		SetNillablePhone(u.Phone).
		SetNillableNickname(u.Nickname).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return &model.Account{
		ID:                created.ID,
		Name:              created.Name,
		Nickname:          created.Nickname,
		Password:          created.Password,
		Email:             created.Email,
		Phone:             created.Phone,
		URL:               created.URL,
		AvatarAssetID:     created.AvatarAssetID,
		BackgroundAssetID: created.BackgroundAssetID,
		Introduction:      created.Introduction,
		Mbti:              created.Mbti,
		Status:            new(enum.AccountStatus(created.Status)),
		FollowCount:       new(created.FollowCount),
		FollowerCount:     new(created.FollowerCount),
		CreatedAt:         created.CreatedAt,
		UpdatedAt:         created.UpdatedAt,
	}, nil
}

func (r *AccountRepo) update(ctx context.Context, u *model.Account) (*model.Account, error) {
	tx := r.getClient(ctx)
	updated, err := tx.Account.UpdateOneID(u.ID).
		SetNillableAvatarAssetID(u.AvatarAssetID).
		SetNillableNickname(u.Nickname).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return &model.Account{
		ID:                updated.ID,
		Name:              updated.Name,
		Nickname:          updated.Nickname,
		Password:          updated.Password,
		Email:             updated.Email,
		Phone:             updated.Phone,
		URL:               updated.URL,
		AvatarAssetID:     updated.AvatarAssetID,
		BackgroundAssetID: updated.BackgroundAssetID,
		Introduction:      updated.Introduction,
		Mbti:              updated.Mbti,
		Status:            new(enum.AccountStatus(updated.Status)),
		FollowCount:       new(updated.FollowCount),
		FollowerCount:     new(updated.FollowerCount),
		CreatedAt:         updated.CreatedAt,
		UpdatedAt:         updated.UpdatedAt,
	}, nil
}

func (r *AccountRepo) updateProfile(ctx context.Context, req *model.AccountProfileUpdate) (*model.Account, error) {
	if req.AvatarAssetID == nil && req.BackgroundAssetID == nil && req.Nickname == nil && req.URL == nil && req.Introduction == nil && req.Mbti == nil && !req.ClearMBTI {
		return r.get(ctx, &contractrepository.AccountGetReq{
			UserID: &req.UserID,
		})
	}

	tx := r.getClient(ctx)
	update := tx.Account.UpdateOneID(req.UserID)
	if req.AvatarAssetID != nil {
		if *req.AvatarAssetID == 0 {
			update.ClearAvatarAssetID()
		} else {
			update.SetAvatarAssetID(*req.AvatarAssetID)
		}
	}
	if req.BackgroundAssetID != nil {
		if *req.BackgroundAssetID == 0 {
			update.ClearBackgroundAssetID()
		} else {
			update.SetBackgroundAssetID(*req.BackgroundAssetID)
		}
	}
	if req.Nickname != nil {
		if *req.Nickname == "" {
			update.ClearNickname()
		} else {
			update.SetNickname(*req.Nickname)
		}
	}
	if req.URL != nil {
		if *req.URL == "" {
			update.ClearURL()
		} else {
			update.SetURL(*req.URL)
		}
	}
	if req.Introduction != nil {
		if *req.Introduction == "" {
			update.ClearIntroduction()
		} else {
			update.SetIntroduction(*req.Introduction)
		}
	}
	if req.ClearMBTI {
		update.ClearMbti()
	} else if req.Mbti != nil {
		update.SetMbti(*req.Mbti)
	}

	updated, err := update.Save(ctx)
	if err != nil {
		return nil, err
	}
	return &model.Account{
		ID:                updated.ID,
		Name:              updated.Name,
		Nickname:          updated.Nickname,
		Password:          updated.Password,
		Email:             updated.Email,
		Phone:             updated.Phone,
		URL:               updated.URL,
		AvatarAssetID:     updated.AvatarAssetID,
		BackgroundAssetID: updated.BackgroundAssetID,
		Introduction:      updated.Introduction,
		Mbti:              updated.Mbti,
		Status:            new(enum.AccountStatus(updated.Status)),
		FollowCount:       new(updated.FollowCount),
		FollowerCount:     new(updated.FollowerCount),
		CreatedAt:         updated.CreatedAt,
		UpdatedAt:         updated.UpdatedAt,
	}, nil
}

func (r *AccountRepo) addStat(ctx context.Context, userID int64, statType enum.AccountStatType, num int32) (*model.Account, error) {
	_ = enum.AccountStatTypeMap.MustToProto(statType)

	tx := r.getClient(ctx)
	updateOne := tx.Account.UpdateOneID(userID)
	switch statType {
	case enum.AccountStatTypeFollow:
		updateOne.AddFollowCount(num)
	case enum.AccountStatTypeFollower:
		updateOne.AddFollowerCount(num)
	}
	saved, err := updateOne.Save(ctx)
	if err != nil {
		return nil, err
	}
	return &model.Account{
		ID:                saved.ID,
		Name:              saved.Name,
		Nickname:          saved.Nickname,
		Password:          saved.Password,
		Email:             saved.Email,
		Phone:             saved.Phone,
		URL:               saved.URL,
		AvatarAssetID:     saved.AvatarAssetID,
		BackgroundAssetID: saved.BackgroundAssetID,
		Introduction:      saved.Introduction,
		Mbti:              saved.Mbti,
		Status:            new(enum.AccountStatus(saved.Status)),
		FollowCount:       new(saved.FollowCount),
		FollowerCount:     new(saved.FollowerCount),
		CreatedAt:         saved.CreatedAt,
		UpdatedAt:         saved.UpdatedAt,
	}, nil
}

func (r *AccountRepo) updateStatus(ctx context.Context, userID int64, status enum.AccountStatus) (*model.Account, error) {
	saved, err := r.getClient(ctx).Account.UpdateOneID(userID).
		SetStatus(account.Status(status)).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return &model.Account{
		ID:                saved.ID,
		Name:              saved.Name,
		Nickname:          saved.Nickname,
		Password:          saved.Password,
		Email:             saved.Email,
		Phone:             saved.Phone,
		URL:               saved.URL,
		AvatarAssetID:     saved.AvatarAssetID,
		BackgroundAssetID: saved.BackgroundAssetID,
		Introduction:      saved.Introduction,
		Mbti:              saved.Mbti,
		Status:            new(enum.AccountStatus(saved.Status)),
		FollowCount:       new(saved.FollowCount),
		FollowerCount:     new(saved.FollowerCount),
		CreatedAt:         saved.CreatedAt,
		UpdatedAt:         saved.UpdatedAt,
	}, nil
}

func (r *AccountRepo) unbanBanned(ctx context.Context, userIDs []int64) error {
	_, err := r.getClient(ctx).Account.Update().
		Where(
			account.IDIn(userIDs...),
			account.StatusEQ(account.Status(enum.AccountStatusBanned)),
		).
		SetStatus(account.Status(enum.AccountStatusNormal)).
		Save(ctx)
	return err
}

func (r *AccountRepo) existsByAccount(ctx context.Context, accountValue string) (bool, error) {
	tx := r.getClient(ctx)
	return tx.Account.Query().
		Where(account.Or(
			account.NameEQ(accountValue),
			account.And(account.EmailEQ(accountValue), account.StatusNEQ(account.Status(enum.AccountStatusCancelled))),
			account.And(account.PhoneEQ(accountValue), account.StatusNEQ(account.Status(enum.AccountStatusCancelled))),
		)).
		Exist(ctx)
}

func (r *AccountRepo) get(ctx context.Context, req *contractrepository.AccountGetReq) (*model.Account, error) {
	tx := r.getClient(ctx)
	query := tx.Account.Query()
	query = r.getQuery(query, req)
	u, err := query.First(ctx)
	if gen.IsNotFound(err) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NOT_FOUND)
	}
	if err != nil {
		return nil, err
	}
	return &model.Account{
		ID:                u.ID,
		Name:              u.Name,
		Nickname:          u.Nickname,
		Password:          u.Password,
		Email:             u.Email,
		Phone:             u.Phone,
		URL:               u.URL,
		AvatarAssetID:     u.AvatarAssetID,
		BackgroundAssetID: u.BackgroundAssetID,
		Introduction:      u.Introduction,
		Mbti:              u.Mbti,
		Status:            new(enum.AccountStatus(u.Status)),
		FollowCount:       new(u.FollowCount),
		FollowerCount:     new(u.FollowerCount),
		CreatedAt:         u.CreatedAt,
		UpdatedAt:         u.UpdatedAt,
	}, nil
}

func (r *AccountRepo) list(ctx context.Context, req *contractrepository.AccountGetReq) ([]*model.Account, error) {
	tx := r.getClient(ctx)
	query := tx.Account.Query()
	query = r.getQuery(query, req)
	list, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.Account, 0, len(list))
	for _, u := range list {
		result = append(result, &model.Account{
			ID:                u.ID,
			Name:              u.Name,
			Nickname:          u.Nickname,
			Password:          u.Password,
			Email:             u.Email,
			Phone:             u.Phone,
			URL:               u.URL,
			AvatarAssetID:     u.AvatarAssetID,
			BackgroundAssetID: u.BackgroundAssetID,
			Introduction:      u.Introduction,
			Mbti:              u.Mbti,
			Status:            new(enum.AccountStatus(u.Status)),
			FollowCount:       new(u.FollowCount),
			FollowerCount:     new(u.FollowerCount),
			CreatedAt:         u.CreatedAt,
			UpdatedAt:         u.UpdatedAt,
		})
	}
	return result, nil
}

func (r *AccountRepo) mapRows(ctx context.Context, req *contractrepository.AccountGetReq) (map[int64]*model.Account, error) {
	list, err := r.list(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.Account, len(list))
	for _, item := range list {
		result[item.ID] = item
	}
	return result, nil
}

func (r *AccountRepo) count(ctx context.Context, req *contractrepository.AccountGetReq) (int, error) {
	tx := r.getClient(ctx)
	query := tx.Account.Query()
	query = r.getQuery(query, req)
	return query.Count(ctx)
}

func (r *AccountRepo) page(ctx context.Context, page *commonmodel.PageReq, req *contractrepository.AccountGetReq) ([]*model.Account, *commonmodel.PageResp, error) {
	tx := r.getClient(ctx)
	page = commonmodel.NormalizePage(page)
	query := tx.Account.Query()
	query = r.getQuery(query, req)

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, nil, err
	}

	list, err := query.
		Order(account.ByID()).
		Limit(page.Limit()).
		Offset(page.Offset()).
		All(ctx)
	if err != nil {
		return nil, nil, err
	}

	result := make([]*model.Account, 0, len(list))
	for _, u := range list {
		result = append(result, &model.Account{
			ID:                u.ID,
			Name:              u.Name,
			Nickname:          u.Nickname,
			Password:          u.Password,
			Email:             u.Email,
			Phone:             u.Phone,
			URL:               u.URL,
			AvatarAssetID:     u.AvatarAssetID,
			BackgroundAssetID: u.BackgroundAssetID,
			Introduction:      u.Introduction,
			Mbti:              u.Mbti,
			Status:            new(enum.AccountStatus(u.Status)),
			FollowCount:       new(u.FollowCount),
			FollowerCount:     new(u.FollowerCount),
			CreatedAt:         u.CreatedAt,
			UpdatedAt:         u.UpdatedAt,
		})
	}
	return result, &commonmodel.PageResp{
		Total: int64(total),
		Page:  page.Page,
		Size:  page.Size,
	}, nil
}

func (r *AccountRepo) getQuery(query *gen.AccountQuery, req *contractrepository.AccountGetReq) *gen.AccountQuery {
	if req == nil {
		return query
	}
	if req.UserID != nil {
		query = query.Where(account.ID(*req.UserID))
	}
	if req.IDAfter != nil {
		query = query.Where(account.IDGT(*req.IDAfter))
	}
	if len(req.UserIDs) > 0 {
		query = query.Where(account.IDIn(req.UserIDs...))
	}
	if req.Name != nil {
		query = query.Where(account.NameContains(*req.Name))
	}
	if req.ExactName != nil {
		query = query.Where(account.NameEQ(*req.ExactName))
	}
	if len(req.Names) > 0 {
		query = query.Where(account.NameIn(req.Names...))
	}
	if req.Nickname != nil {
		query = query.Where(account.NicknameContains(*req.Nickname))
	}
	if len(req.Nicknames) > 0 {
		query = query.Where(account.NicknameIn(req.Nicknames...))
	}
	if req.Email != nil {
		query = query.Where(account.EmailContains(*req.Email))
	}
	if req.EmailConfigured != nil {
		if *req.EmailConfigured {
			query = query.Where(account.EmailNotNil(), account.EmailNEQ(""))
		} else {
			query = query.Where(account.Or(account.EmailIsNil(), account.EmailEQ("")))
		}
	}
	if len(req.Emails) > 0 {
		query = query.Where(account.EmailIn(req.Emails...))
	}
	if req.Phone != nil {
		query = query.Where(account.PhoneContains(*req.Phone))
	}
	if len(req.Phones) > 0 {
		query = query.Where(account.PhoneIn(req.Phones...))
	}
	if req.Account != nil {
		query = query.Where(account.Or(
			account.NameEQ(*req.Account),
			account.And(account.EmailEQ(*req.Account), account.StatusNEQ(account.Status(enum.AccountStatusCancelled))),
			account.And(account.PhoneEQ(*req.Account), account.StatusNEQ(account.Status(enum.AccountStatusCancelled))),
		))
	}
	if req.MentionQuery != nil {
		query = query.Where(account.Or(
			account.NameContains(*req.MentionQuery),
			account.NicknameContains(*req.MentionQuery),
		))
	}
	if req.Keyword != nil {
		query = query.Where(account.Or(
			account.NameContains(*req.Keyword),
			account.NicknameContains(*req.Keyword),
		))
	}
	if req.Status != nil {
		query = query.Where(account.StatusEQ(account.Status(*req.Status)))
	}
	if len(req.ExcludedUserIDs) > 0 {
		query = query.Where(account.IDNotIn(req.ExcludedUserIDs...))
	}
	return query
}
