package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"sync"
	"time"

	contractrepository "game_idle/internal/biz/contract/repository"

	"game_idle/internal/biz/model"
	"game_idle/internal/data/gen"
	characterent "game_idle/internal/data/gen/character"
	"game_idle/internal/enum"
)

var _ contractrepository.CharacterRepo = (*CharacterRepo)(nil)

type CharacterRepo struct {
	db         *gen.Client
	mutex      sync.RWMutex
	characters map[int64]*model.Character
}

func NewCharacterRepo(db *gen.Client) contractrepository.CharacterRepo {
	return &CharacterRepo{
		db:         db,
		characters: make(map[int64]*model.Character),
	}
}

func (r *CharacterRepo) Save(ctx context.Context, character *model.Character) (*model.Character, error) {
	status := character.Status
	if status == "" {
		status = enum.CharacterStatusActive
	}
	row, err := r.db.Character.Create().
		SetUserID(character.UserID).
		SetSlot(character.Slot).
		SetName(character.Name).
		SetNameKey(character.NameKey).
		SetActionQueueCapacity(character.ActionQueueCapacity).
		SetMaxOfflineSeconds(int64(character.MaxOfflineDuration / time.Second)).
		SetStatus(characterent.Status(status)).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	character = &model.Character{
		ID:                  row.ID,
		UserID:              row.UserID,
		Slot:                row.Slot,
		Name:                row.Name,
		NameKey:             row.NameKey,
		ActionQueueCapacity: row.ActionQueueCapacity,
		MaxOfflineDuration:  time.Duration(row.MaxOfflineSeconds) * time.Second,
		Status:              enum.CharacterStatus(row.Status),
		CreatedAt:           row.CreatedAt,
		UpdatedAt:           row.UpdatedAt,
		LastOfflineAt:       row.LastOfflineAt,
		DeletedAt:           row.DeletedAt,
	}
	r.mutex.Lock()
	cachedCharacter := *character
	r.characters[character.ID] = &cachedCharacter
	r.mutex.Unlock()
	return character, nil
}

