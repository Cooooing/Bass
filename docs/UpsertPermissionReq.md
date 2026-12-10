

# UpsertPermissionReq

保存请求。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**id** | **String** | 权限 ID；零表示新增。 |  [optional] |
|**realm** | [**RealmEnum**](#RealmEnum) | 登录域。 |  [optional] |
|**description** | **String** | 管理员可读说明。 |  [optional] |
|**type** | **String** | 节点类型，取值为 root_menu、menu 或 button。 |  [optional] |
|**parentId** | **String** | 父节点 ID；根菜单不设置。 |  [optional] |
|**route** | **String** | realm 内唯一的前端路由或按钮权限标识。 |  [optional] |
|**icon** | **String** | 前端图标标识。 |  [optional] |
|**sort** | **Integer** | 同级排序值。 |  [optional] |
|**enabled** | **Boolean** | 是否启用；新增时未设置默认启用，修改时未设置保持现状。 |  [optional] |
|**apiIds** | **List&lt;String&gt;** | 关联 API 目录 ID。 |  [optional] |



## Enum: RealmEnum

| Name | Value |
|---- | -----|
| LOGIN_REALM_UNSPECIFIED | &quot;LOGIN_REALM_UNSPECIFIED&quot; |
| LOGIN_REALM_BBS | &quot;LOGIN_REALM_BBS&quot; |
| LOGIN_REALM_BBS_ADMIN | &quot;LOGIN_REALM_BBS_ADMIN&quot; |
| LOGIN_REALM_GAME_IDLE | &quot;LOGIN_REALM_GAME_IDLE&quot; |



