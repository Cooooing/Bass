package model

type RbacPrincipal struct {
	Roles       []*RbacRole
	Permissions []*RbacPermission
}
