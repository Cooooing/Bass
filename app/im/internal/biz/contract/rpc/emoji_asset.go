package rpc

import "context"

// EmojiAssetClient 校验分组引用的平台资产仍可用。
type EmojiAssetClient interface {
	ValidateAvailable(ctx context.Context, assetID int64) error
}
