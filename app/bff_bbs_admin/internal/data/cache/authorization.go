package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	commonclient "common/pkg/client"

	contractcache "bff_bbs_admin/internal/biz/contract/cache"
	"bff_bbs_admin/internal/biz/model"

	"github.com/redis/go-redis/v9"
)

var _ contractcache.AuthorizationCacheRepo = (*AuthorizationCacheRepo)(nil)

type AuthorizationCacheRepo struct {
	redis        *commonclient.RedisClient
	key          string
	rootRolesKey string
}

func NewAuthorizationCacheRepo(redisClient *commonclient.RedisClient) contractcache.AuthorizationCacheRepo {
	return &AuthorizationCacheRepo{redis: redisClient, key: "bff_bbs_admin:authorization:operations", rootRolesKey: "bff_bbs_admin:authorization:root_roles"}
}

func (r *AuthorizationCacheRepo) GetOperation(ctx context.Context, requestOperation string) (*model.AuthorizationOperation, bool, error) {
	if requestOperation == "" {
		return nil, false, fmt.Errorf("operation code is required")
	}
	value, err := r.redis.Client.HGet(ctx, r.key, requestOperation).Result()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	row := &model.AuthorizationOperation{}
	if err = json.Unmarshal([]byte(value), row); err != nil {
		if deleteErr := r.redis.Client.HDel(ctx, r.key, requestOperation).Err(); deleteErr != nil {
			return nil, false, errors.Join(err, deleteErr)
		}
		return nil, false, nil
	}
	return row, true, nil
}

func (r *AuthorizationCacheRepo) SetOperation(ctx context.Context, requestOperation string, row *model.AuthorizationOperation, ttl time.Duration) error {
	if row == nil || requestOperation == "" || ttl <= 0 {
		return nil
	}
	value, err := json.Marshal(row)
	if err != nil {
		return err
	}
	var expiration *redis.IntSliceCmd
	_, err = r.redis.Client.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.HSet(ctx, r.key, requestOperation, value)
		expiration = pipe.HExpire(ctx, r.key, ttl, requestOperation)
		return nil
	})
	if err != nil {
		return err
	}
	results := expiration.Val()
	if len(results) != 1 || results[0] != 1 {
		return fmt.Errorf("set authorization operation cache expiration: unexpected Redis result %v", results)
	}
	return nil
}

func (r *AuthorizationCacheRepo) GetRootRole(ctx context.Context, roleName string, userID int64) (bool, bool, error) {
	if roleName == "" || userID <= 0 {
		return false, false, fmt.Errorf("root role name and user id are required")
	}
	field := fmt.Sprintf("%s:%d", roleName, userID)
	value, err := r.redis.Client.HGet(ctx, r.rootRolesKey, field).Result()
	if errors.Is(err, redis.Nil) {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	switch value {
	case "1":
		return true, true, nil
	case "0":
		return false, true, nil
	default:
		if deleteErr := r.redis.Client.HDel(ctx, r.rootRolesKey, field).Err(); deleteErr != nil {
			return false, false, errors.Join(fmt.Errorf("invalid cached root role value %q", value), deleteErr)
		}
		return false, false, nil
	}
}

func (r *AuthorizationCacheRepo) SetRootRole(ctx context.Context, roleName string, userID int64, isRoot bool, ttl time.Duration) error {
	if roleName == "" || userID <= 0 || ttl <= 0 {
		return nil
	}
	value := "0"
	if isRoot {
		value = "1"
	}
	field := fmt.Sprintf("%s:%d", roleName, userID)
	var expiration *redis.IntSliceCmd
	_, err := r.redis.Client.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.HSet(ctx, r.rootRolesKey, field, value)
		expiration = pipe.HExpire(ctx, r.rootRolesKey, ttl, field)
		return nil
	})
	if err != nil {
		return err
	}
	results := expiration.Val()
	if len(results) != 1 || results[0] != 1 {
		return fmt.Errorf("set root role cache expiration: unexpected Redis result %v", results)
	}
	return nil
}

func (r *AuthorizationCacheRepo) DeleteRootRole(ctx context.Context, roleName string, userID int64) error {
	if roleName == "" || userID <= 0 {
		return fmt.Errorf("root role name and user id are required")
	}
	field := fmt.Sprintf("%s:%d", roleName, userID)
	return r.redis.Client.HDel(ctx, r.rootRolesKey, field).Err()
}

func (r *AuthorizationCacheRepo) DeleteOperations(ctx context.Context) error {
	return r.redis.Client.Del(ctx, r.key).Err()
}
