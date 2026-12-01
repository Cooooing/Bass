package repository

import (
	commonmodel "common/pkg/model"
	"context"
	"crypto/rand"
	"math/big"
	"time"

	contractrepository "content/internal/biz/contract/repository"

	utilent "common/pkg/util/ent"

	"content/internal/biz/model"
	"content/internal/data/gen"
	articlelotteryent "content/internal/data/gen/articlelottery"
	articlelotteryentryent "content/internal/data/gen/articlelotteryentry"
	articlelotteryprizeent "content/internal/data/gen/articlelotteryprize"
	articlelotterywinnerent "content/internal/data/gen/articlelotterywinner"
	"content/internal/data/gen/predicate"

	"entgo.io/ent/dialect/sql"
)

type ArticleLotteryRepo struct {
	db *gen.Client
}

func NewArticleLotteryRepo(db *gen.Client) contractrepository.ArticleLotteryRepo {
	return &ArticleLotteryRepo{db: db}
}

func (r *ArticleLotteryRepo) client(ctx context.Context) *gen.Client {
	if tx, ok := utilent.ClientFromCtx[*gen.Client](ctx); ok {
		return tx
	}
	return r.db
}

func (r *ArticleLotteryRepo) SaveDraft(ctx context.Context, articleID int64, draft *model.ArticleLotteryDraft) error {
	if err := r.DeleteDraft(ctx, articleID); err != nil {
		return err
	}
	client := r.client(ctx)
	lottery, err := client.ArticleLottery.Create().SetArticleID(articleID).SetDrawAt(draft.DrawAt).Save(ctx)
	if err != nil {
		return err
	}
	prizes := make([]*gen.ArticleLotteryPrizeCreate, 0, len(draft.Prizes))
	for sort, prize := range draft.Prizes {
		prizes = append(prizes, client.ArticleLotteryPrize.Create().SetLotteryID(lottery.ID).SetName(prize.Name).SetNillableDescription(prize.Description).SetWinnerLimit(prize.WinnerLimit).SetSort(int32(sort)))
	}
	return client.ArticleLotteryPrize.CreateBulk(prizes...).Exec(ctx)
}

func (r *ArticleLotteryRepo) DeleteDraft(ctx context.Context, articleID int64) error {
	client := r.client(ctx)
	lottery, err := client.ArticleLottery.Query().Where(articlelotteryent.ArticleIDEQ(articleID)).Only(ctx)
	if gen.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err = client.ArticleLotteryWinner.Delete().Where(articlelotterywinnerent.LotteryIDEQ(lottery.ID)).Exec(ctx); err != nil {
		return err
	}
	if _, err = client.ArticleLotteryEntry.Delete().Where(articlelotteryentryent.LotteryIDEQ(lottery.ID)).Exec(ctx); err != nil {
		return err
	}
	if _, err = client.ArticleLotteryPrize.Delete().Where(articlelotteryprizeent.LotteryIDEQ(lottery.ID)).Exec(ctx); err != nil {
		return err
	}
	return client.ArticleLottery.DeleteOneID(lottery.ID).Exec(ctx)
}

