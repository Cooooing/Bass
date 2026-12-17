# RespEmailDeliveryRow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Delivery record ID. | [optional] 
**ReceiverId** | Pointer to **string** | Recipient account ID. | [optional] 
**ReceiverName** | Pointer to **string** | Recipient display name. | [optional] 
**ReceiverEmail** | Pointer to **string** | Recipient email address. | [optional] 
**NotificationType** | Pointer to **string** | Notification type. | [optional] 
**EventId** | Pointer to **string** | Event ID. | [optional] 
**BatchId** | Pointer to **string** | Announcement batch ID. | [optional] 
**Subject** | Pointer to **string** | Email subject. | [optional] 
**Body** | Pointer to **string** | Email body. | [optional] 
**ContentType** | Pointer to **string** | Email body content type. | [optional] 
**Status** | Pointer to **string** | Delivery status. | [optional] 
**ProviderResponse** | Pointer to **string** | Provider response details. | [optional] 
**CreatedAt** | Pointer to **time.Time** | Record creation time. | [optional] 
**SentAt** | Pointer to **time.Time** | Successful send time. | [optional] 

## Methods

### NewRespEmailDeliveryRow

`func NewRespEmailDeliveryRow() *RespEmailDeliveryRow`

NewRespEmailDeliveryRow instantiates a new RespEmailDeliveryRow object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRespEmailDeliveryRowWithDefaults

`func NewRespEmailDeliveryRowWithDefaults() *RespEmailDeliveryRow`

