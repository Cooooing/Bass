package repository

import (
	"context"
	"time"

	"content/internal/biz/model"
	"content/internal/enum"
)

// StatisticsRepo 批量读取内容领域的原始行为数量。
type StatisticsRepo interface {
	BatchCountUserBehaviors(ctx context.Context, req *BatchCountUserBehaviorsReq) ([]*model.UserBehaviorCount, error)
}

type BatchCountUserBehaviorsReq struct {
	UserIDs  []int64
	Start    time.Time
	End      time.Time
	Statuses []enum.ContentActionStatus
}
