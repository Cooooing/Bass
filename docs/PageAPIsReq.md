

# PageAPIsReq

查询请求。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**page** | [**PageReq**](PageReq.md) | 分页参数。 |  [optional] |
|**realm** | [**RealmEnum**](#RealmEnum) | 登录域。 |  [optional] |
|**name** | **String** | API 名称；未设置时不过滤。 |  [optional] |
|**operationCode** | **String** | operation 编码；未设置时不过滤。 |  [optional] |
|**authorizationRequired** | **Boolean** | 是否需要角色权限；未设置时不过滤。 |  [optional] |
|**active** | **Boolean** | 是否启用；未设置时不过滤。 |  [optional] |



## Enum: RealmEnum

| Name | Value |
|---- | -----|
| LOGIN_REALM_UNSPECIFIED | &quot;LOGIN_REALM_UNSPECIFIED&quot; |
| LOGIN_REALM_BBS | &quot;LOGIN_REALM_BBS&quot; |
| LOGIN_REALM_BBS_ADMIN | &quot;LOGIN_REALM_BBS_ADMIN&quot; |
| LOGIN_REALM_GAME_IDLE | &quot;LOGIN_REALM_GAME_IDLE&quot; |



