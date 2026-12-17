# NotificationEmailAnnouncementRow

NotificationEmailAnnouncementRow 表示邮件公告批次及其审计信息。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 公告 ID。 | [optional] [default to undefined]
**is_global** | **boolean** | 是否面向所有正常账号。 | [optional] [default to undefined]
**user_ids** | **Array&lt;string&gt;** | 定向收件人用户 ID。 | [optional] [default to undefined]
**subject** | **string** | 邮件主题。 | [optional] [default to undefined]
**html_body** | **string** | HTML 正文。 | [optional] [default to undefined]
**scheduled_at** | **string** | 计划发送时间。 | [optional] [default to undefined]
**created_by_id** | **string** | 创建人用户 ID。 | [optional] [default to undefined]
**created_by_name** | **string** | 创建人用户名。 | [optional] [default to undefined]
**created_at** | **string** | 创建时间。 | [optional] [default to undefined]
**recipients** | [**Array&lt;NotificationEmailAnnouncementRecipient&gt;**](NotificationEmailAnnouncementRecipient.md) | 定向收件人详情。 | [optional] [default to undefined]

## Example

```typescript
import { NotificationEmailAnnouncementRow } from '@bass/bff_bbs_admin-sdk-axios';

const instance: NotificationEmailAnnouncementRow = {
    id,
    is_global,
    user_ids,
    subject,
    html_body,
    scheduled_at,
    created_by_id,
    created_by_name,
    created_at,
    recipients,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
