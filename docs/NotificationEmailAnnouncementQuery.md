# NotificationEmailAnnouncementQuery

NotificationEmailAnnouncementQuery 定义邮件公告筛选条件。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**subject** | **string** | 主题包含的文字。 | [optional] [default to undefined]
**is_global** | **boolean** | 是否面向所有正常账号。 | [optional] [default to undefined]
**scheduled_at_range** | [**TimeRange**](TimeRange.md) | 计划发送时间范围。 | [optional] [default to undefined]
**created_at_range** | [**TimeRange**](TimeRange.md) | 创建时间范围。 | [optional] [default to undefined]

## Example

```typescript
import { NotificationEmailAnnouncementQuery } from '@bass/bff_bbs_admin-sdk-axios';

const instance: NotificationEmailAnnouncementQuery = {
    subject,
    is_global,
    scheduled_at_range,
    created_at_range,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
