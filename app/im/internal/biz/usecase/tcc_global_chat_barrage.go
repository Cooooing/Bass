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

// TCCGlobalChatBarrageUsecase 执行弹幕创建的 TCC 本地分支。
type TCCGlobalChatBarrageUsecase struct {
	barrages  contractrepository.GlobalChatBarrageRepo
	mutes     contractrepository.GlobalChatMuteRepo
	tccBranch commonclient.TCCBranchExecutor
}

type TCCGlobalChatBarrageTryReq struct {
	BarrageID  int64
	UserID     int64
	Content    string
	PointsCost int64
}

func NewTCCGlobalChatBarrageUsecase(barrages contractrepository.GlobalChatBarrageRepo, mutes contractrepository.GlobalChatMuteRepo, tccBranch commonclient.TCCBranchExecutor) *TCCGlobalChatBarrageUsecase {
	return &TCCGlobalChatBarrageUsecase{barrages: barrages, mutes: mutes, tccBranch: tccBranch}
}

func (u *TCCGlobalChatBarrageUsecase) Try(ctx context.Context, req *TCCGlobalChatBarrageTryReq) error {
	if req.BarrageID <= 0 || req.UserID <= 0 || req.Content == "" || req.PointsCost <= 0 {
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
		existing, err := u.barrages.Get(ctx, &contractrepository.GlobalChatBarrageReq{ID: &req.BarrageID})
		if err != nil {
			return err
		}
		if existing != nil {
			if existing.UserID != req.UserID || existing.Content != req.Content || existing.PointsCost != req.PointsCost {
				return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_CONFLICT)
			}
			return nil
		}
		_, err = u.barrages.CreatePending(ctx, &model.GlobalChatBarrage{
			ID:         req.BarrageID,
			UserID:     req.UserID,
			Content:    req.Content,
			PointsCost: req.PointsCost,
		})
		return err
	})
}

func (u *TCCGlobalChatBarrageUsecase) Confirm(ctx context.Context, barrageID int64) error {
	if barrageID <= 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return u.tccBranch.Execute(ctx, func(ctx context.Context) error {
		_, err := u.barrages.Publish(ctx, barrageID)
		return err
	})
}

func (u *TCCGlobalChatBarrageUsecase) Cancel(ctx context.Context, barrageID int64) error {
	if barrageID <= 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return u.tccBranch.Execute(ctx, func(ctx context.Context) error {
		return u.barrages.Cancel(ctx, barrageID)
	})
}