NewRespEmailDeliveryRowWithDefaults instantiates a new RespEmailDeliveryRow object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *RespEmailDeliveryRow) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RespEmailDeliveryRow) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RespEmailDeliveryRow) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RespEmailDeliveryRow) HasId() bool`

HasId returns a boolean if a field has been set.

### GetReceiverId

`func (o *RespEmailDeliveryRow) GetReceiverId() string`

GetReceiverId returns the ReceiverId field if non-nil, zero value otherwise.

### GetReceiverIdOk

`func (o *RespEmailDeliveryRow) GetReceiverIdOk() (*string, bool)`

GetReceiverIdOk returns a tuple with the ReceiverId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceiverId

`func (o *RespEmailDeliveryRow) SetReceiverId(v string)`

SetReceiverId sets ReceiverId field to given value.

### HasReceiverId

`func (o *RespEmailDeliveryRow) HasReceiverId() bool`

HasReceiverId returns a boolean if a field has been set.

### GetReceiverName

`func (o *RespEmailDeliveryRow) GetReceiverName() string`

GetReceiverName returns the ReceiverName field if non-nil, zero value otherwise.

### GetReceiverNameOk

`func (o *RespEmailDeliveryRow) GetReceiverNameOk() (*string, bool)`

GetReceiverNameOk returns a tuple with the ReceiverName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceiverName

`func (o *RespEmailDeliveryRow) SetReceiverName(v string)`

SetReceiverName sets ReceiverName field to given value.

### HasReceiverName

`func (o *RespEmailDeliveryRow) HasReceiverName() bool`

HasReceiverName returns a boolean if a field has been set.

### GetReceiverEmail

`func (o *RespEmailDeliveryRow) GetReceiverEmail() string`

GetReceiverEmail returns the ReceiverEmail field if non-nil, zero value otherwise.

### GetReceiverEmailOk

`func (o *RespEmailDeliveryRow) GetReceiverEmailOk() (*string, bool)`

GetReceiverEmailOk returns a tuple with the ReceiverEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceiverEmail

`func (o *RespEmailDeliveryRow) SetReceiverEmail(v string)`

SetReceiverEmail sets ReceiverEmail field to given value.

### HasReceiverEmail

`func (o *RespEmailDeliveryRow) HasReceiverEmail() bool`

HasReceiverEmail returns a boolean if a field has been set.

### GetNotificationType

`func (o *RespEmailDeliveryRow) GetNotificationType() string`

GetNotificationType returns the NotificationType field if non-nil, zero value otherwise.

### GetNotificationTypeOk

`func (o *RespEmailDeliveryRow) GetNotificationTypeOk() (*string, bool)`

GetNotificationTypeOk returns a tuple with the NotificationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationType

`func (o *RespEmailDeliveryRow) SetNotificationType(v string)`

SetNotificationType sets NotificationType field to given value.

### HasNotificationType

`func (o *RespEmailDeliveryRow) HasNotificationType() bool`

HasNotificationType returns a boolean if a field has been set.

### GetEventId

`func (o *RespEmailDeliveryRow) GetEventId() string`

GetEventId returns the EventId field if non-nil, zero value otherwise.

### GetEventIdOk

`func (o *RespEmailDeliveryRow) GetEventIdOk() (*string, bool)`

GetEventIdOk returns a tuple with the EventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventId

`func (o *RespEmailDeliveryRow) SetEventId(v string)`

SetEventId sets EventId field to given value.

### HasEventId

`func (o *RespEmailDeliveryRow) HasEventId() bool`

HasEventId returns a boolean if a field has been set.

### GetBatchId

`func (o *RespEmailDeliveryRow) GetBatchId() string`

GetBatchId returns the BatchId field if non-nil, zero value otherwise.

### GetBatchIdOk

`func (o *RespEmailDeliveryRow) GetBatchIdOk() (*string, bool)`

GetBatchIdOk returns a tuple with the BatchId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatchId

`func (o *RespEmailDeliveryRow) SetBatchId(v string)`

SetBatchId sets BatchId field to given value.

### HasBatchId

`func (o *RespEmailDeliveryRow) HasBatchId() bool`

HasBatchId returns a boolean if a field has been set.

### GetSubject

`func (o *RespEmailDeliveryRow) GetSubject() string`

GetSubject returns the Subject field if non-nil, zero value otherwise.

### GetSubjectOk

`func (o *RespEmailDeliveryRow) GetSubjectOk() (*string, bool)`

GetSubjectOk returns a tuple with the Subject field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubject

`func (o *RespEmailDeliveryRow) SetSubject(v string)`

SetSubject sets Subject field to given value.

### HasSubject

`func (o *RespEmailDeliveryRow) HasSubject() bool`

HasSubject returns a boolean if a field has been set.

### GetBody

`func (o *RespEmailDeliveryRow) GetBody() string`

GetBody returns the Body field if non-nil, zero value otherwise.

### GetBodyOk

`func (o *RespEmailDeliveryRow) GetBodyOk() (*string, bool)`

GetBodyOk returns a tuple with the Body field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBody

`func (o *RespEmailDeliveryRow) SetBody(v string)`

SetBody sets Body field to given value.

### HasBody

`func (o *RespEmailDeliveryRow) HasBody() bool`

HasBody returns a boolean if a field has been set.

### GetContentType

`func (o *RespEmailDeliveryRow) GetContentType() string`

GetContentType returns the ContentType field if non-nil, zero value otherwise.

### GetContentTypeOk

`func (o *RespEmailDeliveryRow) GetContentTypeOk() (*string, bool)`

GetContentTypeOk returns a tuple with the ContentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentType

`func (o *RespEmailDeliveryRow) SetContentType(v string)`

SetContentType sets ContentType field to given value.

### HasContentType

`func (o *RespEmailDeliveryRow) HasContentType() bool`

HasContentType returns a boolean if a field has been set.

### GetStatus

`func (o *RespEmailDeliveryRow) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *RespEmailDeliveryRow) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *RespEmailDeliveryRow) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *RespEmailDeliveryRow) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetProviderResponse

`func (o *RespEmailDeliveryRow) GetProviderResponse() string`

GetProviderResponse returns the ProviderResponse field if non-nil, zero value otherwise.

### GetProviderResponseOk

`func (o *RespEmailDeliveryRow) GetProviderResponseOk() (*string, bool)`

GetProviderResponseOk returns a tuple with the ProviderResponse field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderResponse

`func (o *RespEmailDeliveryRow) SetProviderResponse(v string)`

SetProviderResponse sets ProviderResponse field to given value.

### HasProviderResponse

`func (o *RespEmailDeliveryRow) HasProviderResponse() bool`

HasProviderResponse returns a boolean if a field has been set.

### GetCreatedAt

`func (o *RespEmailDeliveryRow) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *RespEmailDeliveryRow) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *RespEmailDeliveryRow) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *RespEmailDeliveryRow) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetSentAt

`func (o *RespEmailDeliveryRow) GetSentAt() time.Time`

GetSentAt returns the SentAt field if non-nil, zero value otherwise.

### GetSentAtOk

`func (o *RespEmailDeliveryRow) GetSentAtOk() (*time.Time, bool)`

GetSentAtOk returns a tuple with the SentAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSentAt

`func (o *RespEmailDeliveryRow) SetSentAt(v time.Time)`

SetSentAt sets SentAt field to given value.

### HasSentAt

`func (o *RespEmailDeliveryRow) HasSentAt() bool`

HasSentAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


