# RespStationDeliveryRow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Delivery record ID. | [optional] 
**ReceiverId** | Pointer to **string** | Recipient account ID. | [optional] 
**ReceiverName** | Pointer to **string** | Recipient display name. | [optional] 
**NotificationType** | Pointer to **string** | Notification type. | [optional] 
**EventId** | Pointer to **string** | Event ID. | [optional] 
**BatchId** | Pointer to **string** | Announcement batch ID. | [optional] 
**Title** | Pointer to **string** | Rendered message title. | [optional] 
**Content** | Pointer to **string** | Rendered message body. | [optional] 
**Status** | Pointer to **string** | Delivery status. | [optional] 
**ReadAt** | Pointer to **time.Time** | Time when the recipient read the message. | [optional] 
**CreatedAt** | Pointer to **time.Time** | Record creation time. | [optional] 

## Methods

### NewRespStationDeliveryRow

`func NewRespStationDeliveryRow() *RespStationDeliveryRow`

NewRespStationDeliveryRow instantiates a new RespStationDeliveryRow object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRespStationDeliveryRowWithDefaults

`func NewRespStationDeliveryRowWithDefaults() *RespStationDeliveryRow`

NewRespStationDeliveryRowWithDefaults instantiates a new RespStationDeliveryRow object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *RespStationDeliveryRow) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RespStationDeliveryRow) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RespStationDeliveryRow) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RespStationDeliveryRow) HasId() bool`

HasId returns a boolean if a field has been set.

### GetReceiverId

`func (o *RespStationDeliveryRow) GetReceiverId() string`

GetReceiverId returns the ReceiverId field if non-nil, zero value otherwise.

### GetReceiverIdOk

`func (o *RespStationDeliveryRow) GetReceiverIdOk() (*string, bool)`

GetReceiverIdOk returns a tuple with the ReceiverId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceiverId

`func (o *RespStationDeliveryRow) SetReceiverId(v string)`

SetReceiverId sets ReceiverId field to given value.

### HasReceiverId

`func (o *RespStationDeliveryRow) HasReceiverId() bool`

HasReceiverId returns a boolean if a field has been set.

### GetReceiverName

`func (o *RespStationDeliveryRow) GetReceiverName() string`

GetReceiverName returns the ReceiverName field if non-nil, zero value otherwise.

### GetReceiverNameOk

`func (o *RespStationDeliveryRow) GetReceiverNameOk() (*string, bool)`

GetReceiverNameOk returns a tuple with the ReceiverName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceiverName

`func (o *RespStationDeliveryRow) SetReceiverName(v string)`

SetReceiverName sets ReceiverName field to given value.

### HasReceiverName

`func (o *RespStationDeliveryRow) HasReceiverName() bool`

HasReceiverName returns a boolean if a field has been set.

### GetNotificationType

`func (o *RespStationDeliveryRow) GetNotificationType() string`

GetNotificationType returns the NotificationType field if non-nil, zero value otherwise.

### GetNotificationTypeOk

`func (o *RespStationDeliveryRow) GetNotificationTypeOk() (*string, bool)`

GetNotificationTypeOk returns a tuple with the NotificationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationType

`func (o *RespStationDeliveryRow) SetNotificationType(v string)`

SetNotificationType sets NotificationType field to given value.

### HasNotificationType

`func (o *RespStationDeliveryRow) HasNotificationType() bool`

HasNotificationType returns a boolean if a field has been set.

### GetEventId

`func (o *RespStationDeliveryRow) GetEventId() string`

GetEventId returns the EventId field if non-nil, zero value otherwise.

### GetEventIdOk

`func (o *RespStationDeliveryRow) GetEventIdOk() (*string, bool)`

GetEventIdOk returns a tuple with the EventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventId

`func (o *RespStationDeliveryRow) SetEventId(v string)`

SetEventId sets EventId field to given value.

### HasEventId

`func (o *RespStationDeliveryRow) HasEventId() bool`

HasEventId returns a boolean if a field has been set.

### GetBatchId

`func (o *RespStationDeliveryRow) GetBatchId() string`

GetBatchId returns the BatchId field if non-nil, zero value otherwise.

### GetBatchIdOk

`func (o *RespStationDeliveryRow) GetBatchIdOk() (*string, bool)`

GetBatchIdOk returns a tuple with the BatchId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatchId

`func (o *RespStationDeliveryRow) SetBatchId(v string)`

SetBatchId sets BatchId field to given value.

### HasBatchId

`func (o *RespStationDeliveryRow) HasBatchId() bool`

HasBatchId returns a boolean if a field has been set.

### GetTitle

`func (o *RespStationDeliveryRow) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *RespStationDeliveryRow) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *RespStationDeliveryRow) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *RespStationDeliveryRow) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetContent

`func (o *RespStationDeliveryRow) GetContent() string`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *RespStationDeliveryRow) GetContentOk() (*string, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *RespStationDeliveryRow) SetContent(v string)`

SetContent sets Content field to given value.

### HasContent

`func (o *RespStationDeliveryRow) HasContent() bool`

HasContent returns a boolean if a field has been set.

### GetStatus

`func (o *RespStationDeliveryRow) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *RespStationDeliveryRow) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *RespStationDeliveryRow) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *RespStationDeliveryRow) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetReadAt

`func (o *RespStationDeliveryRow) GetReadAt() time.Time`

GetReadAt returns the ReadAt field if non-nil, zero value otherwise.

### GetReadAtOk

`func (o *RespStationDeliveryRow) GetReadAtOk() (*time.Time, bool)`

GetReadAtOk returns a tuple with the ReadAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReadAt

`func (o *RespStationDeliveryRow) SetReadAt(v time.Time)`

SetReadAt sets ReadAt field to given value.

### HasReadAt

`func (o *RespStationDeliveryRow) HasReadAt() bool`

HasReadAt returns a boolean if a field has been set.

### GetCreatedAt

`func (o *RespStationDeliveryRow) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *RespStationDeliveryRow) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *RespStationDeliveryRow) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *RespStationDeliveryRow) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


