package storage

import (
	"fmt"

	contractstorage "platform/internal/biz/contract/storage"

	"platform/internal/config"
	"platform/internal/data/storage/minio"
	"platform/internal/data/storage/qiniu"
	"platform/internal/enum"

	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	ProvideStorageClient,
)

func ProvideStorageClient(conf *config.Bootstrap) (contractstorage.StorageClient, error) {
	provider := conf.GetBusiness().GetOss().GetProvider()
	switch provider {
	case enum.AssetProviderMinio.String():
		return minio.NewMinio(conf)
	case enum.AssetProviderQiniu.String():
		return qiniu.NewQiniu(conf), nil
	default:
		return nil, fmt.Errorf("unsupported object storage provider: %s", provider)
	}
}