func (r *ArticleLotteryRepo) Get(ctx context.Context, req *contractrepository.ArticleLotteryReq) (*model.ArticleLottery, error) {
	if req == nil || req.ArticleID == nil {
		return nil, nil
	}
	client := r.client(ctx)
	lottery, err := client.ArticleLottery.Query().Where(articlelotteryent.ArticleIDEQ(*req.ArticleID)).Only(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	prizes, err := client.ArticleLotteryPrize.Query().Where(articlelotteryprizeent.LotteryIDEQ(lottery.ID)).Order(gen.Asc(articlelotteryprizeent.FieldSort)).All(ctx)
	if err != nil {
		return nil, err
	}
	row := &model.ArticleLottery{ID: lottery.ID, DrawAt: lottery.DrawAt, DrawnAt: lottery.DrawnAt, EntryCount: lottery.EntryCount, Prizes: make([]*model.ArticleLotteryPrize, 0, len(prizes))}
	for _, prize := range prizes {
		item := &model.ArticleLotteryPrize{ID: prize.ID, Name: prize.Name, Description: prize.Description, WinnerLimit: prize.WinnerLimit}
		winners, queryErr := client.ArticleLotteryWinner.Query().Where(articlelotterywinnerent.PrizeIDEQ(prize.ID)).Order(gen.Asc(articlelotterywinnerent.FieldSort)).All(ctx)
		if queryErr != nil {
			return nil, queryErr
		}
		for _, winner := range winners {
			item.WinnerUserIDs = append(item.WinnerUserIDs, winner.UserID)
		}
		row.Prizes = append(row.Prizes, item)
	}
	if req.ViewerID <= 0 {
		return row, nil
	}
	row.Entered, err = client.ArticleLotteryEntry.Query().Where(articlelotteryentryent.LotteryIDEQ(lottery.ID), articlelotteryentryent.UserIDEQ(req.ViewerID)).Exist(ctx)
	return row, err
}

func (r *ArticleLotteryRepo) List(ctx context.Context, req *contractrepository.ArticleLotteryReq) ([]*model.ArticleLottery, error) {
	if req == nil || len(req.ArticleIDs) == 0 {
		return nil, nil
	}
	rows := make([]*model.ArticleLottery, 0, len(req.ArticleIDs))
	for _, articleID := range req.ArticleIDs {
		itemReq := *req
		itemReq.ArticleID = new(articleID)
		row, err := r.Get(ctx, &itemReq)
		if err != nil {
			return nil, err
		}
		if row != nil {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

func (r *ArticleLotteryRepo) Map(ctx context.Context, req *contractrepository.ArticleLotteryReq) (map[int64]*model.ArticleLottery, error) {
	rows, err := r.List(ctx, req)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*model.ArticleLottery, len(rows))
	for _, row := range rows {
		result[row.ID] = row
	}
	return result, nil
}

func (r *ArticleLotteryRepo) Page(ctx context.Context, req *contractrepository.ArticleLotteryReq, pageReq *commonmodel.PageReq) (*contractrepository.ArticleLotteryPageResp, error) {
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
	return &contractrepository.ArticleLotteryPageResp{Rows: rows[start:end], Page: &commonmodel.PageResp{Total: int64(len(rows)), Page: page.Page, Size: page.Size}}, nil
}

func (r *ArticleLotteryRepo) Count(ctx context.Context, req *contractrepository.ArticleLotteryReq) (int, error) {
	return r.client(ctx).ArticleLottery.Query().Where(r.lotteryPredicate(req)...).Count(ctx)
}

func (r *ArticleLotteryRepo) Exist(ctx context.Context, req *contractrepository.ArticleLotteryReq) (bool, error) {
	return r.client(ctx).ArticleLottery.Query().Where(r.lotteryPredicate(req)...).Exist(ctx)
}

func (*ArticleLotteryRepo) lotteryPredicate(req *contractrepository.ArticleLotteryReq) []predicate.ArticleLottery {
	if req == nil {
		return nil
	}
	if req.ArticleID != nil {
		return []predicate.ArticleLottery{articlelotteryent.ArticleIDEQ(*req.ArticleID)}
	}
	if len(req.ArticleIDs) > 0 {
		return []predicate.ArticleLottery{articlelotteryent.ArticleIDIn(req.ArticleIDs...)}
	}
	return nil
}

func (r *ArticleLotteryRepo) SetEntry(ctx context.Context, req *contractrepository.ArticleLotterySetEntryReq) error {
	if req == nil {
		return nil
	}
	client := r.client(ctx)
	lottery, err := client.ArticleLottery.Query().Where(articlelotteryent.IDEQ(req.LotteryID), func(selector *sql.Selector) { selector.ForUpdate() }).Only(ctx)
	if err != nil {
		return err
	}
	if lottery.DrawnAt != nil || !req.Now.Before(lottery.DrawAt) {
		return &contractrepository.ArticleLotteryClosedError{}
	}
	exists, err := client.ArticleLotteryEntry.Query().Where(articlelotteryentryent.LotteryIDEQ(req.LotteryID), articlelotteryentryent.UserIDEQ(req.UserID)).Exist(ctx)
	if err != nil {
		return err
	}
	if req.Entered && !exists {
		if _, err = client.ArticleLotteryEntry.Create().SetLotteryID(req.LotteryID).SetUserID(req.UserID).Save(ctx); err != nil {
			return err
		}
		_, err = client.ArticleLottery.UpdateOneID(req.LotteryID).AddEntryCount(1).Save(ctx)
		return err
	}
	if !req.Entered && exists {
		if _, err = client.ArticleLotteryEntry.Delete().Where(articlelotteryentryent.LotteryIDEQ(req.LotteryID), articlelotteryentryent.UserIDEQ(req.UserID)).Exec(ctx); err != nil {
			return err
		}
		_, err = client.ArticleLottery.UpdateOneID(req.LotteryID).AddEntryCount(-1).Save(ctx)
		return err
	}
	return nil
}

func (r *ArticleLotteryRepo) Draw(ctx context.Context, lotteryID int64, drawnAt time.Time) ([]*contractrepository.ArticleLotteryWinner, error) {
	client := r.client(ctx)
	lottery, err := client.ArticleLottery.Query().Where(articlelotteryent.IDEQ(lotteryID), func(selector *sql.Selector) { selector.ForUpdate() }).Only(ctx)
	if err != nil {
		return nil, err
	}
	if lottery.DrawnAt != nil {
		return nil, nil
	}
	prizes, err := client.ArticleLotteryPrize.Query().Where(articlelotteryprizeent.LotteryIDEQ(lotteryID)).Order(gen.Asc(articlelotteryprizeent.FieldSort)).All(ctx)
	if err != nil {
		return nil, err
	}
	entries, err := client.ArticleLotteryEntry.Query().Where(articlelotteryentryent.LotteryIDEQ(lotteryID)).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*contractrepository.ArticleLotteryWinner, 0)
	for _, prize := range prizes {
		for winnerSort := int32(0); winnerSort < prize.WinnerLimit && len(entries) > 0; winnerSort++ {
			index, randomErr := rand.Int(rand.Reader, big.NewInt(int64(len(entries))))
			if randomErr != nil {
				return nil, randomErr
			}
			entry := entries[index.Int64()]
			entries = append(entries[:index.Int64()], entries[index.Int64()+1:]...)
			if _, err = client.ArticleLotteryWinner.Create().SetLotteryID(lotteryID).SetPrizeID(prize.ID).SetUserID(entry.UserID).SetSort(winnerSort).Save(ctx); err != nil {
				return nil, err
			}
			result = append(result, &contractrepository.ArticleLotteryWinner{PrizeID: prize.ID, UserID: entry.UserID})
		}
	}
	_, err = client.ArticleLottery.UpdateOneID(lotteryID).SetDrawnAt(drawnAt).Save(ctx)
	return result, err
}

func (r *ArticleLotteryRepo) ListParticipantUserIDs(ctx context.Context, articleID int64) ([]int64, error) {
	lottery, err := r.client(ctx).ArticleLottery.Query().Where(articlelotteryent.ArticleIDEQ(articleID)).Only(ctx)
	if gen.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	entries, err := r.client(ctx).ArticleLotteryEntry.Query().Where(articlelotteryentryent.LotteryIDEQ(lottery.ID)).All(ctx)
	if err != nil {
		return nil, err
	}
	userIDs := make([]int64, 0, len(entries))
	for _, entry := range entries {
		userIDs = append(userIDs, entry.UserID)
	}
	return userIDs, nil
}
