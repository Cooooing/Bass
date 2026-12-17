# RespTencentSMSDeliveryRow

An SMS delivery record with recipient display data.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | Delivery record ID. | [optional] [default to undefined]
**receiver_id** | **string** | Recipient account ID. | [optional] [default to undefined]
**receiver_name** | **string** | Recipient display name. | [optional] [default to undefined]
**receiver_phone** | **string** | Recipient phone number. | [optional] [default to undefined]
**notification_type** | **string** | Notification type. | [optional] [default to undefined]
**event_id** | **string** | Event ID. | [optional] [default to undefined]
**sign_name** | **string** | SMS signature name. | [optional] [default to undefined]
**template_params** | **Array&lt;string&gt;** | Rendered provider template parameters. | [optional] [default to undefined]
**status** | **string** | Delivery status. | [optional] [default to undefined]
**provider_response** | **string** | Provider response details. | [optional] [default to undefined]
**created_at** | **string** | Record creation time. | [optional] [default to undefined]
**sent_at** | **string** | Successful send time. | [optional] [default to undefined]

## Example

```typescript
import { RespTencentSMSDeliveryRow } from '@bass/bff_bbs_admin-sdk-axios';

const instance: RespTencentSMSDeliveryRow = {
    id,
    receiver_id,
    receiver_name,
    receiver_phone,
    notification_type,
    event_id,
    sign_name,
    template_params,
    status,
    provider_response,
    created_at,
    sent_at,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
