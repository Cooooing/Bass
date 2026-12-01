package model

type RbacAuthorization struct {
	IsRoot      bool
	Roles       []*RbacRole
	Permissions []*RbacPermission
	APICodes    []string
}
