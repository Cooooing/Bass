package usecase

import (
	"context"
	"errors"
	"log/slog"
	"math/big"
	"time"

	contractrepository "content/internal/biz/contract/repository"
	contractrpc "content/internal/biz/contract/rpc"

	"common/pkg/apperror"
	commonclient "common/pkg/client"
	"common/pkg/constant"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	commonevent "common/proto/gen/common/enums/event/v1"
	cerrors "common/proto/gen/common/errors/v1"
	contentv1 "common/proto/gen/content/v1"
	economyv1enum "common/proto/gen/economy/enum/v1"
	economyv1 "common/proto/gen/economy/v1"

	"github.com/dtm-labs/client/dtmgrpc"
	"google.golang.org/protobuf/types/known/durationpb"

	"content/internal/biz/model"
	"content/internal/config"
	"content/internal/enum"
)

// ArticlePinUsecase 负责当前置顶投影及不可变审计快照。
type ArticlePinUsecase struct {
	tx        utilent.TxFunc
	articles  contractrepository.ArticleRepo
	audits    contractrepository.ArticlePinAuditRepo
	outbox    contractrepository.OutboxEventRepo
	publisher *OutboxUsecase
	log       *slog.Logger
	dtm       *commonclient.DTMClient
	branches  *commonclient.TCCBranchCaller
	business  *config.Business
	delayed   contractrpc.DelayedTaskClient
}

func NewArticlePinUsecase(logger *slog.Logger, tx utilent.TxFunc, articles contractrepository.ArticleRepo, audits contractrepository.ArticlePinAuditRepo, outbox contractrepository.OutboxEventRepo, publisher *OutboxUsecase, dtm *commonclient.DTMClient, branches *commonclient.TCCBranchCaller, business *config.Business, delayed contractrpc.DelayedTaskClient) *ArticlePinUsecase {
	return &ArticlePinUsecase{tx: tx, articles: articles, audits: audits, outbox: outbox, publisher: publisher, log: logger, dtm: dtm, branches: branches, business: business, delayed: delayed}
}

type ArticlePinReq struct {
	ArticleID      int64
	OperatorUserID int64
	Rank           int32
	Reason         *string
}

type AuthorArticlePinPricing struct {
	DurationUnit  time.Duration
	PointsPerUnit int64
	MaxDuration   time.Duration
}

type AuthorArticlePinPurchase struct {
	Duration   time.Duration
	PointsCost int64
}

func (u *ArticlePinUsecase) AuthorPricing(ctx context.Context) (*AuthorArticlePinPricing, error) {
	if u.business == nil || u.business.GetArticle() == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	article := u.business.GetArticle()
	if article.GetPinPoints() <= 0 || article.GetPinDuration() == nil || article.GetPinDuration().AsDuration() <= 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	maxDuration := time.Duration(0)
	if article.GetPinMaxDuration() != nil {
		maxDuration = article.GetPinMaxDuration().AsDuration()
	}
	return &AuthorArticlePinPricing{
		DurationUnit:  article.GetPinDuration().AsDuration(),
		PointsPerUnit: article.GetPinPoints(),
		MaxDuration:   maxDuration,
	}, nil
}

func (u *ArticlePinUsecase) CreateAuthor(ctx context.Context, access *model.ContentAccess, articleID int64, duration time.Duration) (*AuthorArticlePinPurchase, error) {
	access, err := access.Normalize("")
	if err != nil {
		return nil, err
	}
	if articleID <= 0 || access.ActorUserID <= 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	points, err := u.authorPinPoints(ctx, duration)
	if err != nil {
		return nil, err
	}
	pin := &contentv1.TCCArticlePin_Req{ArticleId: articleID, UserId: access.ActorUserID, Points: points, Duration: durationpb.New(duration), Rank: u.business.GetArticle().GetAuthorPinDefaultRank()}
	key := "article-pin:" + time.Now().UTC().Format(time.RFC3339Nano)
	economy := &economyv1.TCCPoints_Req{UserId: access.ActorUserID, Amount: points, RecordType: economyv1enum.EconomyRecordType_ECONOMY_RECORD_TYPE_ARTICLE_PIN_EXPENSE, IdempotencyKey: &key}
	_, err = u.dtm.InTCC(ctx, func(tcc *dtmgrpc.TccGrpc) error {
		if err := u.branches.Call(ctx, tcc, constant.ContentServiceName.String(), pin, contentv1.TCCArticlePinService_Try_FullMethodName, contentv1.TCCArticlePinService_Confirm_FullMethodName, contentv1.TCCArticlePinService_Cancel_FullMethodName, &contentv1.TCCArticlePin_Resp{}); err != nil {
			return err
		}
		return u.branches.Call(ctx, tcc, constant.EconomyServiceName.String(), economy, economyv1.TCCPointsService_Try_FullMethodName, economyv1.TCCPointsService_Confirm_FullMethodName, economyv1.TCCPointsService_Cancel_FullMethodName, &economyv1.TCCPoints_Resp{})
	})
	if err != nil {
		return nil, err
	}
	return &AuthorArticlePinPurchase{Duration: duration, PointsCost: points}, nil
}

