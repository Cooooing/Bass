package usecase

import (
	"context"
	"log/slog"

	contractrepository "content/internal/biz/contract/repository"

	"common/pkg/apperror"
	commonclient "common/pkg/client"
	commonevent "common/proto/gen/common/enums/event/v1"
	cerrors "common/proto/gen/common/errors/v1"
	contentv1 "common/proto/gen/content/v1"

	"content/internal/biz/model"
	"content/internal/enum"
)

// TCCArticleThankUsecase 执行文章感谢 TCC 分支。
type TCCArticleThankUsecase struct {
	articles  contractrepository.ArticleRepo
	actions   contractrepository.ArticleActionRecordRepo
	outbox    contractrepository.OutboxEventRepo
	publisher *OutboxUsecase
	log       *slog.Logger
	branch    commonclient.TCCBranchExecutor
}

func NewTCCArticleThankUsecase(logger *slog.Logger, articles contractrepository.ArticleRepo, actions contractrepository.ArticleActionRecordRepo, outbox contractrepository.OutboxEventRepo, publisher *OutboxUsecase, branch commonclient.TCCBranchExecutor) *TCCArticleThankUsecase {
	return &TCCArticleThankUsecase{articles: articles, actions: actions, outbox: outbox, publisher: publisher, log: logger, branch: branch}
}

func (u *TCCArticleThankUsecase) Try(ctx context.Context, r *contentv1.TCCArticleThank_Req) error {
	return u.branch.Execute(ctx, func(ctx context.Context) error {
		if r.GetArticleId() <= 0 || r.GetSenderUserId() <= 0 || r.GetReceiverUserId() <= 0 || r.GetSenderUserId() == r.GetReceiverUserId() || r.GetPoints() <= 0 {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		a, err := u.articles.Get(ctx, &contractrepository.ArticleGetReq{Filter: &model.ArticleFilter{ArticleID: new(r.GetArticleId())}})
		if err != nil {
			return err
		}
		if a.CreatedBy == nil || *a.CreatedBy != r.GetReceiverUserId() || a.IsAuthor(r.GetSenderUserId()) {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
		}
		if err = a.CanInteract(); err != nil {
			return err
		}
		action := enum.ArticleActionThank
		actionExists, err := u.actions.Exist(ctx, &contractrepository.ArticleActionRecordReq{ArticleID: new(r.GetArticleId()), UserID: new(r.GetSenderUserId()), Type: &action})
		if err != nil {
			return err
		}
		if actionExists {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_CONFLICT)
		}
		created, err := u.actions.Save(ctx, &model.ArticleActionRecord{ArticleID: r.GetArticleId(), UserID: r.GetSenderUserId(), Type: action, Points: new(r.GetPoints()), Status: enum.ContentActionStatusPending})
		if err != nil {
			return err
		}
		if !created {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_CONFLICT)
		}
		return nil
	})
}

func (u *TCCArticleThankUsecase) Confirm(ctx context.Context, r *contentv1.TCCArticleThank_Req) error {
	var outboxEvent *contractrepository.OutboxEvent
	err := u.branch.Execute(ctx, func(ctx context.Context) error {
		action := enum.ArticleActionThank
		changed, err := u.actions.TransitionStatus(ctx, &contractrepository.ArticleActionRecordReq{ArticleID: new(r.GetArticleId()), UserID: new(r.GetSenderUserId()), Type: &action}, enum.ContentActionStatusPending, enum.ContentActionStatusPublished)
		if err != nil {
			return err
		}
		if !changed {
			return nil
		}
		if err := u.articles.AddStats(ctx, &contractrepository.ArticleAddStatsReq{ArticleID: r.GetArticleId(), Stats: contractrepository.ArticleStatUpdate{ThankCount: 1}}); err != nil {
			return err
		}
		outboxEvent, err = u.outbox.Save(ctx, u.articleThankedEvent(r.GetSenderUserId(), r.GetArticleId()))
		return err
	})
	if err != nil || outboxEvent == nil || u.publisher == nil {
		return err
	}
	if _, publishErr := u.publisher.Publish(context.WithoutCancel(ctx), &PublishOutboxEventReq{ID: outboxEvent.ID}); publishErr != nil {
		u.log.WarnContext(ctx, "publish article thank outbox event failed", slog.Int64("outbox_id", outboxEvent.ID), slog.Any("err", publishErr))
	}
	return nil
}

func (u *TCCArticleThankUsecase) Cancel(ctx context.Context, r *contentv1.TCCArticleThank_Req) error {
	return u.branch.Execute(ctx, func(ctx context.Context) error {
		action := enum.ArticleActionThank
		_, err := u.actions.TransitionStatus(ctx, &contractrepository.ArticleActionRecordReq{ArticleID: new(r.GetArticleId()), UserID: new(r.GetSenderUserId()), Type: &action}, enum.ContentActionStatusPending, enum.ContentActionStatusCanceled)
		return err
	})
}

// articleThankedEvent 构造文章感谢确认后发布的领域事件。
func (*TCCArticleThankUsecase) articleThankedEvent(userID, articleID int64) *commonevent.Event {
	return &commonevent.Event{Subject: commonevent.EventSubject_EVENT_SUBJECT_ARTICLE_THANKED, Payload: &commonevent.Event_ArticleThanked{ArticleThanked: &commonevent.ArticleThankedPayload{SenderId: userID, ArticleId: articleID}}}
}
