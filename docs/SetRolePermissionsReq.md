

# SetRolePermissionsReq

替换请求。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**roleId** | **String** | 角色 ID。 |  [optional] |
|**realm** | [**RealmEnum**](#RealmEnum) | 登录域。 |  [optional] |
|**permissionIds** | **List&lt;String&gt;** | 完整权限 ID 集合。 |  [optional] |



## Enum: RealmEnum

| Name | Value |
|---- | -----|
| LOGIN_REALM_UNSPECIFIED | &quot;LOGIN_REALM_UNSPECIFIED&quot; |
| LOGIN_REALM_BBS | &quot;LOGIN_REALM_BBS&quot; |
| LOGIN_REALM_BBS_ADMIN | &quot;LOGIN_REALM_BBS_ADMIN&quot; |
| LOGIN_REALM_GAME_IDLE | &quot;LOGIN_REALM_GAME_IDLE&quot; |