func (u *ArticlePinUsecase) CancelAuthor(ctx context.Context, access *model.ContentAccess, articleID int64) error {
	access, err := access.Normalize("")
	if err != nil {
		return err
	}
	return u.change(ctx, &ArticlePinReq{ArticleID: articleID, OperatorUserID: access.ActorUserID}, true, false, false)
}

func (u *ArticlePinUsecase) CreateAdmin(ctx context.Context, req *ArticlePinReq) error {
	return u.change(ctx, req, false, true, false)
}

func (u *ArticlePinUsecase) UpdateAdminRank(ctx context.Context, req *ArticlePinReq) error {
	return u.change(ctx, req, false, false, true)
}

func (u *ArticlePinUsecase) CancelAdmin(ctx context.Context, req *ArticlePinReq) error {
	return u.change(ctx, req, false, false, false)
}

func (u *ArticlePinUsecase) ConfirmAuthor(ctx context.Context, req *ArticlePinReq, points int64, duration time.Duration) error {
	if duration <= 0 || points <= 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	if err := u.apply(ctx, req, &points, &duration, true); err != nil {
		return err
	}
	latest, err := u.audits.GetLatest(ctx, req.ArticleID)
	if err != nil {
		return err
	}
	if latest == nil || latest.PinnedAt == nil {
		return errors.New("confirmed article pin audit is missing")
	}
	if u.delayed == nil {
		return errors.New("article pin expiry scheduler is unavailable")
	}
	return u.delayed.RegisterExpireArticlePin(ctx, req.ArticleID, latest.Version, latest.PinnedAt.Add(duration))
}

