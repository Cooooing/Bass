package usecase

import (
	"context"
	"time"

	contractrepository "im/internal/biz/contract/repository"

	"common/pkg/apperror"
	commonclient "common/pkg/client"
	cerrors "common/proto/gen/common/errors/v1"

	"im/internal/biz/model"
)

// TCCGlobalChatTopicUsecase 执行全局聊天室话题设置的 TCC 分支操作。
type TCCGlobalChatTopicUsecase struct {
	topics    contractrepository.GlobalChatTopicRepo
	mutes     contractrepository.GlobalChatMuteRepo
	tccBranch commonclient.TCCBranchExecutor
}

type TCCGlobalChatTopicTryReq struct {
	TopicID    int64
	UserID     int64
	Content    string
	PointsCost int64
}

func NewTCCGlobalChatTopicUsecase(topics contractrepository.GlobalChatTopicRepo, mutes contractrepository.GlobalChatMuteRepo, tccBranch commonclient.TCCBranchExecutor) *TCCGlobalChatTopicUsecase {
	return &TCCGlobalChatTopicUsecase{topics: topics, mutes: mutes, tccBranch: tccBranch}
}

func (u *TCCGlobalChatTopicUsecase) Try(ctx context.Context, req *TCCGlobalChatTopicTryReq) error {
	if req.TopicID <= 0 || req.UserID <= 0 || req.Content == "" || req.PointsCost <= 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return u.tccBranch.Execute(ctx, func(ctx context.Context) error {
		mute, err := u.mutes.Get(ctx, &contractrepository.GlobalChatMuteReq{UserID: &req.UserID})
		if err != nil {
			return err
		}
		if mute != nil && mute.MutedUntil.After(time.Now()) {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RBAC_PERMISSION_DENIED)
		}
		existing, err := u.topics.Get(ctx, &contractrepository.GlobalChatTopicReq{ID: &req.TopicID})
		if err != nil {
			return err
		}
		if existing != nil {
			if existing.UserID != req.UserID || existing.Content != req.Content || existing.PointsCost != req.PointsCost {
				return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_CONFLICT)
			}
			return nil
		}
		_, err = u.topics.CreatePending(ctx, &model.GlobalChatTopic{ID: req.TopicID, UserID: req.UserID, Content: req.Content, PointsCost: req.PointsCost})
		return err
	})
}

func (u *TCCGlobalChatTopicUsecase) Confirm(ctx context.Context, topicID int64) error {
	if topicID <= 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return u.tccBranch.Execute(ctx, func(ctx context.Context) error {
		_, err := u.topics.Publish(ctx, topicID)
		return err
	})
}

func (u *TCCGlobalChatTopicUsecase) Cancel(ctx context.Context, topicID int64) error {
	if topicID <= 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return u.tccBranch.Execute(ctx, func(ctx context.Context) error {
		return u.topics.Cancel(ctx, topicID)
	})
}
