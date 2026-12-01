package rpc

import (
	"context"

	contractrpc "im/internal/biz/contract/rpc"

	"common/pkg/client/rpc"
	platformv1 "common/proto/gen/platform/v1"
)

// EmojiAssetClient 通过 Platform 验证图片资产的全局可用性。
type EmojiAssetClient struct {
	asset platformv1.PlatformAssetServiceClient
}

func NewEmojiAssetClient(client *rpc.PlatformClient) contractrpc.EmojiAssetClient {
	return &EmojiAssetClient{asset: client.Asset}
}

func (c *EmojiAssetClient) ValidateAvailable(ctx context.Context, assetID int64) error {
	_, err := c.asset.ValidateAvailableAsset(ctx, &platformv1.ValidateAvailableAsset_Req{AssetId: assetID})
	return err
}
