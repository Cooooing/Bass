# RespStationDeliveryRow

A station delivery record with recipient display data.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | Delivery record ID. | [optional] [default to undefined]
**receiver_id** | **string** | Recipient account ID. | [optional] [default to undefined]
**receiver_name** | **string** | Recipient display name. | [optional] [default to undefined]
**notification_type** | **string** | Notification type. | [optional] [default to undefined]
**event_id** | **string** | Event ID. | [optional] [default to undefined]
**batch_id** | **string** | Announcement batch ID. | [optional] [default to undefined]
**title** | **string** | Rendered message title. | [optional] [default to undefined]
**content** | **string** | Rendered message body. | [optional] [default to undefined]
**status** | **string** | Delivery status. | [optional] [default to undefined]
**read_at** | **string** | Time when the recipient read the message. | [optional] [default to undefined]
**created_at** | **string** | Record creation time. | [optional] [default to undefined]

## Example

```typescript
import { RespStationDeliveryRow } from '@bass/bff_bbs_admin-sdk-axios';

const instance: RespStationDeliveryRow = {
    id,
    receiver_id,
    receiver_name,
    notification_type,
    event_id,
    batch_id,
    title,
    content,
    status,
    read_at,
    created_at,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
