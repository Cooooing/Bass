package model

import commonenum "common/pkg/enum"

type RbacAPI struct {
	ID                    int64
	Realm                 commonenum.LoginRealm
	OperationCode         string
	Name                  string
	AuthorizationRequired bool
	Active                bool
}

type RbacAPIPage struct {
	Rows  []*RbacAPI
	Page  int64
	Size  int64
	Total int64
}
