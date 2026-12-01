package rpc

import (
	"common/pkg/client/rpc"
	platformv1 "common/proto/gen/platform/v1"
	"context"

	contractrpc "bff_bbs/internal/biz/contract/rpc"
)

var _ contractrpc.AssetClient = (*AssetClient)(nil)

type AssetClient struct {
	platformClient *rpc.PlatformClient
}

func NewAssetClient(platformClient *rpc.PlatformClient) contractrpc.AssetClient {
	return &AssetClient{platformClient: platformClient}
}

func (r *AssetClient) Get(ctx context.Context, assetID int64) (*contractrpc.Asset, error) {
	if assetID <= 0 || r.platformClient == nil {
		return nil, nil
	}
	reply, err := r.platformClient.Asset.ResolvePublicAssets(ctx, &platformv1.ResolvePublicAssets_Req{AssetIds: []int64{assetID}})
	if err != nil {
		return nil, err
	}
	url := reply.GetUrls()[assetID]
	if url == "" {
		return nil, nil
	}
	return &contractrpc.Asset{ID: assetID, URL: url}, nil
}

func (r *AssetClient) Map(ctx context.Context, req *contractrpc.AssetGetReq) (map[int64]*contractrpc.Asset, error) {
	if req == nil || len(req.IDs) == 0 || r.platformClient == nil {
		return map[int64]*contractrpc.Asset{}, nil
	}
	reply, err := r.platformClient.Asset.ResolvePublicAssets(ctx, &platformv1.ResolvePublicAssets_Req{AssetIds: req.IDs})
	if err != nil {
		return nil, err
	}
	out := make(map[int64]*contractrpc.Asset, len(reply.GetUrls()))
	for assetID, url := range reply.GetUrls() {
		if url == "" {
			continue
		}
		out[assetID] = &contractrpc.Asset{ID: assetID, URL: url}
	}
	return out, nil
}

func (r *AssetClient) PrepareDirectUpload(ctx context.Context, req *contractrpc.PrepareDirectAssetUploadReq) (*contractrpc.PrepareDirectAssetUploadResp, error) {
	reply, err := r.platformClient.Asset.PrepareDirectAssetUpload(ctx, &platformv1.PrepareDirectAssetUpload_Req{
		Hash:           req.Hash,
		MimeType:       req.MimeType,
		Size:           req.Size,
		UploadByUserId: req.UploadByID,
	})
	if err != nil {
		return nil, err
	}
	return &contractrpc.PrepareDirectAssetUploadResp{AssetID: reply.AssetId, UploadURL: reply.GetUploadUrl(), FormFields: reply.GetFormFields()}, nil
}

func (r *AssetClient) GetAvailableByHash(ctx context.Context, hash string) (*contractrpc.Asset, error) {
	reply, err := r.platformClient.Asset.GetAvailableAssetByHash(ctx, &platformv1.GetAvailableAssetByHash_Req{Hash: hash})
	if err != nil {
		return nil, err
	}
	if reply.GetAsset() == nil {
		return nil, nil
	}
	return &contractrpc.Asset{
		ID:       reply.GetAsset().GetId(),
		URL:      reply.GetAsset().GetUrl(),
		MimeType: reply.GetAsset().GetMimeType(),
		Size:     reply.GetAsset().GetSize(),
	}, nil
}

func (r *AssetClient) ValidateAvailable(ctx context.Context, assetID int64) error {
	_, err := r.platformClient.Asset.ValidateAvailableAsset(ctx, &platformv1.ValidateAvailableAsset_Req{AssetId: assetID})
	return err
}
