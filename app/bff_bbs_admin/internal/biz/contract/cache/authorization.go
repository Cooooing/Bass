package cache

import (
	"context"
	"time"

	"bff_bbs_admin/internal/biz/model"
)

type AuthorizationCacheRepo interface {
	GetOperation(ctx context.Context, requestOperation string) (*model.AuthorizationOperation, bool, error)
	SetOperation(ctx context.Context, requestOperation string, row *model.AuthorizationOperation, ttl time.Duration) error
	GetRootRole(ctx context.Context, roleName string, userID int64) (bool, bool, error)
	SetRootRole(ctx context.Context, roleName string, userID int64, isRoot bool, ttl time.Duration) error
	DeleteRootRole(ctx context.Context, roleName string, userID int64) error
	DeleteOperations(ctx context.Context) error
}
