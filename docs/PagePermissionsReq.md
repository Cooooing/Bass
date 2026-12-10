

# PagePermissionsReq

查询请求。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**page** | [**PageReq**](PageReq.md) | 分页参数。 |  [optional] |
|**realm** | [**RealmEnum**](#RealmEnum) | 登录域。 |  [optional] |
|**route** | **String** | 路由模糊查询文本；按忽略大小写的包含关系匹配，命中子节点时保留其祖先。 |  [optional] |
|**type** | **String** | 节点类型；未设置时不过滤。 |  [optional] |
|**enabled** | **Boolean** | 是否启用；未设置时不过滤。 |  [optional] |



## Enum: RealmEnum

| Name | Value |
|---- | -----|
| LOGIN_REALM_UNSPECIFIED | &quot;LOGIN_REALM_UNSPECIFIED&quot; |
| LOGIN_REALM_BBS | &quot;LOGIN_REALM_BBS&quot; |
| LOGIN_REALM_BBS_ADMIN | &quot;LOGIN_REALM_BBS_ADMIN&quot; |
| LOGIN_REALM_GAME_IDLE | &quot;LOGIN_REALM_GAME_IDLE&quot; |



