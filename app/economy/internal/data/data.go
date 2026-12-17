package data

import (
	commonClient "common/pkg/client"
	"common/proto/gen/common/v1"

	"economy/internal/config"
	"economy/internal/data/client"
	"economy/internal/data/gen"
)

func ProvideConsul(c *config.Bootstrap) *common.Consul {
	return c.GetConsul()
}

// ProvideDTMConfig 从模块启动配置中提取 DTM 配置。
func ProvideDTMConfig(c *config.Bootstrap) *common.DTM {
	return c.GetDtm()
}

func ProvideDatabase(c *config.Bootstrap) *common.Database {
	return c.GetDatabase()
}

func ProvideGenClient(c *client.EntClient) *gen.Client {
	return c.Client
}

func ProvideTCCBranchExecutor(sqlClient *commonClient.SQLClient, entClient *client.EntClient, dtm *commonClient.DTMClient) (commonClient.TCCBranchExecutor, error) {
	return commonClient.NewTCCBranchExecutor(dtm, sqlClient.DB, sqlClient.Driver, entClient.ClientFromTx)
}
