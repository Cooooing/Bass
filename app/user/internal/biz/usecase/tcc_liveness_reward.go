package usecase

import (
	"context"
	"time"

	contractrepository "user/internal/biz/contract/repository"

	"common/pkg/apperror"
	commonclient "common/pkg/client"
	cerrors "common/proto/gen/common/errors/v1"
	userv1 "common/proto/gen/user/v1"

	"user/internal/enum"
)

// TCCLivenessRewardUsecase 执行活跃奖励领取的本地 TCC 分支。
type TCCLivenessRewardUsecase struct {
	records contractrepository.LivenessRecordRepo
	branch  commonclient.TCCBranchExecutor
}

// NewTCCLivenessRewardUsecase 创建活跃奖励 TCC 分支用例。
func NewTCCLivenessRewardUsecase(records contractrepository.LivenessRecordRepo, branch commonclient.TCCBranchExecutor) *TCCLivenessRewardUsecase {
	return &TCCLivenessRewardUsecase{records: records, branch: branch}
}

// Try 将未领取奖励预留为领取中。
func (u *TCCLivenessRewardUsecase) Try(ctx context.Context, req *userv1.TCCLivenessReward_Req) error {
	return u.branch.Execute(ctx, func(ctx context.Context) error {
		if req.GetUserId() <= 0 || req.GetDate() == nil {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
		date := req.GetDate().AsTime()
		row, err := u.records.Get(ctx, &contractrepository.LivenessRecordReq{UserID: new(req.GetUserId()), Date: &date})
		if err != nil {
			return err
		}
		if row == nil || row.Score <= 0 || (row.RewardStatus != enum.LivenessRewardStatusUnclaimed && row.RewardStatus != enum.LivenessRewardStatusCanceled) {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_CONFLICT)
		}
		_, err = u.records.UpdateRewardStatus(ctx, row.ID, enum.LivenessRewardStatusPending, nil)
		return err
	})
}

// Confirm 将预留奖励标记为已领取。
func (u *TCCLivenessRewardUsecase) Confirm(ctx context.Context, req *userv1.TCCLivenessReward_Req) error {
	return u.branch.Execute(ctx, func(ctx context.Context) error {
		date := req.GetDate().AsTime()
		row, err := u.records.Get(ctx, &contractrepository.LivenessRecordReq{UserID: new(req.GetUserId()), Date: &date})
		if err != nil {
			return err
		}
		if row == nil || row.RewardStatus == enum.LivenessRewardStatusCanceled {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_CONFLICT)
		}
		if row.RewardStatus == enum.LivenessRewardStatusCompleted {
			return nil
		}
		now := time.Now()
		_, err = u.records.UpdateRewardStatus(ctx, row.ID, enum.LivenessRewardStatusCompleted, &now)
		return err
	})
}

// Cancel 释放领取中状态，以便后续请求重新领取。
func (u *TCCLivenessRewardUsecase) Cancel(ctx context.Context, req *userv1.TCCLivenessReward_Req) error {
	return u.branch.Execute(ctx, func(ctx context.Context) error {
		date := req.GetDate().AsTime()
		row, err := u.records.Get(ctx, &contractrepository.LivenessRecordReq{UserID: new(req.GetUserId()), Date: &date})
		if err != nil {
			return err
		}
		if row == nil {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_CONFLICT)
		}
		if row.RewardStatus == enum.LivenessRewardStatusCanceled || row.RewardStatus == enum.LivenessRewardStatusCompleted {
			return nil
		}
		_, err = u.records.UpdateRewardStatus(ctx, row.ID, enum.LivenessRewardStatusCanceled, nil)
		return err
	})
}
