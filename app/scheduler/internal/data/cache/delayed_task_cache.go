package cache

import (
	commonclient "common/pkg/client"
	"context"
	"encoding/json"
	"errors"
	"time"

	contractcache "scheduler/internal/biz/contract/cache"

	"scheduler/internal/biz/model"

	"github.com/redis/go-redis/v9"
)

type DelayedTaskCacheRepo struct {
	redis *commonclient.RedisClient
	key   string
	ttl   time.Duration
}

func NewDelayedTaskCacheRepo(redisClient *commonclient.RedisClient) contractcache.DelayedTaskCacheRepo {
	return &DelayedTaskCacheRepo{redis: redisClient, key: "scheduler:delayed_task:definitions", ttl: 24 * time.Hour}
}

func (r *DelayedTaskCacheRepo) GetDelayedTask(ctx context.Context, handlerName string) (*model.DelayedTask, error) {
	value, err := r.redis.Client.HGet(ctx, r.key, handlerName).Result()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row := &model.DelayedTask{}
	if err = json.Unmarshal([]byte(value), row); err != nil {
		return nil, err
	}
	if row.Timeout <= 0 {
		_ = r.redis.Client.HDel(ctx, r.key, handlerName).Err()
		return nil, nil
	}
	return row, nil
}

func (r *DelayedTaskCacheRepo) SetDelayedTask(ctx context.Context, row *model.DelayedTask) error {
	data, err := json.Marshal(row)
	if err != nil {
		return err
	}
	if err = r.redis.Client.HSet(ctx, r.key, row.HandlerName.String(), data).Err(); err != nil {
		return err
	}
	return r.redis.Client.Expire(ctx, r.key, r.ttl).Err()
}

func (r *DelayedTaskCacheRepo) DeleteDelayedTask(ctx context.Context, handlerName string) error {
	return r.redis.Client.HDel(ctx, r.key, handlerName).Err()
}
