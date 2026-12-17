package data

import (
	"common/proto/gen/common/v1"

	contractrepository "game_idle/internal/biz/contract/repository"

	"game_idle/internal/config"
	"game_idle/internal/data/client"
	"game_idle/internal/data/gen"
	"game_idle/internal/data/repository"
)

func ProvideTimeWheel(c *config.Bootstrap) *common.TimeWheel {
	return c.GetBusiness().GetTimewheel()
}

func ProvideDatabase(c *config.Bootstrap) *common.Database {
	return c.GetDatabase()
}

func ProvideGenClient(c *client.EntClient) *gen.Client {
	return c.Client
}

func ProvideCharacterStateRepo(cache *repository.CharacterStateCache) contractrepository.CharacterStateRepo {
	return cache
}

func ProvideNats(c *config.Bootstrap) *common.Nats {
	return c.GetNats()
}

func ProvideConsul(c *config.Bootstrap) *common.Consul {
	return c.GetConsul()
}
