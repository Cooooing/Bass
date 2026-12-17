# NotificationEmailAnnouncementRecipient

NotificationEmailAnnouncementRecipient 表示邮件公告指定的收件人。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 用户 ID。 | [optional] [default to undefined]
**name** | **string** | 用户名。 | [optional] [default to undefined]
**nickname** | **string** | 昵称。 | [optional] [default to undefined]
**email** | **string** | 邮箱地址。 | [optional] [default to undefined]
**avatar_url** | **string** | 头像公开资源地址。 | [optional] [default to undefined]

## Example

```typescript
import { NotificationEmailAnnouncementRecipient } from '@bass/bff_bbs_admin-sdk-axios';

const instance: NotificationEmailAnnouncementRecipient = {
    id,
    name,
    nickname,
    email,
    avatar_url,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
