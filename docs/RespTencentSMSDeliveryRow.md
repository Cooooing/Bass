

# RespTencentSMSDeliveryRow

An SMS delivery record with recipient display data.

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**id** | **String** | Delivery record ID. |  [optional] |
|**receiverId** | **String** | Recipient account ID. |  [optional] |
|**receiverName** | **String** | Recipient display name. |  [optional] |
|**receiverPhone** | **String** | Recipient phone number. |  [optional] |
|**notificationType** | **String** | Notification type. |  [optional] |
|**eventId** | **String** | Event ID. |  [optional] |
|**signName** | **String** | SMS signature name. |  [optional] |
|**templateParams** | **List&lt;String&gt;** | Rendered provider template parameters. |  [optional] |
|**status** | **String** | Delivery status. |  [optional] |
|**providerResponse** | **String** | Provider response details. |  [optional] |
|**createdAt** | **OffsetDateTime** | Record creation time. |  [optional] |
|**sentAt** | **OffsetDateTime** | Successful send time. |  [optional] |



