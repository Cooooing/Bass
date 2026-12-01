package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"fmt"
	"time"

	contractrepository "platform/internal/biz/contract/repository"

	"platform/internal/biz/model"
	"platform/internal/data/gen"
	"platform/internal/data/gen/asset"
	"platform/internal/enum"

	utilent "common/pkg/util/ent"

	entsql "entgo.io/ent/dialect/sql"
)

var _ contractrepository.AssetRepo = (*AssetRepo)(nil)

type AssetRepo struct {
	db *gen.Client
}

func NewAssetRepo(db *gen.Client) contractrepository.AssetRepo {
	return &AssetRepo{db: db}
}

func (r *AssetRepo) client(ctx context.Context) *gen.Client {
	if client, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return client
	}
	return r.db
}

func (r *AssetRepo) CreateOrGet(ctx context.Context, row *model.Asset) (*model.Asset, error) {
	if row == nil || row.Hash == nil || *row.Hash == "" {
		return nil, fmt.Errorf("asset hash is required")
	}
	err := r.client(ctx).Asset.Create().
		SetProvider(asset.Provider(row.Provider)).
		SetBucket(row.Bucket).
		SetObjectKey(row.ObjectKey).
		SetHash(*row.Hash).
		SetNillableUploadBy(row.UploadByID).
		SetNillableProviderEtag(row.ProviderETag).
		SetMimeType(row.MimeType).
		SetSize(row.Size).
		SetStatus(asset.Status(row.Status)).
		OnConflict(entsql.ConflictColumns(asset.FieldHash)).
		Ignore().
		Exec(ctx)
	if err != nil {
		return nil, err
	}
	return r.Get(ctx, &contractrepository.AssetReq{Hash: row.Hash})
}

func (r *AssetRepo) Get(ctx context.Context, req *contractrepository.AssetReq) (*model.Asset, error) {
	entity, err := r.query(r.client(ctx).Asset.Query(), req).First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.assetModel(entity), nil
}

func (r *AssetRepo) List(ctx context.Context, req *contractrepository.AssetReq) ([]*model.Asset, error) {
	entities, err := r.query(r.client(ctx).Asset.Query(), req).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*model.Asset, 0, len(entities))
	for _, entity := range entities {
		result = append(result, r.assetModel(entity))
	}
	return result, nil
}

func (r *AssetRepo) Map(ctx context.Context, req *contractrepository.AssetReq) (map[int64]*model.Asset, error) {
	result := make(map[int64]*model.Asset)
	if req == nil || len(req.IDs) == 0 {
		return result, nil
	}
	entities, err := r.query(r.client(ctx).Asset.Query(), &contractrepository.AssetReq{IDs: req.IDs}).All(ctx)
	if err != nil {
		return nil, err
	}
	for _, entity := range entities {
		result[entity.ID] = r.assetModel(entity)
	}
	return result, nil
}

func (r *AssetRepo) Page(ctx context.Context, req *contractrepository.AssetReq, pageReq *commonmodel.PageReq) (*contractrepository.AssetPageResp, error) {
	page := commonmodel.NormalizePage(pageReq)
	query := r.query(r.client(ctx).Asset.Query(), req)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	entities, err := query.Limit(page.Limit()).Offset(page.Offset()).All(ctx)
	if err != nil {
		return nil, err
	}
	rows := make([]*model.Asset, 0, len(entities))
	for _, entity := range entities {
		rows = append(rows, r.assetModel(entity))
	}
	return &contractrepository.AssetPageResp{Rows: rows, Page: &commonmodel.PageResp{Total: int64(total), Page: page.Page, Size: page.Size}}, nil
}

func (r *AssetRepo) Count(ctx context.Context, req *contractrepository.AssetReq) (int, error) {
	return r.query(r.client(ctx).Asset.Query(), req).Count(ctx)
}

func (r *AssetRepo) Exist(ctx context.Context, req *contractrepository.AssetReq) (bool, error) {
	return r.query(r.client(ctx).Asset.Query(), req).Exist(ctx)
}

func (r *AssetRepo) query(query *gen.AssetQuery, req *contractrepository.AssetReq) *gen.AssetQuery {
	if req == nil {
		return query
	}
	if req.ID != nil {
		query = query.Where(asset.IDEQ(*req.ID))
	}
	if len(req.IDs) > 0 {
		query = query.Where(asset.IDIn(req.IDs...))
	}
	if req.Hash != nil {
		query = query.Where(asset.HashEQ(*req.Hash))
	}
	if len(req.Hashes) > 0 {
		query = query.Where(asset.HashIn(req.Hashes...))
	}
	return query
}

func (r *AssetRepo) Block(ctx context.Context, id int64, reason string, operatorID int64) error {
	now := time.Now().UTC()
	_, err := r.client(ctx).Asset.UpdateOneID(id).
		SetStatus(asset.Status(enum.AssetStatusBlocked)).
		SetBlockedReason(reason).
		SetBlockedAt(now).
		SetBlockedBy(operatorID).
		Save(ctx)
	return err
}

func (*AssetRepo) assetModel(entity *gen.Asset) *model.Asset {
	if entity == nil {
		return nil
	}
	return &model.Asset{
		ID:            entity.ID,
		Provider:      enum.AssetProvider(entity.Provider),
		Bucket:        entity.Bucket,
		ObjectKey:     entity.ObjectKey,
		Hash:          entity.Hash,
		UploadByID:    entity.UploadBy,
		ProviderETag:  entity.ProviderEtag,
		MimeType:      entity.MimeType,
		Size:          entity.Size,
		Status:        enum.AssetStatus(entity.Status),
		BlockedReason: entity.BlockedReason,
		BlockedAt:     entity.BlockedAt,
		BlockedBy:     entity.BlockedBy,
		CreatedAt:     entity.CreatedAt,
		UpdatedAt:     entity.UpdatedAt,
	}
}
