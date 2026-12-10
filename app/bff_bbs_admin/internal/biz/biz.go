package biz

import (
	"bff_bbs_admin/internal/biz/usecase"

	"github.com/google/wire"
)

var BizProviderSet = wire.NewSet(
	usecase.NewAdminAuthUsecase,
	usecase.NewRbacAccountUsecase,
	usecase.NewRbacAPIUsecase,
	usecase.NewRbacRoleUsecase,
	usecase.NewRbacPermissionUsecase,
	usecase.NewRbacAuthorizationUsecase,
	usecase.NewAuthorizationUsecase,
	usecase.NewAdminRbacInitializationUsecase,
)
