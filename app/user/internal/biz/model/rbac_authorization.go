package model

type RbacAuthorization struct {
	Roles       []*RbacRole
	Permissions []*RbacPermission
	APICodes    []string
}
