//go:build wireinject
// +build wireinject

package main

import (
	"bff_bbs_admin/internal/biz"
	"bff_bbs_admin/internal/config"
	"bff_bbs_admin/internal/data"
	"bff_bbs_admin/internal/server"
	"bff_bbs_admin/internal/service"
	commonv1 "common/proto/gen/common/v1"
	"log/slog"

	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
)

func wireApp(*config.Bootstrap, *commonv1.Server, *slog.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(server.ServerProviderSet, service.ServiceProviderSet, biz.BizProviderSet, data.DataProviderSet, newApp))
}
