package cache

import "context"

type ScheduledTaskVersionCache interface {
	Get(ctx context.Context, taskID int64) (int64, bool, error)
	Set(ctx context.Context, taskID int64, version int64) error
	Delete(ctx context.Context, taskID int64) error
}
