package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"fmt"

	contractrepository "im/internal/biz/contract/repository"

	utilent "common/pkg/util/ent"

	"im/internal/biz/model"
	"im/internal/data/gen"
	"im/internal/data/gen/emojigroup"
	"im/internal/data/gen/emojiitem"
)

// EmojiGroupRepo 将表情分组领域模型映射到 IM 数据库。
type EmojiGroupRepo struct{ db *gen.Client }

func NewEmojiGroupRepo(db *gen.Client) contractrepository.EmojiGroupRepo {
	return &EmojiGroupRepo{db: db}
}

func (r *EmojiGroupRepo) client(ctx context.Context) *gen.Client {
	if tx, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return tx
	}
	return r.db
}

func (r *EmojiGroupRepo) Get(ctx context.Context, req *contractrepository.EmojiGroupReq) (*model.EmojiGroup, error) {
	query := r.client(ctx).EmojiGroup.Query().Where(emojigroup.UserIDEQ(req.UserID))
	if req.GroupID != nil {
		query = query.Where(emojigroup.IDEQ(*req.GroupID))
	}
	if req.DefaultOnly {
		query = query.Where(emojigroup.NameEQ("默认分组"))
	}
	if req.Name != nil {
		query = query.Where(emojigroup.NameEQ(*req.Name))
	}
	row, err := query.First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.group(row), nil
}

func (r *EmojiGroupRepo) List(ctx context.Context, req *contractrepository.EmojiGroupReq) ([]*model.EmojiGroup, error) {
	query := r.client(ctx).EmojiGroup.Query().Where(emojigroup.UserIDEQ(req.UserID))
	if req.GroupID != nil {
		query = query.Where(emojigroup.IDEQ(*req.GroupID))
	}
	if len(req.GroupIDs) > 0 {
		query = query.Where(emojigroup.IDIn(req.GroupIDs...))
	}
	if req.Name != nil {
		query = query.Where(emojigroup.NameEQ(*req.Name))
	}
	if req.DefaultOnly {
		query = query.Where(emojigroup.NameEQ("默认分组"))
	}
	rows, err := query.Order(gen.Desc(emojigroup.FieldSort), gen.Desc(emojigroup.FieldCreatedAt)).All(ctx)
	if err != nil {
		return nil, err
	}
	groups := make([]*model.EmojiGroup, 0, len(rows))
	byID := make(map[int64]*model.EmojiGroup, len(rows))
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		group := r.group(row)
		groups = append(groups, group)
		byID[group.ID] = group
		ids = append(ids, group.ID)
	}
	if len(ids) == 0 {
		return groups, nil
	}
	itemQuery := r.client(ctx).EmojiItem.Query().Where(emojiitem.GroupIDIn(ids...))
	if req.Keyword != "" {
		itemQuery = itemQuery.Where(emojiitem.NameContainsFold(req.Keyword))
	}
	items, err := itemQuery.Order(gen.Desc(emojiitem.FieldSort), gen.Desc(emojiitem.FieldCreatedAt)).All(ctx)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if item.GroupID != nil {
			if group := byID[*item.GroupID]; group != nil {
				group.Items = append(group.Items, r.item(item))
			}
		}
	}
	if req.Keyword == "" {
		return groups, nil
	}
	matched := make([]*model.EmojiGroup, 0, len(groups))
	for _, group := range groups {
		if len(group.Items) > 0 {
			matched = append(matched, group)
		}
	}
	return matched, nil
}

func (r *EmojiGroupRepo) Map(ctx context.Context, req *contractrepository.EmojiGroupReq) (map[int64]*model.EmojiGroup, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.EmojiGroup, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *EmojiGroupRepo) Page(ctx context.Context, req *contractrepository.EmojiGroupReq, pageReq *commonmodel.PageReq) (*contractrepository.EmojiGroupPageResp, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	page := commonmodel.NormalizePage(pageReq)
	start := min(page.Offset(), len(rows))
	end := min(start+page.Limit(), len(rows))
	return &contractrepository.EmojiGroupPageResp{Rows: rows[start:end], Page: &commonmodel.PageResp{Total: int64(len(rows)), Page: page.Page, Size: page.Size}}, nil
}

func (r *EmojiGroupRepo) Count(ctx context.Context, req *contractrepository.EmojiGroupReq) (int, error) {
	rows, err := r.List(ctx, req)
	return len(rows), err
}

func (r *EmojiGroupRepo) Exist(ctx context.Context, req *contractrepository.EmojiGroupReq) (bool, error) {
	count, err := r.Count(ctx, req)
	return count > 0, err
}

func (r *EmojiGroupRepo) Create(ctx context.Context, group *model.EmojiGroup) (*model.EmojiGroup, error) {
	row, err := r.client(ctx).EmojiGroup.Create().SetUserID(group.UserID).SetName(group.Name).SetSort(group.Sort).Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.group(row), nil
}

