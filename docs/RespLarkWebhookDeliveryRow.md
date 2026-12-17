# RespLarkWebhookDeliveryRow

A Lark webhook delivery record.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | Delivery record ID. | [optional] [default to undefined]
**webhook_id** | **string** | Webhook identifier. | [optional] [default to undefined]
**notification_type** | **string** | Notification type. | [optional] [default to undefined]
**event_id** | **string** | Event ID. | [optional] [default to undefined]
**request_body** | **string** | Serialized request body. | [optional] [default to undefined]
**status** | **string** | Delivery status. | [optional] [default to undefined]
**provider_status** | **number** | Provider HTTP status code. | [optional] [default to undefined]
**provider_response** | **string** | Provider response details. | [optional] [default to undefined]
**created_at** | **string** | Record creation time. | [optional] [default to undefined]
**sent_at** | **string** | Successful send time. | [optional] [default to undefined]

## Example

```typescript
import { RespLarkWebhookDeliveryRow } from '@bass/bff_bbs_admin-sdk-axios';

const instance: RespLarkWebhookDeliveryRow = {
    id,
    webhook_id,
    notification_type,
    event_id,
    request_body,
    status,
    provider_status,
    provider_response,
    created_at,
    sent_at,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
