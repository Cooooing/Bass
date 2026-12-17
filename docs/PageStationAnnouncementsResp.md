# PageStationAnnouncementsResp

公告分页结果。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**rows** | [**Array&lt;StationAnnouncementRow&gt;**](StationAnnouncementRow.md) | 公告批次列表。 | [optional] [default to undefined]
**page** | [**PageResp**](PageResp.md) | 分页信息。 | [optional] [default to undefined]

## Example

```typescript
import { PageStationAnnouncementsResp } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PageStationAnnouncementsResp = {
    rows,
    page,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
