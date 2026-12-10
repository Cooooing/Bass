# PageAccountsReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | Option<**String**> | 账号 ID；未设置时不过滤。 | [optional]
**name** | Option<**String**> | 账号名；未设置时不过滤。 | [optional]
**nickname** | Option<**String**> | 昵称；未设置时不过滤。 | [optional]
**email** | Option<**String**> | 邮箱地址；未设置时不过滤。 | [optional]
**phone** | Option<**String**> | 手机号；未设置时不过滤。 | [optional]
**status** | Option<**Status**> | 账号状态；未设置时不过滤。 (enum: ACCOUNT_STATUS_UNSPECIFIED, ACCOUNT_STATUS_NORMAL, ACCOUNT_STATUS_BANNED, ACCOUNT_STATUS_CANCELLED) | [optional]
**page** | Option<[**models::PageReq**](PageReq.md)> | 分页参数。 | [optional]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


