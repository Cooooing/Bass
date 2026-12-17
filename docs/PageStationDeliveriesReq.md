# PageStationDeliveriesReq

Req contains station delivery filters.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageReq**](PageReq.md) | Pagination parameters. | [optional] [default to undefined]
**receiver_id** | **string** | Recipient account ID. | [optional] [default to undefined]
**event_id** | **string** | Event ID. | [optional] [default to undefined]
**batch_id** | **string** | Announcement batch ID. | [optional] [default to undefined]
**notification_type** | **string** | Notification type. | [optional] [default to undefined]
**status** | **string** | Delivery status. | [optional] [default to undefined]
**created_after** | **string** | Inclusive creation time lower bound. | [optional] [default to undefined]
**created_before** | **string** | Inclusive creation time upper bound. | [optional] [default to undefined]

## Example

```typescript
import { PageStationDeliveriesReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PageStationDeliveriesReq = {
    page,
    receiver_id,
    event_id,
    batch_id,
    notification_type,
    status,
    created_after,
    created_before,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
