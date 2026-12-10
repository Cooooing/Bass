

# Permission

Permission 表示管理端 UI 权限节点。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**id** | **String** | 权限 ID。 |  [optional] |
|**realm** | [**RealmEnum**](#RealmEnum) | 登录域。 |  [optional] |
|**description** | **String** | 管理员可读说明。 |  [optional] |
|**type** | **String** | 节点类型，取值为 root_menu、menu 或 button。 |  [optional] |
|**parentId** | **String** | 父节点 ID；根菜单不设置。 |  [optional] |
|**route** | **String** | realm 内唯一的前端路由或按钮权限标识。 |  [optional] |
|**icon** | **String** | 前端图标标识。 |  [optional] |
|**sort** | **Integer** | 同级排序值。 |  [optional] |
|**enabled** | **Boolean** | 是否启用。 |  [optional] |
|**apiIds** | **List&lt;String&gt;** | 关联 API 目录 ID。 |  [optional] |
|**createdBy** | [**AccountReference**](AccountReference.md) | 创建人账号。 |  [optional] |
|**updatedBy** | [**AccountReference**](AccountReference.md) | 最后更新人账号。 |  [optional] |
|**createdAt** | **OffsetDateTime** | 创建时间。 |  [optional] |
|**updatedAt** | **OffsetDateTime** | 更新时间。 |  [optional] |
|**children** | [**List&lt;Permission&gt;**](Permission.md) | 子权限节点，按同级排序值升序排列。 |  [optional] |



## Enum: RealmEnum

| Name | Value |
|---- | -----|
| LOGIN_REALM_UNSPECIFIED | &quot;LOGIN_REALM_UNSPECIFIED&quot; |
| LOGIN_REALM_BBS | &quot;LOGIN_REALM_BBS&quot; |
| LOGIN_REALM_BBS_ADMIN | &quot;LOGIN_REALM_BBS_ADMIN&quot; |
| LOGIN_REALM_GAME_IDLE | &quot;LOGIN_REALM_GAME_IDLE&quot; |



