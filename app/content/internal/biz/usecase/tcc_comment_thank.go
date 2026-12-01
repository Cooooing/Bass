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

// TCCCommentThankUsecase 执行评论感谢 TCC 分支。
type TCCCommentThankUsecase struct {
	comments  contractrepository.CommentRepo
	actions   contractrepository.CommentActionRecordRepo
	outbox    contractrepository.OutboxEventRepo
	publisher *OutboxUsecase
	log       *slog.Logger
	branch    commonclient.TCCBranchExecutor
}

func NewTCCCommentThankUsecase(logger *slog.Logger, comments contractrepository.CommentRepo, actions contractrepository.CommentActionRecordRepo, outbox contractrepository.OutboxEventRepo, publisher *OutboxUsecase, branch commonclient.TCCBranchExecutor) *TCCCommentThankUsecase {
	return &TCCCommentThankUsecase{comments: comments, actions: actions, outbox: outbox, publisher: publisher, log: logger, branch: branch}
}

func (u *TCCCommentThankUsecase) Try(ctx context.Context, r *contentv1.TCCCommentThank_Req) error {
	return u.branch.Execute(ctx, func(ctx context.Context) error {
		if r.GetCommentId() <= 0 || r.GetSenderUserId() <= 0 || r.GetReceiverUserId() <= 0 || r.GetSenderUserId() == r.GetReceiverUserId() || r.GetPoints() <= 0 {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		action := enum.CommentActionThank
		exists, err := u.actions.Exist(ctx, &contractrepository.CommentActionRecordReq{CommentID: new(r.GetCommentId()), UserID: new(r.GetSenderUserId()), Type: &action})
		if err != nil || exists {
			return err
		}
		created, err := u.actions.Save(ctx, &model.CommentActionRecord{CommentID: r.GetCommentId(), UserID: r.GetSenderUserId(), Type: action, Points: new(r.GetPoints()), Status: enum.ContentActionStatusPending})
		if err != nil {
			return err
		}
		if !created {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_CONFLICT)
		}
		return nil
	})
}

func (u *TCCCommentThankUsecase) Confirm(ctx context.Context, r *contentv1.TCCCommentThank_Req) error {
	var outboxEvent *contractrepository.OutboxEvent
	err := u.branch.Execute(ctx, func(ctx context.Context) error {
		action := enum.CommentActionThank
		changed, err := u.actions.TransitionStatus(ctx, &contractrepository.CommentActionRecordReq{CommentID: new(r.GetCommentId()), UserID: new(r.GetSenderUserId()), Type: &action}, enum.ContentActionStatusPending, enum.ContentActionStatusPublished)
		if err != nil || !changed {
			return err
		}
		if err = u.comments.AddStats(ctx, &contractrepository.CommentAddStatsReq{CommentID: r.GetCommentId(), Stats: contractrepository.CommentStatUpdate{ThankCount: 1}}); err != nil {
			return err
		}
		outboxEvent, err = u.outbox.Save(ctx, u.commentThankedEvent(r.GetSenderUserId(), r.GetCommentId()))
		return err
	})
	if err != nil || outboxEvent == nil || u.publisher == nil {
		return err
	}
	if _, publishErr := u.publisher.Publish(context.WithoutCancel(ctx), &PublishOutboxEventReq{ID: outboxEvent.ID}); publishErr != nil {
		u.log.WarnContext(ctx, "publish comment thank outbox event failed", slog.Int64("outbox_id", outboxEvent.ID), slog.Any("err", publishErr))
	}
	return nil
}

func (u *TCCCommentThankUsecase) Cancel(ctx context.Context, r *contentv1.TCCCommentThank_Req) error {
	return u.branch.Execute(ctx, func(ctx context.Context) error {
		action := enum.CommentActionThank
		_, err := u.actions.TransitionStatus(ctx, &contractrepository.CommentActionRecordReq{CommentID: new(r.GetCommentId()), UserID: new(r.GetSenderUserId()), Type: &action}, enum.ContentActionStatusPending, enum.ContentActionStatusCanceled)
		return err
	})
}

// commentThankedEvent 构造评论感谢确认后发布的领域事件。
func (*TCCCommentThankUsecase) commentThankedEvent(userID, commentID int64) *commonevent.Event {
	return &commonevent.Event{Subject: commonevent.EventSubject_EVENT_SUBJECT_COMMENT_THANKED, Payload: &commonevent.Event_CommentThanked{CommentThanked: &commonevent.CommentThankedPayload{SenderId: userID, CommentId: commentID}}}
}
