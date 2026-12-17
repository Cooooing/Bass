package cache

import (
	"context"
	"fmt"
	"strconv"
	"time"

	commonclient "common/pkg/client"

	contractcache "scheduler/internal/biz/contract/cache"
)

type ScheduledTaskVersionCache struct {
	redisClient *commonclient.RedisClient
}

func NewScheduledTaskVersionCache(redisClient *commonclient.RedisClient) contractcache.ScheduledTaskVersionCache {
	return &ScheduledTaskVersionCache{redisClient: redisClient}
}

func (c *ScheduledTaskVersionCache) Get(ctx context.Context, taskID int64) (int64, bool, error) {
	value, err := c.redisClient.Client.Get(ctx, fmt.Sprintf("scheduler:scheduled-task:%d:version", taskID)).Result()
	if err != nil {
		return 0, false, err
	}
	version, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, false, err
	}
	return version, true, nil
}

func (c *ScheduledTaskVersionCache) Set(ctx context.Context, taskID int64, version int64) error {
	if taskID <= 0 || version <= 0 {
		return fmt.Errorf("scheduled task version cache identity is invalid")
	}
	const setLatestVersion = `
local current = tonumber(redis.call("GET", KEYS[1]) or "0")
local incoming = tonumber(ARGV[1])
if incoming > current then
  redis.call("SET", KEYS[1], ARGV[1], "EX", ARGV[2])
end
return 1
`
	return c.redisClient.Client.Eval(ctx, setLatestVersion, []string{fmt.Sprintf("scheduler:scheduled-task:%d:version", taskID)}, strconv.FormatInt(version, 10), int64((5*time.Minute)/time.Second)).Err()
}

func (c *ScheduledTaskVersionCache) Delete(ctx context.Context, taskID int64) error {
	if taskID <= 0 {
		return fmt.Errorf("scheduled task version cache identity is invalid")
	}
	return c.redisClient.Client.Del(ctx, fmt.Sprintf("scheduler:scheduled-task:%d:version", taskID)).Err()
}
