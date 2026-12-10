

# PageAccountsReq

查询请求。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**id** | **String** | 账号 ID；未设置时不过滤。 |  [optional] |
|**name** | **String** | 账号名；未设置时不过滤。 |  [optional] |
|**nickname** | **String** | 昵称；未设置时不过滤。 |  [optional] |
|**email** | **String** | 邮箱地址；未设置时不过滤。 |  [optional] |
|**phone** | **String** | 手机号；未设置时不过滤。 |  [optional] |
|**status** | [**StatusEnum**](#StatusEnum) | 账号状态；未设置时不过滤。 |  [optional] |
|**page** | [**PageReq**](PageReq.md) | 分页参数。 |  [optional] |



## Enum: StatusEnum

| Name | Value |
|---- | -----|
| ACCOUNT_STATUS_UNSPECIFIED | &quot;ACCOUNT_STATUS_UNSPECIFIED&quot; |
| ACCOUNT_STATUS_NORMAL | &quot;ACCOUNT_STATUS_NORMAL&quot; |
| ACCOUNT_STATUS_BANNED | &quot;ACCOUNT_STATUS_BANNED&quot; |
| ACCOUNT_STATUS_CANCELLED | &quot;ACCOUNT_STATUS_CANCELLED&quot; |



