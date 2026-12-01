package model

import "time"

type TokenPair struct {
	AccessToken           string
	RefreshToken          string
	AccessTokenExpiresAt  *time.Time
	RefreshTokenExpiresAt *time.Time
	SessionExpiresAt      *time.Time
}

// Avatar 是管理账号默认头像的二进制响应。
type Avatar struct {
	Data        []byte
	ContentType string
}
