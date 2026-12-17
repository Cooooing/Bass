# RespEmailDeliveryRow

An email delivery record with recipient display data.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | Delivery record ID. | [optional] [default to undefined]
**receiver_id** | **string** | Recipient account ID. | [optional] [default to undefined]
**receiver_name** | **string** | Recipient display name. | [optional] [default to undefined]
**receiver_email** | **string** | Recipient email address. | [optional] [default to undefined]
**notification_type** | **string** | Notification type. | [optional] [default to undefined]
**event_id** | **string** | Event ID. | [optional] [default to undefined]
**batch_id** | **string** | Announcement batch ID. | [optional] [default to undefined]
**subject** | **string** | Email subject. | [optional] [default to undefined]
**body** | **string** | Email body. | [optional] [default to undefined]
**content_type** | **string** | Email body content type. | [optional] [default to undefined]
**status** | **string** | Delivery status. | [optional] [default to undefined]
**provider_response** | **string** | Provider response details. | [optional] [default to undefined]
**created_at** | **string** | Record creation time. | [optional] [default to undefined]
**sent_at** | **string** | Successful send time. | [optional] [default to undefined]

## Example

```typescript
import { RespEmailDeliveryRow } from '@bass/bff_bbs_admin-sdk-axios';

const instance: RespEmailDeliveryRow = {
    id,
    receiver_id,
    receiver_name,
    receiver_email,
    notification_type,
    event_id,
    batch_id,
    subject,
    body,
    content_type,
    status,
    provider_response,
    created_at,
    sent_at,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
