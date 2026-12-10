package model

type RbacPrincipal struct {
	Roles       []*RbacRole
	Permissions []*RbacPermission
	APICodes    []string
	IsRoot      bool
}

type AuthorizationOperation struct {
	OperationCode         string
	Exists                bool
	Active                bool
	AuthorizationRequired bool
}
