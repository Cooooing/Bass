package schema

import (
	"common/pkg/constant"
	commonenum "common/pkg/enum"
	utilent "common/pkg/util/ent"

	"user/internal/enum"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// RbacPermission 定义管理端可配置的 UI 权限节点。
type RbacPermission struct {
	ent.Schema
}

func (RbacPermission) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{
		Table: constant.TablePrefixUser.String() + "rbac_permissions",
	}, entsql.WithComments(true)}
}

func (RbacPermission) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable().Unique(),
		field.Enum("realm").Values(commonenum.LoginRealmMap.EnumValues()...).Comment("权限登录域"),
		field.String("code").Comment("权限编码").MaxLen(128).NotEmpty(),
		field.String("name").Comment("权限名称").MaxLen(128).NotEmpty(),
		field.Enum("type").Values(enum.RbacPermissionTypeMap.EnumValues()...).Comment("权限节点类型"),
		field.Int64("parent_id").Comment("父权限 ID，根菜单为空").Optional().Nillable(),
		field.String("route").Comment("前端路由").MaxLen(512).Optional().Nillable(),
		field.String("icon").Comment("前端图标标识").MaxLen(128).Optional().Nillable(),
		field.Int("sort").Comment("同级排序值").Default(0),
		field.Bool("enabled").Comment("是否启用").Default(true),
		field.Int64("created_by").Comment("创建操作人账号 ID").Optional().Nillable(),
		field.Int64("updated_by").Comment("最后更新操作人账号 ID").Optional().Nillable(),
	}
}

func (RbacPermission) Mixin() []ent.Mixin {
	return []ent.Mixin{
		utilent.TimeAuditMixin{},
	}
}

func (RbacPermission) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("realm", "code").Unique().StorageKey("user_rbac_permissions_realm_code_unique"),
		index.Fields("realm", "parent_id", "sort").StorageKey("user_rbac_permissions_realm_parent_sort_idx"),
		index.Fields("realm", "enabled", "type").StorageKey("user_rbac_permissions_realm_enabled_type_idx"),
	}
}

func (RbacPermission) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("roles", RbacRole.Type).Ref("permissions"),
		edge.To("apis", RbacAPI.Type).StorageKey(
			edge.Table(constant.TablePrefixUser.String()+"rbac_permission_apis"),
			edge.Columns("permission_id", "api_id"),
		),
	}
}
