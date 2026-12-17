# PageTencentSMSDeliveriesReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Page** | Pointer to [**PageReq**](PageReq.md) | Pagination parameters. | [optional] 
**ReceiverId** | Pointer to **string** | Recipient account ID. | [optional] 
**Phone** | Pointer to **string** | Recipient phone number. | [optional] 
**EventId** | Pointer to **string** | Event ID. | [optional] 
**NotificationType** | Pointer to **string** | Notification type. | [optional] 
**Status** | Pointer to **string** | Delivery status. | [optional] 
**CreatedAfter** | Pointer to **time.Time** | Inclusive creation time lower bound. | [optional] 
**CreatedBefore** | Pointer to **time.Time** | Inclusive creation time upper bound. | [optional] 

## Methods

### NewPageTencentSMSDeliveriesReq

`func NewPageTencentSMSDeliveriesReq() *PageTencentSMSDeliveriesReq`

NewPageTencentSMSDeliveriesReq instantiates a new PageTencentSMSDeliveriesReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageTencentSMSDeliveriesReqWithDefaults

`func NewPageTencentSMSDeliveriesReqWithDefaults() *PageTencentSMSDeliveriesReq`

NewPageTencentSMSDeliveriesReqWithDefaults instantiates a new PageTencentSMSDeliveriesReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPage

`func (o *PageTencentSMSDeliveriesReq) GetPage() PageReq`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PageTencentSMSDeliveriesReq) GetPageOk() (*PageReq, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PageTencentSMSDeliveriesReq) SetPage(v PageReq)`

SetPage sets Page field to given value.

### HasPage

`func (o *PageTencentSMSDeliveriesReq) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetReceiverId

`func (o *PageTencentSMSDeliveriesReq) GetReceiverId() string`

GetReceiverId returns the ReceiverId field if non-nil, zero value otherwise.

### GetReceiverIdOk

`func (o *PageTencentSMSDeliveriesReq) GetReceiverIdOk() (*string, bool)`

GetReceiverIdOk returns a tuple with the ReceiverId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceiverId

`func (o *PageTencentSMSDeliveriesReq) SetReceiverId(v string)`

SetReceiverId sets ReceiverId field to given value.

### HasReceiverId

`func (o *PageTencentSMSDeliveriesReq) HasReceiverId() bool`

HasReceiverId returns a boolean if a field has been set.

### GetPhone

`func (o *PageTencentSMSDeliveriesReq) GetPhone() string`

GetPhone returns the Phone field if non-nil, zero value otherwise.

### GetPhoneOk

`func (o *PageTencentSMSDeliveriesReq) GetPhoneOk() (*string, bool)`

GetPhoneOk returns a tuple with the Phone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhone

`func (o *PageTencentSMSDeliveriesReq) SetPhone(v string)`

SetPhone sets Phone field to given value.

### HasPhone

`func (o *PageTencentSMSDeliveriesReq) HasPhone() bool`

HasPhone returns a boolean if a field has been set.

### GetEventId

`func (o *PageTencentSMSDeliveriesReq) GetEventId() string`

GetEventId returns the EventId field if non-nil, zero value otherwise.

### GetEventIdOk

`func (o *PageTencentSMSDeliveriesReq) GetEventIdOk() (*string, bool)`

GetEventIdOk returns a tuple with the EventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventId

`func (o *PageTencentSMSDeliveriesReq) SetEventId(v string)`

SetEventId sets EventId field to given value.

### HasEventId

`func (o *PageTencentSMSDeliveriesReq) HasEventId() bool`

HasEventId returns a boolean if a field has been set.

### GetNotificationType

`func (o *PageTencentSMSDeliveriesReq) GetNotificationType() string`

GetNotificationType returns the NotificationType field if non-nil, zero value otherwise.

### GetNotificationTypeOk

`func (o *PageTencentSMSDeliveriesReq) GetNotificationTypeOk() (*string, bool)`

GetNotificationTypeOk returns a tuple with the NotificationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationType

`func (o *PageTencentSMSDeliveriesReq) SetNotificationType(v string)`

SetNotificationType sets NotificationType field to given value.

### HasNotificationType

`func (o *PageTencentSMSDeliveriesReq) HasNotificationType() bool`

HasNotificationType returns a boolean if a field has been set.

### GetStatus

`func (o *PageTencentSMSDeliveriesReq) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *PageTencentSMSDeliveriesReq) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *PageTencentSMSDeliveriesReq) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *PageTencentSMSDeliveriesReq) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetCreatedAfter

`func (o *PageTencentSMSDeliveriesReq) GetCreatedAfter() time.Time`

GetCreatedAfter returns the CreatedAfter field if non-nil, zero value otherwise.

### GetCreatedAfterOk

`func (o *PageTencentSMSDeliveriesReq) GetCreatedAfterOk() (*time.Time, bool)`

GetCreatedAfterOk returns a tuple with the CreatedAfter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAfter

`func (o *PageTencentSMSDeliveriesReq) SetCreatedAfter(v time.Time)`

SetCreatedAfter sets CreatedAfter field to given value.

### HasCreatedAfter

`func (o *PageTencentSMSDeliveriesReq) HasCreatedAfter() bool`

HasCreatedAfter returns a boolean if a field has been set.

### GetCreatedBefore

`func (o *PageTencentSMSDeliveriesReq) GetCreatedBefore() time.Time`

GetCreatedBefore returns the CreatedBefore field if non-nil, zero value otherwise.

### GetCreatedBeforeOk

`func (o *PageTencentSMSDeliveriesReq) GetCreatedBeforeOk() (*time.Time, bool)`

GetCreatedBeforeOk returns a tuple with the CreatedBefore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBefore

`func (o *PageTencentSMSDeliveriesReq) SetCreatedBefore(v time.Time)`

SetCreatedBefore sets CreatedBefore field to given value.

### HasCreatedBefore

`func (o *PageTencentSMSDeliveriesReq) HasCreatedBefore() bool`

HasCreatedBefore returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


