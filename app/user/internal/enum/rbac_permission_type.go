package enum

import (
	commonenum "common/pkg/enum"
	v1 "common/proto/gen/user/enum/v1"
)

type RbacPermissionType string

const (
	RbacPermissionTypeRootMenu RbacPermissionType = "root_menu" // 根菜单
	RbacPermissionTypeMenu     RbacPermissionType = "menu"      // 子菜单
	RbacPermissionTypeButton   RbacPermissionType = "button"    // 页面按钮
)

var RbacPermissionTypeMap = commonenum.NewMapping[RbacPermissionType, v1.RbacPermissionType](map[RbacPermissionType]commonenum.Entry[RbacPermissionType, v1.RbacPermissionType]{
	RbacPermissionTypeRootMenu: {Proto: v1.RbacPermissionType_RBAC_PERMISSION_TYPE_ROOT_MENU},
	RbacPermissionTypeMenu:     {Proto: v1.RbacPermissionType_RBAC_PERMISSION_TYPE_MENU},
	RbacPermissionTypeButton:   {Proto: v1.RbacPermissionType_RBAC_PERMISSION_TYPE_BUTTON},
})

func (e RbacPermissionType) String() string {
	return string(e)
}
