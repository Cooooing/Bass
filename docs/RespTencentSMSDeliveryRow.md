# RespTencentSMSDeliveryRow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Delivery record ID. | [optional] 
**ReceiverId** | Pointer to **string** | Recipient account ID. | [optional] 
**ReceiverName** | Pointer to **string** | Recipient display name. | [optional] 
**ReceiverPhone** | Pointer to **string** | Recipient phone number. | [optional] 
**NotificationType** | Pointer to **string** | Notification type. | [optional] 
**EventId** | Pointer to **string** | Event ID. | [optional] 
**SignName** | Pointer to **string** | SMS signature name. | [optional] 
**TemplateParams** | Pointer to **[]string** | Rendered provider template parameters. | [optional] 
**Status** | Pointer to **string** | Delivery status. | [optional] 
**ProviderResponse** | Pointer to **string** | Provider response details. | [optional] 
**CreatedAt** | Pointer to **time.Time** | Record creation time. | [optional] 
**SentAt** | Pointer to **time.Time** | Successful send time. | [optional] 

## Methods

### NewRespTencentSMSDeliveryRow

`func NewRespTencentSMSDeliveryRow() *RespTencentSMSDeliveryRow`

NewRespTencentSMSDeliveryRow instantiates a new RespTencentSMSDeliveryRow object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRespTencentSMSDeliveryRowWithDefaults

`func NewRespTencentSMSDeliveryRowWithDefaults() *RespTencentSMSDeliveryRow`

NewRespTencentSMSDeliveryRowWithDefaults instantiates a new RespTencentSMSDeliveryRow object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *RespTencentSMSDeliveryRow) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RespTencentSMSDeliveryRow) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RespTencentSMSDeliveryRow) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RespTencentSMSDeliveryRow) HasId() bool`

HasId returns a boolean if a field has been set.

### GetReceiverId

`func (o *RespTencentSMSDeliveryRow) GetReceiverId() string`

GetReceiverId returns the ReceiverId field if non-nil, zero value otherwise.

### GetReceiverIdOk

`func (o *RespTencentSMSDeliveryRow) GetReceiverIdOk() (*string, bool)`

GetReceiverIdOk returns a tuple with the ReceiverId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceiverId

`func (o *RespTencentSMSDeliveryRow) SetReceiverId(v string)`

SetReceiverId sets ReceiverId field to given value.

### HasReceiverId

`func (o *RespTencentSMSDeliveryRow) HasReceiverId() bool`

HasReceiverId returns a boolean if a field has been set.

### GetReceiverName

`func (o *RespTencentSMSDeliveryRow) GetReceiverName() string`

GetReceiverName returns the ReceiverName field if non-nil, zero value otherwise.

### GetReceiverNameOk

`func (o *RespTencentSMSDeliveryRow) GetReceiverNameOk() (*string, bool)`

GetReceiverNameOk returns a tuple with the ReceiverName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceiverName

`func (o *RespTencentSMSDeliveryRow) SetReceiverName(v string)`

SetReceiverName sets ReceiverName field to given value.

### HasReceiverName

`func (o *RespTencentSMSDeliveryRow) HasReceiverName() bool`

HasReceiverName returns a boolean if a field has been set.

### GetReceiverPhone

`func (o *RespTencentSMSDeliveryRow) GetReceiverPhone() string`

GetReceiverPhone returns the ReceiverPhone field if non-nil, zero value otherwise.

### GetReceiverPhoneOk

`func (o *RespTencentSMSDeliveryRow) GetReceiverPhoneOk() (*string, bool)`

GetReceiverPhoneOk returns a tuple with the ReceiverPhone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceiverPhone

`func (o *RespTencentSMSDeliveryRow) SetReceiverPhone(v string)`

SetReceiverPhone sets ReceiverPhone field to given value.

### HasReceiverPhone

`func (o *RespTencentSMSDeliveryRow) HasReceiverPhone() bool`

HasReceiverPhone returns a boolean if a field has been set.

### GetNotificationType

`func (o *RespTencentSMSDeliveryRow) GetNotificationType() string`

GetNotificationType returns the NotificationType field if non-nil, zero value otherwise.

### GetNotificationTypeOk

`func (o *RespTencentSMSDeliveryRow) GetNotificationTypeOk() (*string, bool)`

GetNotificationTypeOk returns a tuple with the NotificationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationType

`func (o *RespTencentSMSDeliveryRow) SetNotificationType(v string)`

SetNotificationType sets NotificationType field to given value.

### HasNotificationType

`func (o *RespTencentSMSDeliveryRow) HasNotificationType() bool`

HasNotificationType returns a boolean if a field has been set.

### GetEventId

`func (o *RespTencentSMSDeliveryRow) GetEventId() string`

GetEventId returns the EventId field if non-nil, zero value otherwise.

### GetEventIdOk

`func (o *RespTencentSMSDeliveryRow) GetEventIdOk() (*string, bool)`

GetEventIdOk returns a tuple with the EventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventId

`func (o *RespTencentSMSDeliveryRow) SetEventId(v string)`

SetEventId sets EventId field to given value.

### HasEventId

`func (o *RespTencentSMSDeliveryRow) HasEventId() bool`

HasEventId returns a boolean if a field has been set.

### GetSignName

`func (o *RespTencentSMSDeliveryRow) GetSignName() string`

GetSignName returns the SignName field if non-nil, zero value otherwise.

### GetSignNameOk

`func (o *RespTencentSMSDeliveryRow) GetSignNameOk() (*string, bool)`

GetSignNameOk returns a tuple with the SignName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignName

`func (o *RespTencentSMSDeliveryRow) SetSignName(v string)`

SetSignName sets SignName field to given value.

### HasSignName

`func (o *RespTencentSMSDeliveryRow) HasSignName() bool`

HasSignName returns a boolean if a field has been set.

### GetTemplateParams

`func (o *RespTencentSMSDeliveryRow) GetTemplateParams() []string`

GetTemplateParams returns the TemplateParams field if non-nil, zero value otherwise.

### GetTemplateParamsOk

`func (o *RespTencentSMSDeliveryRow) GetTemplateParamsOk() (*[]string, bool)`

GetTemplateParamsOk returns a tuple with the TemplateParams field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateParams

`func (o *RespTencentSMSDeliveryRow) SetTemplateParams(v []string)`

SetTemplateParams sets TemplateParams field to given value.

### HasTemplateParams

`func (o *RespTencentSMSDeliveryRow) HasTemplateParams() bool`

HasTemplateParams returns a boolean if a field has been set.

### GetStatus

`func (o *RespTencentSMSDeliveryRow) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *RespTencentSMSDeliveryRow) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *RespTencentSMSDeliveryRow) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *RespTencentSMSDeliveryRow) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetProviderResponse

`func (o *RespTencentSMSDeliveryRow) GetProviderResponse() string`

GetProviderResponse returns the ProviderResponse field if non-nil, zero value otherwise.

### GetProviderResponseOk

`func (o *RespTencentSMSDeliveryRow) GetProviderResponseOk() (*string, bool)`

GetProviderResponseOk returns a tuple with the ProviderResponse field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderResponse

`func (o *RespTencentSMSDeliveryRow) SetProviderResponse(v string)`

SetProviderResponse sets ProviderResponse field to given value.

### HasProviderResponse

`func (o *RespTencentSMSDeliveryRow) HasProviderResponse() bool`

HasProviderResponse returns a boolean if a field has been set.

### GetCreatedAt

`func (o *RespTencentSMSDeliveryRow) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *RespTencentSMSDeliveryRow) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *RespTencentSMSDeliveryRow) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *RespTencentSMSDeliveryRow) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetSentAt

`func (o *RespTencentSMSDeliveryRow) GetSentAt() time.Time`

GetSentAt returns the SentAt field if non-nil, zero value otherwise.

### GetSentAtOk

`func (o *RespTencentSMSDeliveryRow) GetSentAtOk() (*time.Time, bool)`

GetSentAtOk returns a tuple with the SentAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSentAt

`func (o *RespTencentSMSDeliveryRow) SetSentAt(v time.Time)`

SetSentAt sets SentAt field to given value.

### HasSentAt

`func (o *RespTencentSMSDeliveryRow) HasSentAt() bool`

HasSentAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