func (r *EmojiGroupRepo) Rename(ctx context.Context, userID, groupID int64, name string) (*model.EmojiGroup, error) {
	row, err := r.client(ctx).EmojiGroup.Query().Where(emojigroup.IDEQ(groupID), emojigroup.UserIDEQ(userID)).Only(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row, err = r.client(ctx).EmojiGroup.UpdateOneID(row.ID).SetName(name).Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.group(row), nil
}

func (r *EmojiGroupRepo) Delete(ctx context.Context, userID, groupID int64) error {
	client := r.client(ctx)
	if _, err := client.EmojiItem.Delete().Where(emojiitem.GroupIDEQ(groupID), emojiitem.UserIDEQ(userID)).Exec(ctx); err != nil {
		return err
	}
	_, err := client.EmojiGroup.Delete().Where(emojigroup.IDEQ(groupID), emojigroup.UserIDEQ(userID)).Exec(ctx)
	return err
}

func (r *EmojiGroupRepo) CreateItem(ctx context.Context, item *model.EmojiItem) (*model.EmojiItem, error) {
	creator := r.client(ctx).EmojiItem.Create().SetUserID(item.UserID).SetAssetID(item.AssetID).SetSort(item.Sort)
	if item.GroupID != nil {
		creator.SetGroupID(*item.GroupID)
	}
	if item.Name != "" {
		creator.SetName(item.Name)
	}
	row, err := creator.Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.item(row), nil
}

func (r *EmojiGroupRepo) RenameItem(ctx context.Context, userID, itemID int64, name string) (*model.EmojiItem, error) {
	row, err := r.client(ctx).EmojiItem.Query().Where(emojiitem.IDEQ(itemID), emojiitem.UserIDEQ(userID)).Only(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row, err = r.client(ctx).EmojiItem.UpdateOneID(row.ID).SetName(name).Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.item(row), nil
}

func (r *EmojiGroupRepo) DeleteItem(ctx context.Context, userID, itemID int64) error {
	_, err := r.client(ctx).EmojiItem.Delete().Where(emojiitem.IDEQ(itemID), emojiitem.UserIDEQ(userID)).Exec(ctx)
	return err
}

func (r *EmojiGroupRepo) MoveItem(ctx context.Context, userID, itemID, groupID int64) (*model.EmojiItem, error) {
	client := r.client(ctx)
	group, err := client.EmojiGroup.Query().Where(emojigroup.IDEQ(groupID), emojigroup.UserIDEQ(userID)).Only(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	item, err := client.EmojiItem.Query().Where(emojiitem.IDEQ(itemID), emojiitem.UserIDEQ(userID)).Only(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if item.GroupID != nil && *item.GroupID == group.ID {
		return r.item(item), nil
	}
	item, err = client.EmojiItem.UpdateOneID(item.ID).SetGroupID(group.ID).SetSort(0).Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.item(item), nil
}

func (r *EmojiGroupRepo) ReorderGroups(ctx context.Context, userID int64, ids []int64) error {
	rows, err := r.client(ctx).EmojiGroup.Query().Where(emojigroup.UserIDEQ(userID), emojigroup.IDIn(ids...)).All(ctx)
	if err != nil {
		return err
	}
	total, err := r.client(ctx).EmojiGroup.Query().Where(emojigroup.UserIDEQ(userID)).Count(ctx)
	if err != nil {
		return err
	}
	if len(rows) != len(ids) || total != len(ids) {
		return fmt.Errorf("emoji groups do not belong to user")
	}
	for index, id := range ids {
		if err = r.client(ctx).EmojiGroup.UpdateOneID(id).SetSort(int64(len(ids) - index)).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (r *EmojiGroupRepo) ReorderItems(ctx context.Context, userID int64, groupID *int64, ids []int64) error {
	query := r.client(ctx).EmojiItem.Query().Where(emojiitem.UserIDEQ(userID), emojiitem.IDIn(ids...))
	allItemsQuery := r.client(ctx).EmojiItem.Query().Where(emojiitem.UserIDEQ(userID))
	if groupID == nil {
		query = query.Where(emojiitem.GroupIDIsNil())
		allItemsQuery = allItemsQuery.Where(emojiitem.GroupIDIsNil())
	} else {
		query = query.Where(emojiitem.GroupIDEQ(*groupID))
		allItemsQuery = allItemsQuery.Where(emojiitem.GroupIDEQ(*groupID))
	}
	rows, err := query.All(ctx)
	if err != nil {
		return err
	}
	total, err := allItemsQuery.Count(ctx)
	if err != nil {
		return err
	}
	if len(rows) != len(ids) || total != len(ids) {
		return fmt.Errorf("emoji items do not belong to group")
	}
	for index, id := range ids {
		if err = r.client(ctx).EmojiItem.UpdateOneID(id).SetSort(int64(len(ids) - index)).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (*EmojiGroupRepo) group(row *gen.EmojiGroup) *model.EmojiGroup {
	return &model.EmojiGroup{ID: row.ID, UserID: row.UserID, Name: row.Name, Sort: row.Sort, CreatedAt: row.CreatedAt, Items: make([]*model.EmojiItem, 0)}
}

func (*EmojiGroupRepo) item(row *gen.EmojiItem) *model.EmojiItem {
	return &model.EmojiItem{ID: row.ID, UserID: row.UserID, GroupID: row.GroupID, AssetID: row.AssetID, Name: row.Name, Sort: row.Sort}
}
