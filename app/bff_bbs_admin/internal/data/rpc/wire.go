package rpc

import (
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewAdminAuthRepo,
	NewRbacAccountRepo,
	NewRbacAPIRepo,
	NewRbacAuthorizationRepo,
	NewAuthorizationRepo,
	NewRbacPermissionRepo,
	NewRbacRoleRepo,
)
