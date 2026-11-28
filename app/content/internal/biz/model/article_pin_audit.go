package model

import "time"

// ArticlePinAudit 是文章置顶版本快照。
type ArticlePinAudit struct {
	ID             int64
	ArticleID      int64
	Version        int64
	PinRank        int32
	PinnedAt       *time.Time
	Duration       *time.Duration
	PointsCost     *int64
	OperatorUserID int64
	Reason         *string
	CreatedAt      *time.Time
}
