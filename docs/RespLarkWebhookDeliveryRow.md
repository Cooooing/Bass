# RespLarkWebhookDeliveryRow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | Option<**String**> | Delivery record ID. | [optional]
**webhook_id** | Option<**String**> | Webhook identifier. | [optional]
**notification_type** | Option<**String**> | Notification type. | [optional]
**event_id** | Option<**String**> | Event ID. | [optional]
**request_body** | Option<**String**> | Serialized request body. | [optional]
**status** | Option<**String**> | Delivery status. | [optional]
**provider_status** | Option<**i32**> | Provider HTTP status code. | [optional]
**provider_response** | Option<**String**> | Provider response details. | [optional]
**created_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | Record creation time. | [optional]
**sent_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | Successful send time. | [optional]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


