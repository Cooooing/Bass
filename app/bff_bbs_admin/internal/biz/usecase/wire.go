package usecase

import "github.com/google/wire"

var ProviderSet = wire.NewSet(
	NewAdminAuthUsecase, NewAdminRbacInitializationUsecase, NewAuthorizationUsecase,
	NewRbacAccountUsecase, NewRbacAPIUsecase, NewRbacAuthorizationUsecase,
	NewRbacPermissionUsecase, NewRbacRoleUsecase,
)
