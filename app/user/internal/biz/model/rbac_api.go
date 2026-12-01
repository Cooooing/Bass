package model

import (
	commonenum "common/pkg/enum"
	"time"
)

type RbacAPI struct {
	ID                    int64
	Realm                 commonenum.LoginRealm
	OperationCode         string
	Name                  string
	AuthorizationRequired bool
	Active                bool
	CreatedAt             *time.Time
	UpdatedAt             *time.Time
}
