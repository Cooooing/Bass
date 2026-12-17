# PageStationAnnouncementsReq

查询条件与分页参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageReq**](PageReq.md) | 分页参数。 | [optional] [default to undefined]
**query** | [**StationAnnouncementQuery**](StationAnnouncementQuery.md) | 公告筛选条件。 | [optional] [default to undefined]

## Example

```typescript
import { PageStationAnnouncementsReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PageStationAnnouncementsReq = {
    page,
    query,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
