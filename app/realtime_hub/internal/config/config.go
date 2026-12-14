package config

import (
	serverconfig "common/pkg/server/config"
	"common/proto/gen/common/v1"
)

func NewConfig(bootstrapPath, path string) (*Bootstrap, *common.Bootstrap, func(), error) {
	config, bootstrap, hot, cleanup, err := serverconfig.LoadConfig[*Bootstrap](bootstrapPath, path)
	if err != nil {
		return nil, nil, cleanup, err
	}
	if err := hot.BindProtoHotFields(&config.Business); err != nil {
		cleanup()
		return nil, nil, cleanup, err
	}
	return config, bootstrap, cleanup, nil
}
