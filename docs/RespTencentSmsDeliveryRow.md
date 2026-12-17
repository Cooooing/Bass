# RespTencentSmsDeliveryRow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | Option<**String**> | Delivery record ID. | [optional]
**receiver_id** | Option<**String**> | Recipient account ID. | [optional]
**receiver_name** | Option<**String**> | Recipient display name. | [optional]
**receiver_phone** | Option<**String**> | Recipient phone number. | [optional]
**notification_type** | Option<**String**> | Notification type. | [optional]
**event_id** | Option<**String**> | Event ID. | [optional]
**sign_name** | Option<**String**> | SMS signature name. | [optional]
**template_params** | Option<**Vec<String>**> | Rendered provider template parameters. | [optional]
**status** | Option<**String**> | Delivery status. | [optional]
**provider_response** | Option<**String**> | Provider response details. | [optional]
**created_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | Record creation time. | [optional]
**sent_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | Successful send time. | [optional]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


