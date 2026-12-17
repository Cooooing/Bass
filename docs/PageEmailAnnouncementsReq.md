# PageEmailAnnouncementsReq

查询条件与分页参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageReq**](PageReq.md) | 分页参数。 | [optional] [default to undefined]
**query** | [**NotificationEmailAnnouncementQuery**](NotificationEmailAnnouncementQuery.md) | 筛选条件。 | [optional] [default to undefined]

## Example

```typescript
import { PageEmailAnnouncementsReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PageEmailAnnouncementsReq = {
    page,
    query,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