func (u *ArticlePinUsecase) TryAuthor(ctx context.Context, req *ArticlePinReq, points int64, duration time.Duration) error {
	quotedPoints, err := u.authorPinPoints(ctx, duration)
	if err != nil {
		return err
	}
	if quotedPoints != points {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return u.checkAuthor(ctx, req)
}

func (u *ArticlePinUsecase) authorPinPoints(ctx context.Context, duration time.Duration) (int64, error) {
	pricing, err := u.AuthorPricing(ctx)
	if err != nil {
		return 0, err
	}
	if duration <= 0 || duration%time.Minute != 0 || (pricing.MaxDuration > 0 && duration > pricing.MaxDuration) {
		return 0, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	numerator := new(big.Int).Mul(big.NewInt(pricing.PointsPerUnit), big.NewInt(int64(duration)))
	points, remainder := new(big.Int), new(big.Int)
	points.QuoRem(numerator, big.NewInt(int64(pricing.DurationUnit)), remainder)
	if remainder.Sign() > 0 {
		points.Add(points, big.NewInt(1))
	}
	if points.Sign() <= 0 || !points.IsInt64() {
		return 0, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return points.Int64(), nil
}

func (u *ArticlePinUsecase) ExpireAuthor(ctx context.Context, articleID, version int64) error {
	if articleID <= 0 || version <= 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return u.tx(ctx, func(ctx context.Context) error {
		article, err := u.articles.Get(ctx, &contractrepository.ArticleGetReq{Filter: &model.ArticleFilter{ArticleID: &articleID, SkipPinOrder: true}})
		if err != nil {
			return err
		}
		latest, err := u.audits.GetLatest(ctx, articleID)
		if err != nil || latest == nil || latest.Version != version || !article.IsPinned || !u.isAuthorPin(latest) {
			return err
		}
		return u.append(ctx, article, latest, &ArticlePinReq{ArticleID: articleID, OperatorUserID: latest.OperatorUserID}, nil, nil, nil, false)
	})
}

func (u *ArticlePinUsecase) checkAuthor(ctx context.Context, req *ArticlePinReq) error {
	article, err := u.articles.Get(ctx, &contractrepository.ArticleGetReq{Filter: &model.ArticleFilter{ArticleID: &req.ArticleID}})
	if err != nil {
		return err
	}
	if article == nil || !article.IsAuthor(req.OperatorUserID) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
	if err = article.CanInteract(); err != nil {
		return err
	}
	if article.IsPinned {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_STATUS_CONFLICT)
	}
	return u.checkLimits(ctx, article, true)
}

// change 在同一事务内写入追加式审计快照和查询投影。
func (u *ArticlePinUsecase) change(ctx context.Context, req *ArticlePinReq, authorCancel, adminCreate, rankOnly bool) error {
	if req == nil || req.ArticleID <= 0 || req.OperatorUserID <= 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	var event *contractrepository.OutboxEvent
	err := u.tx(ctx, func(ctx context.Context) error {
		var err error
		event, err = u.changeTx(ctx, req, authorCancel, adminCreate, rankOnly)
		return err
	})
	if err != nil || event == nil || u.publisher == nil {
		return err
	}
	if _, publishErr := u.publisher.Publish(context.WithoutCancel(ctx), &PublishOutboxEventReq{ID: event.ID}); publishErr != nil && u.log != nil {
		u.log.WarnContext(ctx, "publish article pin outbox event failed", slog.Int64("outbox_id", event.ID), slog.Any("err", publishErr))
	}
	return nil
}

func (u *ArticlePinUsecase) changeTx(ctx context.Context, req *ArticlePinReq, authorCancel, adminCreate, rankOnly bool) (*contractrepository.OutboxEvent, error) {
	article, err := u.articles.Get(ctx, &contractrepository.ArticleGetReq{Filter: &model.ArticleFilter{ArticleID: &req.ArticleID, SkipPinOrder: true}})
	if err != nil {
		return nil, err
	}
	latest, err := u.audits.GetLatest(ctx, req.ArticleID)
	if err != nil {
		return nil, err
	}
	if authorCancel {
		if !article.IsAuthor(req.OperatorUserID) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
		}
		if !article.IsPinned || latest == nil || !u.isAuthorPin(latest) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_STATUS_CONFLICT)
		}
	}
	if adminCreate {
		if article.IsPinned && (latest == nil || !u.isAuthorPin(latest)) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_STATUS_CONFLICT)
		}
		if err = article.CanInteract(); err != nil {
			return nil, err
		}
		if !article.IsPinned {
			if err = u.checkLimits(ctx, article, false); err != nil {
				return nil, err
			}
		}
		if err = u.apply(ctx, req, nil, nil, !article.IsPinned); err != nil {
			return nil, err
		}
		return u.saveAdminPinEvent(ctx, req)
	}
	if rankOnly {
		if latest == nil || !article.IsPinned || u.isAuthorPin(latest) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_STATUS_CONFLICT)
		}
		return nil, u.append(ctx, article, latest, req, latest.PinnedAt, latest.Duration, latest.PointsCost, true)
	}
	if latest == nil || !article.IsPinned {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_STATUS_CONFLICT)
	}
	if err = u.append(ctx, article, latest, req, nil, nil, nil, false); err != nil {
		return nil, err
	}
	if authorCancel {
		return nil, nil
	}
	return u.saveAdminUnpinEvent(ctx, req)
}

func (u *ArticlePinUsecase) saveAdminPinEvent(ctx context.Context, req *ArticlePinReq) (*contractrepository.OutboxEvent, error) {
	if u.outbox == nil {
		return nil, nil
	}
	return u.outbox.Save(ctx, &commonevent.Event{Subject: commonevent.EventSubject_EVENT_SUBJECT_ARTICLE_ADMIN_PINNED, Payload: &commonevent.Event_ArticleAdminPinned{ArticleAdminPinned: &commonevent.ArticleAdminPinnedPayload{ArticleId: req.ArticleID, OperatorUserId: req.OperatorUserID, Reason: req.Reason}}})
}

func (u *ArticlePinUsecase) saveAdminUnpinEvent(ctx context.Context, req *ArticlePinReq) (*contractrepository.OutboxEvent, error) {
	if u.outbox == nil {
		return nil, nil
	}
	return u.outbox.Save(ctx, &commonevent.Event{Subject: commonevent.EventSubject_EVENT_SUBJECT_ARTICLE_ADMIN_UNPINNED, Payload: &commonevent.Event_ArticleAdminUnpinned{ArticleAdminUnpinned: &commonevent.ArticleAdminUnpinnedPayload{ArticleId: req.ArticleID, OperatorUserId: req.OperatorUserID, Reason: req.Reason}}})
}

