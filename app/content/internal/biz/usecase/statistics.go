package usecase

import (
	"context"
	"time"

	contractrepository "content/internal/biz/contract/repository"

	"common/pkg/apperror"
	cerrors "common/proto/gen/common/errors/v1"

	"content/internal/biz/model"
	"content/internal/enum"
)

// StatisticsUsecase 提供内容领域的内部批量事实统计。
type StatisticsUsecase struct {
	repo contractrepository.StatisticsRepo
}

// NewStatisticsUsecase 创建内容统计用例。
func NewStatisticsUsecase(repo contractrepository.StatisticsRepo) *StatisticsUsecase {
	return &StatisticsUsecase{repo: repo}
}

// BatchCountUserBehaviors 返回指定账号在时间窗口内的内容原始行为数量。
func (u *StatisticsUsecase) BatchCountUserBehaviors(ctx context.Context, req *BatchCountUserBehaviorsReq) ([]*model.UserBehaviorCount, error) {
	if req == nil || len(req.UserIDs) == 0 || !req.End.After(req.Start) || len(req.ActionStatuses) == 0 {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return u.repo.BatchCountUserBehaviors(ctx, &contractrepository.BatchCountUserBehaviorsReq{UserIDs: req.UserIDs, Start: req.Start, End: req.End, Statuses: req.ActionStatuses})
}

type BatchCountUserBehaviorsReq struct {
	UserIDs        []int64
	Start          time.Time
	End            time.Time
	ActionStatuses []enum.ContentActionStatus
}
