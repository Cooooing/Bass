package repository

import (
	commonmodel "common/pkg/model"
	cerrors "common/proto/gen/common/errors/v1"
	"context"

	contractrepository "content/internal/biz/contract/repository"

	"common/pkg/apperror"
	utilent "common/pkg/util/ent"

	"content/internal/biz/model"
	"content/internal/data/gen"
	tagent "content/internal/data/gen/tag"
	"content/internal/enum"

	"github.com/samber/lo"
)

var _ contractrepository.TagRepo = (*TagRepo)(nil)

type TagRepo struct {
	db *gen.Client
}

func NewTagRepo(
	db *gen.Client,
) contractrepository.TagRepo {
	return &TagRepo{
		db: db,
	}
}

func (r *TagRepo) getClient(ctx context.Context) *gen.Client {
	if tx, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return tx
	}
	return r.db
}

func (r *TagRepo) Save(ctx context.Context, tag *model.Tag) (*model.Tag, error) {
	save, err := r.getClient(ctx).Tag.Create().
		SetCode(tag.Code).
		SetName(tag.Name).
		SetNillableDescription(tag.Description).
		SetNillableDomainID(tag.DomainID).
		SetNillableIcon(tag.Icon).
		SetSort(tag.Sort).
		SetStatus(tagent.Status(tag.Status)).
		SetNillableCreatedBy(tag.CreatedBy).
		SetNillableUpdatedBy(tag.UpdatedBy).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return &model.Tag{
		ID:           save.ID,
		Code:         save.Code,
		Name:         save.Name,
		Description:  save.Description,
		DomainID:     save.DomainID,
		Icon:         save.Icon,
		Sort:         save.Sort,
		ArticleCount: save.ArticleCount,
		Status:       enum.TagStatus(save.Status),
		CreatedAt:    save.CreatedAt,
		UpdatedAt:    save.UpdatedAt,
		CreatedBy:    save.CreatedBy,
		UpdatedBy:    save.UpdatedBy,
	}, nil
}

func (r *TagRepo) Saves(ctx context.Context, tags []*model.Tag) ([]*model.Tag, error) {
	client := r.getClient(ctx)
	creates := make([]*gen.TagCreate, 0, len(tags))
	for i := range tags {
		creates = append(creates,
			client.Tag.Create().
				SetName(tags[i].Name).
				SetCode(tags[i].Code).
				SetNillableDescription(tags[i].Description).
				SetNillableDomainID(tags[i].DomainID).
				SetNillableIcon(tags[i].Icon).
				SetSort(tags[i].Sort).
				SetStatus(tagent.Status(tags[i].Status)).
				SetNillableCreatedBy(tags[i].CreatedBy).
				SetNillableUpdatedBy(tags[i].UpdatedBy),
		)
	}
	save, err := client.Tag.CreateBulk(creates...).Save(ctx)
	if err != nil {
		return nil, err
	}
	res := make([]*model.Tag, 0, len(save))
	for _, item := range save {
		res = append(res, &model.Tag{
			ID:           item.ID,
			Code:         item.Code,
			Name:         item.Name,
			Description:  item.Description,
			DomainID:     item.DomainID,
			Icon:         item.Icon,
			Sort:         item.Sort,
			ArticleCount: item.ArticleCount,
			Status:       enum.TagStatus(item.Status),
			CreatedAt:    item.CreatedAt,
			UpdatedAt:    item.UpdatedAt,
			CreatedBy:    item.CreatedBy,
			UpdatedBy:    item.UpdatedBy,
		})
	}
	return res, nil
}

func (r *TagRepo) Update(ctx context.Context, tag *model.Tag) (*model.Tag, error) {
	save, err := r.getClient(ctx).Tag.UpdateOneID(tag.ID).
		SetCode(tag.Code).
		SetName(tag.Name).
		SetNillableDescription(tag.Description).
		SetNillableDomainID(tag.DomainID).
		SetNillableIcon(tag.Icon).
		SetSort(tag.Sort).
		SetStatus(tagent.Status(tag.Status)).
		SetNillableUpdatedBy(tag.UpdatedBy).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return &model.Tag{
		ID:           save.ID,
		Code:         save.Code,
		Name:         save.Name,
		Description:  save.Description,
		DomainID:     save.DomainID,
		Icon:         save.Icon,
		Sort:         save.Sort,
		ArticleCount: save.ArticleCount,
		Status:       enum.TagStatus(save.Status),
		CreatedAt:    save.CreatedAt,
		UpdatedAt:    save.UpdatedAt,
		CreatedBy:    save.CreatedBy,
		UpdatedBy:    save.UpdatedBy,
	}, nil
}

func (r *TagRepo) Get(ctx context.Context, req *contractrepository.TagGetReq) (*model.Tag, error) {
	query := r.getClient(ctx).Tag.Query()
	query = r.getQuery(query, req)
	t, err := query.First(ctx)
	if gen.IsNotFound(err) {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_TAG_NOT_FOUND)
	}
	if err != nil {
		return nil, err
	}
	return &model.Tag{
		ID:           t.ID,
		Code:         t.Code,
		Name:         t.Name,
		Description:  t.Description,
		DomainID:     t.DomainID,
		Icon:         t.Icon,
		Sort:         t.Sort,
		ArticleCount: t.ArticleCount,
		Status:       enum.TagStatus(t.Status),
		CreatedAt:    t.CreatedAt,
		UpdatedAt:    t.UpdatedAt,
		CreatedBy:    t.CreatedBy,
		UpdatedBy:    t.UpdatedBy,
	}, nil
}