func (u *ArticlePinUsecase) apply(ctx context.Context, req *ArticlePinReq, points *int64, duration *time.Duration, checkLimit bool) error {
	article, err := u.articles.Get(ctx, &contractrepository.ArticleGetReq{Filter: &model.ArticleFilter{ArticleID: &req.ArticleID}})
	if err != nil {
		return err
	}
	if err = article.CanInteract(); err != nil {
		return err
	}
	if points != nil && !article.IsAuthor(req.OperatorUserID) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
	if checkLimit {
		if err = u.checkLimits(ctx, article, points != nil); err != nil {
			return err
		}
	}
	latest, err := u.audits.GetLatest(ctx, req.ArticleID)
	if err != nil {
		return err
	}
	if article.IsPinned && points != nil {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_STATUS_CONFLICT)
	}
	now := time.Now()
	return u.append(ctx, article, latest, req, &now, duration, points, true)
}

func (u *ArticlePinUsecase) append(ctx context.Context, article *model.Article, latest *model.ArticlePinAudit, req *ArticlePinReq, pinnedAt *time.Time, duration *time.Duration, points *int64, pinned bool) error {
	version := int64(1)
	if latest != nil {
		version = latest.Version + 1
	}
	rank := int32(0)
	if pinned {
		rank = req.Rank
	}
	if err := u.articles.UpdatePinProjection(ctx, &contractrepository.ArticleUpdatePinProjectionReq{
		ArticleID:         article.ID,
		ExpectedIsPinned:  article.IsPinned,
		ExpectedPinRank:   article.PinRank,
		ExpectedUpdatedAt: article.UpdatedAt,
		IsPinned:          pinned,
		PinRank:           rank,
		PinStartedAt:      pinnedAt,
		UpdatedBy:         req.OperatorUserID,
	}); err != nil {
		return err
	}
	_, err := u.audits.Append(ctx, &model.ArticlePinAudit{ArticleID: article.ID, Version: version, PinRank: rank, PinnedAt: pinnedAt, Duration: duration, PointsCost: points, OperatorUserID: req.OperatorUserID, Reason: req.Reason})
	return err
}

func (u *ArticlePinUsecase) checkLimits(ctx context.Context, article *model.Article, author bool) error {
	// 待办：当前只在更新投影前检查配额，不对不同文章串行化；并发创建可暂时超过正数上限。
	// 若将来需要严格配额，应引入物化计数器或可串行化事务，并处理冲突重试。
	if u.business == nil || u.business.GetArticle() == nil {
		return nil
	}
	cfg := u.business.GetArticle()
	if err := u.checkTotalPinLimit(ctx, cfg.GetPinTotalLimit()); err != nil {
		return err
	}
	if err := u.checkScopePinLimits(ctx, article, cfg.GetPinDomainLimit(), cfg.GetPinTagLimit()); err != nil {
		return err
	}
	if author {
		return u.checkAuthorPinLimit(ctx, article.CreatedBy, cfg.GetAuthorPinLimit())
	}
	return nil
}

func (u *ArticlePinUsecase) checkTotalPinLimit(ctx context.Context, limit int32) error {
	if limit <= 0 {
		return nil
	}
	count, err := u.articles.Count(ctx, &contractrepository.ArticleGetReq{Filter: u.effectivePinnedFilter()})
	if err != nil {
		return err
	}
	if count >= int(limit) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_PIN_TOTAL_LIMIT_REACHED)
	}
	return nil
}

func (u *ArticlePinUsecase) checkScopePinLimits(ctx context.Context, article *model.Article, domainLimit, tagLimit int32) error {
	if domainLimit <= 0 && tagLimit <= 0 {
		return nil
	}
	tags, err := u.articles.ListTags(ctx, article.ID)
	if err != nil {
		return err
	}
	seenDomains := map[int64]struct{}{}
	for _, tag := range tags {
		if tag == nil {
			continue
		}
		if err := u.checkTagPinLimit(ctx, tag.ID, tagLimit); err != nil {
			return err
		}
		if tag.DomainID == nil {
			continue
		}
		if _, ok := seenDomains[*tag.DomainID]; ok {
			continue
		}
		seenDomains[*tag.DomainID] = struct{}{}
		if err := u.checkDomainPinLimit(ctx, *tag.DomainID, domainLimit); err != nil {
			return err
		}
	}
	return nil
}

func (u *ArticlePinUsecase) checkTagPinLimit(ctx context.Context, tagID int64, limit int32) error {
	if limit <= 0 {
		return nil
	}
	filter := u.effectivePinnedFilter()
	filter.TagID = &tagID
	count, err := u.articles.Count(ctx, &contractrepository.ArticleGetReq{Filter: filter})
	if err != nil {
		return err
	}
	if count >= int(limit) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_PIN_TAG_LIMIT_REACHED)
	}
	return nil
}

