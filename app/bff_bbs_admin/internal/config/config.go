package config

import (
	serverconfig "common/pkg/server/config"
	commonv1 "common/proto/gen/common/v1"
)

// NewConfig 加载本模块配置，并注册可热更新配置。
func NewConfig(bootstrapPath string, path string) (*Bootstrap, *commonv1.Bootstrap, func(), error) {
	c, bootstrap, hot, cleanup, err := serverconfig.LoadConfig[*Bootstrap](bootstrapPath, path)
	if err != nil {
		return nil, nil, cleanup, err
	}
	if err := hot.BindProtoHotFields(&c.Business); err != nil {
		cleanup()
		return nil, nil, cleanup, err
	}
	return c, bootstrap, cleanup, nil
}
