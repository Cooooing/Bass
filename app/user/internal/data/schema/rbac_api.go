package schema

import (
	"common/pkg/constant"
	commonenum "common/pkg/enum"
	utilent "common/pkg/util/ent"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// RbacAPI 定义管理 BFF 同步的 HTTP operation 目录。
type RbacAPI struct {
	ent.Schema
}

func (RbacAPI) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{
		Table: constant.TablePrefixUser.String() + "rbac_apis",
	}, entsql.WithComments(true)}
}

func (RbacAPI) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable().Unique(),
		field.Enum("realm").Values(commonenum.LoginRealmMap.EnumValues()...).Comment("权限登录域"),
		field.String("operation_code").Comment("BFF operation 编码").MaxLen(192).NotEmpty(),
		field.String("name").Comment("API 名称").MaxLen(128).NotEmpty(),
		field.Bool("authorization_required").Comment("是否需要角色权限授权").Default(true),
		field.Bool("active").Comment("是否由当前 BFF 版本启用").Default(true),
	}
}

func (RbacAPI) Mixin() []ent.Mixin {
	return []ent.Mixin{utilent.TimeAuditMixin{}}
}

func (RbacAPI) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("realm", "operation_code").Unique().StorageKey("user_rbac_apis_realm_operation_code_unique"),
		index.Fields("realm", "active", "authorization_required").StorageKey("user_rbac_apis_realm_active_authorization_required_idx"),
	}
}

func (RbacAPI) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("permissions", RbacPermission.Type).Ref("apis"),
	}
}
