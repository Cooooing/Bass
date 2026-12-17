# PageEmailAnnouncementsResp

分页结果。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**rows** | [**Array&lt;NotificationEmailAnnouncementRow&gt;**](NotificationEmailAnnouncementRow.md) | 邮件公告列表。 | [optional] [default to undefined]
**page** | [**PageResp**](PageResp.md) | 分页信息。 | [optional] [default to undefined]

## Example

```typescript
import { PageEmailAnnouncementsResp } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PageEmailAnnouncementsResp = {
    rows,
    page,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