func (r *CharacterRepo) Get(ctx context.Context, req *contractrepository.CharacterGetReq) (*model.Character, error) {
	if req == nil || req.CharacterID == nil {
		return nil, nil
	}
	characterID := *req.CharacterID
	r.mutex.RLock()
	if cachedCharacter := r.characters[characterID]; cachedCharacter != nil {
		character := *cachedCharacter
		r.mutex.RUnlock()
		return &character, nil
	}
	r.mutex.RUnlock()
	row, err := r.db.Character.Query().
		Where(characterent.IDEQ(characterID), characterent.DeletedAtIsNil()).
		First(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	character := &model.Character{
		ID:                  row.ID,
		UserID:              row.UserID,
		Slot:                row.Slot,
		Name:                row.Name,
		NameKey:             row.NameKey,
		ActionQueueCapacity: row.ActionQueueCapacity,
		MaxOfflineDuration:  time.Duration(row.MaxOfflineSeconds) * time.Second,
		Status:              enum.CharacterStatus(row.Status),
		CreatedAt:           row.CreatedAt,
		UpdatedAt:           row.UpdatedAt,
		LastOfflineAt:       row.LastOfflineAt,
		DeletedAt:           row.DeletedAt,
	}
	r.mutex.Lock()
	cachedCharacter := *character
	r.characters[character.ID] = &cachedCharacter
	r.mutex.Unlock()
	return character, nil
}

func (r *CharacterRepo) GetName(ctx context.Context, characterID int64) (string, error) {
	r.mutex.RLock()
	character := r.characters[characterID]
	r.mutex.RUnlock()
	if character != nil {
		return character.Name, nil
	}
	character, err := r.Get(ctx, &contractrepository.CharacterGetReq{CharacterID: new(characterID)})
	if err != nil {
		return "", err
	}
	if character == nil {
		return "", nil
	}
	return character.Name, nil
}

func (r *CharacterRepo) List(ctx context.Context, req *contractrepository.CharacterGetReq) ([]*model.Character, error) {
	if req == nil {
		req = &contractrepository.CharacterGetReq{}
	}
	query := r.db.Character.Query().
		Where(characterent.DeletedAtIsNil())
	if req.UserID != nil {
		query = query.Where(characterent.UserIDEQ(*req.UserID))
	}
	if req.CharacterID != nil && *req.CharacterID > 0 {
		query = query.Where(characterent.IDEQ(*req.CharacterID))
	}
	if req.NameKey != nil && *req.NameKey != "" {
		query = query.Where(characterent.NameKeyEQ(*req.NameKey))
	}
	rows, err := query.
		Order(characterent.BySlot()).
		All(ctx)
	if err != nil {
		return nil, err
	}
	characters := make([]*model.Character, 0, len(rows))
	for _, row := range rows {
		character := &model.Character{
			ID:                  row.ID,
			UserID:              row.UserID,
			Slot:                row.Slot,
			Name:                row.Name,
			NameKey:             row.NameKey,
			ActionQueueCapacity: row.ActionQueueCapacity,
			MaxOfflineDuration:  time.Duration(row.MaxOfflineSeconds) * time.Second,
			Status:              enum.CharacterStatus(row.Status),
			CreatedAt:           row.CreatedAt,
			UpdatedAt:           row.UpdatedAt,
			LastOfflineAt:       row.LastOfflineAt,
			DeletedAt:           row.DeletedAt,
		}
		characters = append(characters, character)
		r.mutex.Lock()
		cachedCharacter := *character
		r.characters[character.ID] = &cachedCharacter
		r.mutex.Unlock()
	}
	return characters, nil
}

func (r *CharacterRepo) Map(ctx context.Context, req *contractrepository.CharacterGetReq) (map[int64]*model.Character, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.Character, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *CharacterRepo) Count(ctx context.Context, req *contractrepository.CharacterGetReq) (int, error) {
	if req == nil {
		req = &contractrepository.CharacterGetReq{}
	}
	query := r.db.Character.Query().Where(characterent.DeletedAtIsNil())
	if req.UserID != nil {
		query = query.Where(characterent.UserIDEQ(*req.UserID))
	}
	if req.CharacterID != nil && *req.CharacterID > 0 {
		query = query.Where(characterent.IDEQ(*req.CharacterID))
	}
	if req.NameKey != nil && *req.NameKey != "" {
		query = query.Where(characterent.NameKeyEQ(*req.NameKey))
	}
	return query.Count(ctx)
}

func (r *CharacterRepo) Exist(ctx context.Context, req *contractrepository.CharacterGetReq) (bool, error) {
	count, err := r.Count(ctx, req)
	return count > 0, err
}

func (r *CharacterRepo) Page(ctx context.Context, req *contractrepository.CharacterGetReq, pageReq *commonmodel.PageReq) (*contractrepository.CharacterPageResp, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	page := commonmodel.NormalizePage(pageReq)
	start, end := page.Offset(), page.Offset()+page.Limit()
	if start > len(rows) {
		start = len(rows)
	}
	if end > len(rows) {
		end = len(rows)
	}
	return &contractrepository.CharacterPageResp{Rows: rows[start:end], Page: &commonmodel.PageResp{Total: int64(len(rows)), Page: page.Page, Size: page.Size}}, nil
}

func (r *CharacterRepo) UpdateLastOfflineAt(ctx context.Context, characterID int64, at time.Time) (bool, error) {
	affected, err := r.db.Character.Update().
		Where(characterent.IDEQ(characterID), characterent.DeletedAtIsNil()).
		SetLastOfflineAt(at).
		Save(ctx)
	if err != nil {
		return false, err
	}
	if affected == 0 {
		return false, nil
	}
	r.mutex.Lock()
	if character := r.characters[characterID]; character != nil {
		offlineAt := at
		character.LastOfflineAt = &offlineAt
	}
	r.mutex.Unlock()
	return true, nil
}