func (r *TagRepo) List(ctx context.Context, req *contractrepository.TagGetReq) ([]*model.Tag, error) {
	query := r.getClient(ctx).Tag.Query()
	query = r.getQuery(query, req)
	list, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	tags := make([]*model.Tag, 0, len(list))
	for _, item := range list {
		tags = append(tags, &model.Tag{
			ID:           item.ID,
			Code:         item.Code,
			Name:         item.Name,
			Description:  item.Description,
			DomainID:     item.DomainID,
			Icon:         item.Icon,
			Sort:         item.Sort,
			ArticleCount: item.ArticleCount,
			Status:       enum.TagStatus(item.Status),
			CreatedAt:    item.CreatedAt,
			UpdatedAt:    item.UpdatedAt,
			CreatedBy:    item.CreatedBy,
			UpdatedBy:    item.UpdatedBy,
		})
	}
	return tags, nil
}

func (r *TagRepo) Map(ctx context.Context, req *contractrepository.TagGetReq) (map[int64]*model.Tag, error) {
	listResp, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	return lo.SliceToMap(listResp, func(item *model.Tag) (int64, *model.Tag) {
		return item.ID, item
	}), nil
}

func (r *TagRepo) Count(ctx context.Context, req *contractrepository.TagGetReq) (int, error) {
	query := r.getClient(ctx).Tag.Query()
	query = r.getQuery(query, req)
	count, err := query.Count(ctx)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *TagRepo) Exist(ctx context.Context, req *contractrepository.TagGetReq) (bool, error) {
	count, err := r.Count(ctx, req)
	return count > 0, err
}

func (r *TagRepo) AddArticleCount(ctx context.Context, req *contractrepository.TagAddArticleCountReq) error {
	if len(req.TagIDs) == 0 || req.Delta == 0 {
		return nil
	}
	if err := r.getClient(ctx).Tag.Update().
		Where(tagent.IDIn(req.TagIDs...), tagent.DeletedAtIsNil()).
		AddArticleCount(req.Delta).
		Exec(ctx); err != nil {
		return err
	}
	return nil
}

func (r *TagRepo) Page(ctx context.Context, req *contractrepository.TagGetReq, pageReq *commonmodel.PageReq) (*contractrepository.TagPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.getClient(ctx).Tag.Query()
	query = r.getQuery(query, req)
	countQuery := query.Clone()
	count, err := countQuery.Count(ctx)
	if err != nil {
		return nil, err
	}
	list, err := query.Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}

	tags := make([]*model.Tag, 0, len(list))
	for _, item := range list {
		tags = append(tags, &model.Tag{
			ID:           item.ID,
			Code:         item.Code,
			Name:         item.Name,
			Description:  item.Description,
			DomainID:     item.DomainID,
			Icon:         item.Icon,
			Sort:         item.Sort,
			ArticleCount: item.ArticleCount,
			Status:       enum.TagStatus(item.Status),
			CreatedAt:    item.CreatedAt,
			UpdatedAt:    item.UpdatedAt,
			CreatedBy:    item.CreatedBy,
			UpdatedBy:    item.UpdatedBy,
		})
	}
	return &contractrepository.TagPageResp{
		Rows: tags,
		Page: &commonmodel.PageResp{
			Total: int64(count),
			Size:  page.Size,
			Page:  page.Page,
		},
	}, nil
}

func (r *TagRepo) getQuery(query *gen.TagQuery, req *contractrepository.TagGetReq) *gen.TagQuery {
	query = query.Where(tagent.DeletedAtIsNil())
	if req == nil {
		return query
	}
	if req.TagID != nil {
		query = query.Where(tagent.IDEQ(*req.TagID))
	}
	if len(req.TagIDs) > 0 {
		query = query.Where(tagent.IDIn(req.TagIDs...))
	}
	if req.UserID != nil {
		query = query.Where(tagent.CreatedBy(*req.UserID))
	}
	if req.Code != nil {
		query = query.Where(tagent.CodeContains(*req.Code))
	}
	if req.Name != nil {
		query = query.Where(tagent.NameContains(*req.Name))
	}
	if len(req.Names) > 0 {
		query = query.Where(tagent.NameIn(req.Names...))
	}
	if req.Description != nil {
		query = query.Where(tagent.DescriptionContains(*req.Description))
	}
	if req.Status != nil {
		query = query.Where(tagent.StatusEQ(tagent.Status(*req.Status)))
	}
	if req.DomainID != nil {
		query = query.Where(tagent.DomainIDEQ(*req.DomainID))
	}
	query = query.Order(gen.Asc(tagent.FieldSort), gen.Asc(tagent.FieldID))
	return query
}
