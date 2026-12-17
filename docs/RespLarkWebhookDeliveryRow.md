# RespLarkWebhookDeliveryRow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Delivery record ID. | [optional] 
**WebhookId** | Pointer to **string** | Webhook identifier. | [optional] 
**NotificationType** | Pointer to **string** | Notification type. | [optional] 
**EventId** | Pointer to **string** | Event ID. | [optional] 
**RequestBody** | Pointer to **string** | Serialized request body. | [optional] 
**Status** | Pointer to **string** | Delivery status. | [optional] 
**ProviderStatus** | Pointer to **int32** | Provider HTTP status code. | [optional] 
**ProviderResponse** | Pointer to **string** | Provider response details. | [optional] 
**CreatedAt** | Pointer to **time.Time** | Record creation time. | [optional] 
**SentAt** | Pointer to **time.Time** | Successful send time. | [optional] 

## Methods

### NewRespLarkWebhookDeliveryRow

`func NewRespLarkWebhookDeliveryRow() *RespLarkWebhookDeliveryRow`

NewRespLarkWebhookDeliveryRow instantiates a new RespLarkWebhookDeliveryRow object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRespLarkWebhookDeliveryRowWithDefaults

`func NewRespLarkWebhookDeliveryRowWithDefaults() *RespLarkWebhookDeliveryRow`

NewRespLarkWebhookDeliveryRowWithDefaults instantiates a new RespLarkWebhookDeliveryRow object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *RespLarkWebhookDeliveryRow) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RespLarkWebhookDeliveryRow) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RespLarkWebhookDeliveryRow) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RespLarkWebhookDeliveryRow) HasId() bool`

HasId returns a boolean if a field has been set.

### GetWebhookId

`func (o *RespLarkWebhookDeliveryRow) GetWebhookId() string`

GetWebhookId returns the WebhookId field if non-nil, zero value otherwise.

### GetWebhookIdOk

`func (o *RespLarkWebhookDeliveryRow) GetWebhookIdOk() (*string, bool)`

GetWebhookIdOk returns a tuple with the WebhookId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookId

`func (o *RespLarkWebhookDeliveryRow) SetWebhookId(v string)`

SetWebhookId sets WebhookId field to given value.

### HasWebhookId

`func (o *RespLarkWebhookDeliveryRow) HasWebhookId() bool`

HasWebhookId returns a boolean if a field has been set.

### GetNotificationType

`func (o *RespLarkWebhookDeliveryRow) GetNotificationType() string`

GetNotificationType returns the NotificationType field if non-nil, zero value otherwise.

### GetNotificationTypeOk

`func (o *RespLarkWebhookDeliveryRow) GetNotificationTypeOk() (*string, bool)`

GetNotificationTypeOk returns a tuple with the NotificationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationType

`func (o *RespLarkWebhookDeliveryRow) SetNotificationType(v string)`

SetNotificationType sets NotificationType field to given value.

### HasNotificationType

`func (o *RespLarkWebhookDeliveryRow) HasNotificationType() bool`

HasNotificationType returns a boolean if a field has been set.

### GetEventId

`func (o *RespLarkWebhookDeliveryRow) GetEventId() string`

GetEventId returns the EventId field if non-nil, zero value otherwise.

### GetEventIdOk

`func (o *RespLarkWebhookDeliveryRow) GetEventIdOk() (*string, bool)`

GetEventIdOk returns a tuple with the EventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventId

`func (o *RespLarkWebhookDeliveryRow) SetEventId(v string)`

SetEventId sets EventId field to given value.

### HasEventId

`func (o *RespLarkWebhookDeliveryRow) HasEventId() bool`

HasEventId returns a boolean if a field has been set.

### GetRequestBody

`func (o *RespLarkWebhookDeliveryRow) GetRequestBody() string`

GetRequestBody returns the RequestBody field if non-nil, zero value otherwise.

### GetRequestBodyOk

`func (o *RespLarkWebhookDeliveryRow) GetRequestBodyOk() (*string, bool)`

GetRequestBodyOk returns a tuple with the RequestBody field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestBody

`func (o *RespLarkWebhookDeliveryRow) SetRequestBody(v string)`

SetRequestBody sets RequestBody field to given value.

### HasRequestBody

`func (o *RespLarkWebhookDeliveryRow) HasRequestBody() bool`

HasRequestBody returns a boolean if a field has been set.

### GetStatus

`func (o *RespLarkWebhookDeliveryRow) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *RespLarkWebhookDeliveryRow) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *RespLarkWebhookDeliveryRow) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *RespLarkWebhookDeliveryRow) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetProviderStatus

`func (o *RespLarkWebhookDeliveryRow) GetProviderStatus() int32`

GetProviderStatus returns the ProviderStatus field if non-nil, zero value otherwise.

### GetProviderStatusOk

`func (o *RespLarkWebhookDeliveryRow) GetProviderStatusOk() (*int32, bool)`

GetProviderStatusOk returns a tuple with the ProviderStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderStatus

`func (o *RespLarkWebhookDeliveryRow) SetProviderStatus(v int32)`

SetProviderStatus sets ProviderStatus field to given value.

### HasProviderStatus

`func (o *RespLarkWebhookDeliveryRow) HasProviderStatus() bool`

HasProviderStatus returns a boolean if a field has been set.

### GetProviderResponse

`func (o *RespLarkWebhookDeliveryRow) GetProviderResponse() string`

GetProviderResponse returns the ProviderResponse field if non-nil, zero value otherwise.

### GetProviderResponseOk

`func (o *RespLarkWebhookDeliveryRow) GetProviderResponseOk() (*string, bool)`

GetProviderResponseOk returns a tuple with the ProviderResponse field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderResponse

`func (o *RespLarkWebhookDeliveryRow) SetProviderResponse(v string)`

SetProviderResponse sets ProviderResponse field to given value.

### HasProviderResponse

`func (o *RespLarkWebhookDeliveryRow) HasProviderResponse() bool`

HasProviderResponse returns a boolean if a field has been set.

### GetCreatedAt

`func (o *RespLarkWebhookDeliveryRow) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *RespLarkWebhookDeliveryRow) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *RespLarkWebhookDeliveryRow) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *RespLarkWebhookDeliveryRow) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetSentAt

`func (o *RespLarkWebhookDeliveryRow) GetSentAt() time.Time`

GetSentAt returns the SentAt field if non-nil, zero value otherwise.

### GetSentAtOk

`func (o *RespLarkWebhookDeliveryRow) GetSentAtOk() (*time.Time, bool)`

GetSentAtOk returns a tuple with the SentAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSentAt

`func (o *RespLarkWebhookDeliveryRow) SetSentAt(v time.Time)`

SetSentAt sets SentAt field to given value.

### HasSentAt

`func (o *RespLarkWebhookDeliveryRow) HasSentAt() bool`

HasSentAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


