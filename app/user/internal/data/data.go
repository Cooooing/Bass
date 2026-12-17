package data

import (
	commonClient "common/pkg/client"
	"common/proto/gen/common/v1"

	"user/internal/config"
	"user/internal/data/client"
	"user/internal/data/gen"
)

func ProvideRedis(c *config.Bootstrap) *common.Redis {
	return c.GetRedis()
}

func ProvideDatabase(c *config.Bootstrap) *common.Database {
	return c.GetDatabase()
}

func ProvideGenClient(c *client.EntClient) *gen.Client {
	return c.Client
}

func ProvideConsul(c *config.Bootstrap) *common.Consul {
	return c.GetConsul()
}

func ProvideNats(c *config.Bootstrap) *common.Nats {
	return c.GetNats()
}

func ProvideBusinessConfig(c *config.Bootstrap) *config.Business {
	return c.GetBusiness()
}

func ProvideDTMConfig(c *config.Bootstrap) *common.DTM { return c.GetDtm() }

func ProvideTCCBranchExecutor(sqlClient *commonClient.SQLClient, entClient *client.EntClient, dtm *commonClient.DTMClient) (commonClient.TCCBranchExecutor, error) {
	return commonClient.NewTCCBranchExecutor(dtm, sqlClient.DB, sqlClient.Driver, entClient.ClientFromTx)
}
