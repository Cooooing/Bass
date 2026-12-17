# PageTencentSmsDeliveriesReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | Option<[**models::PageReq**](PageReq.md)> | Pagination parameters. | [optional]
**receiver_id** | Option<**String**> | Recipient account ID. | [optional]
**phone** | Option<**String**> | Recipient phone number. | [optional]
**event_id** | Option<**String**> | Event ID. | [optional]
**notification_type** | Option<**String**> | Notification type. | [optional]
**status** | Option<**String**> | Delivery status. | [optional]
**created_after** | Option<**chrono::DateTime<chrono::FixedOffset>**> | Inclusive creation time lower bound. | [optional]
**created_before** | Option<**chrono::DateTime<chrono::FixedOffset>**> | Inclusive creation time upper bound. | [optional]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


