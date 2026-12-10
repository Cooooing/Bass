

# RbacAccount

RbacAccount 表示后台账号目录项。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**id** | **String** | 账号 ID。 |  [optional] |
|**name** | **String** | 账号名。 |  [optional] |
|**nickname** | **String** | 昵称。 |  [optional] |
|**email** | **String** | 邮箱地址。 |  [optional] |
|**phone** | **String** | 手机号。 |  [optional] |
|**avatarAssetId** | **String** | 头像资源 ID。 |  [optional] |
|**status** | [**StatusEnum**](#StatusEnum) | 账号状态。 |  [optional] |
|**createdAt** | **OffsetDateTime** | 创建时间。 |  [optional] |



## Enum: StatusEnum

| Name | Value |
|---- | -----|
| ACCOUNT_STATUS_UNSPECIFIED | &quot;ACCOUNT_STATUS_UNSPECIFIED&quot; |
| ACCOUNT_STATUS_NORMAL | &quot;ACCOUNT_STATUS_NORMAL&quot; |
| ACCOUNT_STATUS_BANNED | &quot;ACCOUNT_STATUS_BANNED&quot; |
| ACCOUNT_STATUS_CANCELLED | &quot;ACCOUNT_STATUS_CANCELLED&quot; |