func (u *ArticlePinUsecase) checkDomainPinLimit(ctx context.Context, domainID int64, limit int32) error {
	if limit <= 0 {
		return nil
	}
	filter := u.effectivePinnedFilter()
	filter.DomainID = &domainID
	count, err := u.articles.Count(ctx, &contractrepository.ArticleGetReq{Filter: filter})
	if err != nil {
		return err
	}
	if count >= int(limit) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_PIN_DOMAIN_LIMIT_REACHED)
	}
	return nil
}

func (u *ArticlePinUsecase) checkAuthorPinLimit(ctx context.Context, authorID *int64, limit int32) error {
	if limit <= 0 || authorID == nil {
		return nil
	}
	count, err := u.audits.CountCurrentAuthorPins(ctx, *authorID)
	if err != nil {
		return err
	}
	if count >= int(limit) {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_PIN_AUTHOR_LIMIT_REACHED)
	}
	return nil
}

func (*ArticlePinUsecase) effectivePinnedFilter() *model.ArticleFilter {
	pinned := true
	published := enum.ArticlePublishStatusPublished
	visibility := enum.ArticleVisibilityPublic
	restriction := enum.ContentRestrictionNone
	return &model.ArticleFilter{IsPinned: &pinned, PublishStatus: &published, Visibility: &visibility, Restriction: &restriction, SkipPinOrder: true}
}

func (*ArticlePinUsecase) isAuthorPin(audit *model.ArticlePinAudit) bool {
	return audit != nil && audit.Duration != nil && audit.PointsCost != nil
}

func (u *ArticlePinUsecase) PageAudits(ctx context.Context, articleID int64, page *commonmodel.PageReq) ([]*model.ArticlePinAudit, *commonmodel.PageResp, error) {
	result, err := u.audits.Page(ctx, &contractrepository.ArticlePinAuditReq{ArticleID: new(articleID)}, page)
	if err != nil {
		return nil, nil, err
	}
	return result.Rows, result.Page, nil
}

func (u *ArticlePinUsecase) Current(ctx context.Context, articleID int64) (*model.Article, error) {
	if articleID <= 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	article, err := u.articles.Get(ctx, &contractrepository.ArticleGetReq{Filter: &model.ArticleFilter{ArticleID: &articleID, SkipPinOrder: true}})
	if err != nil {
		return nil, err
	}
	latest, err := u.audits.GetLatest(ctx, articleID)
	if err != nil {
		return nil, err
	}
	if article.IsPinned {
		article.Pin = &model.ArticlePin{PinnedAt: article.PinStartedAt}
		if latest != nil {
			article.Pin.Duration = latest.Duration
		}
	}
	return article, nil
}

func (u *ArticlePinUsecase) PagePinned(ctx context.Context, req *PagePinnedReq) (*ArticlePageResp, error) {
	if req == nil {
		req = &PagePinnedReq{}
	}
	pinned := true
	filter := &model.ArticleFilter{IsPinned: &pinned, TagID: req.TagID, DomainID: req.DomainID}
	if !req.IncludeUnavailable {
		published := enum.ArticlePublishStatusPublished
		visibility := enum.ArticleVisibilityPublic
		restriction := enum.ContentRestrictionNone
		filter.PublishStatus = &published
		filter.Visibility = &visibility
		filter.Restriction = &restriction
	}
	rows, err := u.articles.Page(ctx, &contractrepository.ArticleGetReq{Filter: filter}, req.Page)
	if err != nil {
		return nil, err
	}
	latest, err := u.audits.MapLatest(ctx, u.articleIDs(rows.Rows))
	if err != nil {
		return nil, err
	}
	for _, article := range rows.Rows {
		if article == nil || !article.IsPinned {
			continue
		}
		article.Pin = &model.ArticlePin{PinnedAt: article.PinStartedAt}
		if audit := latest[article.ID]; audit != nil {
			article.Pin.Duration = audit.Duration
		}
	}
	return &ArticlePageResp{Rows: rows.Rows, Page: rows.Page}, nil
}

type PagePinnedReq struct {
	TagID              *int64
	DomainID           *int64
	Page               *commonmodel.PageReq
	IncludeUnavailable bool
}

func (*ArticlePinUsecase) articleIDs(rows []*model.Article) []int64 {
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		if row != nil {
			ids = append(ids, row.ID)
		}
	}
	return ids
}
