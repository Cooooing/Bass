

# Role

Role 表示管理端角色。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**id** | **String** | 角色 ID。 |  [optional] |
|**realm** | [**RealmEnum**](#RealmEnum) | 登录域。 |  [optional] |
|**name** | **String** | 角色名称。 |  [optional] |
|**description** | **String** | 角色说明。 |  [optional] |
|**enabled** | **Boolean** | 是否启用。 |  [optional] |
|**permissionIds** | **List&lt;String&gt;** | 已绑定的 UI 权限 ID。 |  [optional] |
|**createdBy** | [**AccountReference**](AccountReference.md) | 创建人账号。 |  [optional] |
|**updatedBy** | [**AccountReference**](AccountReference.md) | 最后更新人账号。 |  [optional] |
|**createdAt** | **OffsetDateTime** | 创建时间。 |  [optional] |
|**updatedAt** | **OffsetDateTime** | 更新时间。 |  [optional] |



## Enum: RealmEnum

| Name | Value |
|---- | -----|
| LOGIN_REALM_UNSPECIFIED | &quot;LOGIN_REALM_UNSPECIFIED&quot; |
| LOGIN_REALM_BBS | &quot;LOGIN_REALM_BBS&quot; |
| LOGIN_REALM_BBS_ADMIN | &quot;LOGIN_REALM_BBS_ADMIN&quot; |
| LOGIN_REALM_GAME_IDLE | &quot;LOGIN_REALM_GAME_IDLE&quot; |



