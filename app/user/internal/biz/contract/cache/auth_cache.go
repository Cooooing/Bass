package cache

import (
	commonenum "common/pkg/enum"
	"context"
	"time"

	"user/internal/biz/model"
	"user/internal/enum"
)

type AuthCacheRepo interface {
	SaveCode(ctx context.Context, code *model.VerificationCode, ttl time.Duration) error
	GetCode(ctx context.Context, req *VerificationCodeKeyReq) (*model.VerificationCode, error)
	ConsumeCode(ctx context.Context, req *VerificationCodeKeyReq, code string) (bool, error)
	IncrCodeAttempts(ctx context.Context, req *VerificationCodeKeyReq) (int64, error)
	DeleteCode(ctx context.Context, req *VerificationCodeKeyReq) error

	SaveSession(ctx context.Context, session *model.RefreshSession, ttl time.Duration, maxSessions int) error
	GetSession(ctx context.Context, realm commonenum.LoginRealm, sessionID string) (*model.RefreshSession, error)
	TouchSession(ctx context.Context, session *model.RefreshSession, ttl time.Duration) error
	RotateSessionJTI(ctx context.Context, realm commonenum.LoginRealm, sessionID string, oldJTI string, newJTI string, lastSeenAt *time.Time, ttl time.Duration) (bool, error)
	DeleteSession(ctx context.Context, realm commonenum.LoginRealm, userID int64, sessionID string) error
	DeleteUserSessions(ctx context.Context, userID int64) error

	SaveAdminAuthorization(ctx context.Context, realm commonenum.LoginRealm, userID int64, authorization *model.RbacAuthorization, ttl time.Duration) error
	GetAdminAuthorization(ctx context.Context, realm commonenum.LoginRealm, userID int64) (*model.RbacAuthorization, bool, error)
	DeleteAdminAuthorization(ctx context.Context, realm commonenum.LoginRealm, userID int64) error
	DeleteAllAdminAuthorizations(ctx context.Context, realm commonenum.LoginRealm) error
	DeleteUserAdminAuthorizations(ctx context.Context, userID int64) error
}

type VerificationCodeKeyReq struct {
	Type    enum.VerificationType
	Purpose enum.VerificationPurpose
	Account string
	UserID  *int64
}
