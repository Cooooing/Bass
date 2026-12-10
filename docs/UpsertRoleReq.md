

# UpsertRoleReq

保存请求。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**id** | **String** | 角色 ID；零表示新增。 |  [optional] |
|**realm** | [**RealmEnum**](#RealmEnum) | 登录域。 |  [optional] |
|**name** | **String** | 角色名称。 |  [optional] |
|**description** | **String** | 角色说明。 |  [optional] |
|**enabled** | **Boolean** | 是否启用；新增时未设置默认启用，修改时未设置保持现状。 |  [optional] |



## Enum: RealmEnum

| Name | Value |
|---- | -----|
| LOGIN_REALM_UNSPECIFIED | &quot;LOGIN_REALM_UNSPECIFIED&quot; |
| LOGIN_REALM_BBS | &quot;LOGIN_REALM_BBS&quot; |
| LOGIN_REALM_BBS_ADMIN | &quot;LOGIN_REALM_BBS_ADMIN&quot; |
| LOGIN_REALM_GAME_IDLE | &quot;LOGIN_REALM_GAME_IDLE&quot; |



