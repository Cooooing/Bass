# CreateEmailAnnouncementReq

创建请求。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**is_global** | **boolean** | 是否发送给所有正常账号。 | [optional] [default to undefined]
**user_ids** | **Array&lt;string&gt;** | 定向收件人用户 ID。 | [optional] [default to undefined]
**subject** | **string** | 邮件主题。 | [optional] [default to undefined]
**html_body** | **string** | HTML 正文。 | [optional] [default to undefined]
**scheduled_at** | **string** | 计划发送时间；未设置时立即发送。 | [optional] [default to undefined]

## Example

```typescript
import { CreateEmailAnnouncementReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: CreateEmailAnnouncementReq = {
    is_global,
    user_ids,
    subject,
    html_body,
    scheduled_at,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
