# RespStationDeliveryRow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | Option<**String**> | Delivery record ID. | [optional]
**receiver_id** | Option<**String**> | Recipient account ID. | [optional]
**receiver_name** | Option<**String**> | Recipient display name. | [optional]
**notification_type** | Option<**String**> | Notification type. | [optional]
**event_id** | Option<**String**> | Event ID. | [optional]
**batch_id** | Option<**String**> | Announcement batch ID. | [optional]
**title** | Option<**String**> | Rendered message title. | [optional]
**content** | Option<**String**> | Rendered message body. | [optional]
**status** | Option<**String**> | Delivery status. | [optional]
**read_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | Time when the recipient read the message. | [optional]
**created_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | Record creation time. | [optional]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


