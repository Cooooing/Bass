

# ReqTagQuery

查询Tags 操作使用的 标签查询 数据。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**ids** | **List&lt;String&gt;** | 标签 ID 列表 |  [optional] |
|**code** | **String** | 稳定编码 |  [optional] |
|**name** | **String** | 标签名称 |  [optional] |
|**names** | **List&lt;String&gt;** | 标签名称列表 |  [optional] |
|**description** | **String** | 描述 |  [optional] |
|**status** | [**StatusEnum**](#StatusEnum) | 启停状态 |  [optional] |
|**domainId** | **String** | 领域 ID |  [optional] |



## Enum: StatusEnum

| Name | Value |
|---- | -----|
| TAG_STATUS_UNSPECIFIED | &quot;TAG_STATUS_UNSPECIFIED&quot; |
| TAG_STATUS_ENABLED | &quot;TAG_STATUS_ENABLED&quot; |
| TAG_STATUS_DISABLED | &quot;TAG_STATUS_DISABLED&quot; |



