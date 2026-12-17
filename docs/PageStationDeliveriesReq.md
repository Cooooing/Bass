# PageStationDeliveriesReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Page** | Pointer to [**PageReq**](PageReq.md) | Pagination parameters. | [optional] 
**ReceiverId** | Pointer to **string** | Recipient account ID. | [optional] 
**EventId** | Pointer to **string** | Event ID. | [optional] 
**BatchId** | Pointer to **string** | Announcement batch ID. | [optional] 
**NotificationType** | Pointer to **string** | Notification type. | [optional] 
**Status** | Pointer to **string** | Delivery status. | [optional] 
**CreatedAfter** | Pointer to **time.Time** | Inclusive creation time lower bound. | [optional] 
**CreatedBefore** | Pointer to **time.Time** | Inclusive creation time upper bound. | [optional] 

## Methods

### NewPageStationDeliveriesReq

`func NewPageStationDeliveriesReq() *PageStationDeliveriesReq`

NewPageStationDeliveriesReq instantiates a new PageStationDeliveriesReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageStationDeliveriesReqWithDefaults

`func NewPageStationDeliveriesReqWithDefaults() *PageStationDeliveriesReq`

NewPageStationDeliveriesReqWithDefaults instantiates a new PageStationDeliveriesReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPage

`func (o *PageStationDeliveriesReq) GetPage() PageReq`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PageStationDeliveriesReq) GetPageOk() (*PageReq, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PageStationDeliveriesReq) SetPage(v PageReq)`

SetPage sets Page field to given value.

### HasPage

`func (o *PageStationDeliveriesReq) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetReceiverId

`func (o *PageStationDeliveriesReq) GetReceiverId() string`

GetReceiverId returns the ReceiverId field if non-nil, zero value otherwise.

### GetReceiverIdOk

`func (o *PageStationDeliveriesReq) GetReceiverIdOk() (*string, bool)`

GetReceiverIdOk returns a tuple with the ReceiverId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceiverId

`func (o *PageStationDeliveriesReq) SetReceiverId(v string)`

SetReceiverId sets ReceiverId field to given value.

### HasReceiverId

`func (o *PageStationDeliveriesReq) HasReceiverId() bool`

HasReceiverId returns a boolean if a field has been set.

### GetEventId

`func (o *PageStationDeliveriesReq) GetEventId() string`

GetEventId returns the EventId field if non-nil, zero value otherwise.

### GetEventIdOk

`func (o *PageStationDeliveriesReq) GetEventIdOk() (*string, bool)`

GetEventIdOk returns a tuple with the EventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventId

`func (o *PageStationDeliveriesReq) SetEventId(v string)`

SetEventId sets EventId field to given value.

### HasEventId

`func (o *PageStationDeliveriesReq) HasEventId() bool`

HasEventId returns a boolean if a field has been set.

### GetBatchId

`func (o *PageStationDeliveriesReq) GetBatchId() string`

GetBatchId returns the BatchId field if non-nil, zero value otherwise.

### GetBatchIdOk

`func (o *PageStationDeliveriesReq) GetBatchIdOk() (*string, bool)`

GetBatchIdOk returns a tuple with the BatchId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatchId

`func (o *PageStationDeliveriesReq) SetBatchId(v string)`

SetBatchId sets BatchId field to given value.

### HasBatchId

`func (o *PageStationDeliveriesReq) HasBatchId() bool`

HasBatchId returns a boolean if a field has been set.

### GetNotificationType

`func (o *PageStationDeliveriesReq) GetNotificationType() string`

GetNotificationType returns the NotificationType field if non-nil, zero value otherwise.

### GetNotificationTypeOk

`func (o *PageStationDeliveriesReq) GetNotificationTypeOk() (*string, bool)`

GetNotificationTypeOk returns a tuple with the NotificationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationType

`func (o *PageStationDeliveriesReq) SetNotificationType(v string)`

SetNotificationType sets NotificationType field to given value.

### HasNotificationType

`func (o *PageStationDeliveriesReq) HasNotificationType() bool`

HasNotificationType returns a boolean if a field has been set.

### GetStatus

`func (o *PageStationDeliveriesReq) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *PageStationDeliveriesReq) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *PageStationDeliveriesReq) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *PageStationDeliveriesReq) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetCreatedAfter

`func (o *PageStationDeliveriesReq) GetCreatedAfter() time.Time`

GetCreatedAfter returns the CreatedAfter field if non-nil, zero value otherwise.

### GetCreatedAfterOk

`func (o *PageStationDeliveriesReq) GetCreatedAfterOk() (*time.Time, bool)`

GetCreatedAfterOk returns a tuple with the CreatedAfter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAfter

`func (o *PageStationDeliveriesReq) SetCreatedAfter(v time.Time)`

SetCreatedAfter sets CreatedAfter field to given value.

### HasCreatedAfter

`func (o *PageStationDeliveriesReq) HasCreatedAfter() bool`

HasCreatedAfter returns a boolean if a field has been set.

### GetCreatedBefore

`func (o *PageStationDeliveriesReq) GetCreatedBefore() time.Time`

GetCreatedBefore returns the CreatedBefore field if non-nil, zero value otherwise.

### GetCreatedBeforeOk

`func (o *PageStationDeliveriesReq) GetCreatedBeforeOk() (*time.Time, bool)`

GetCreatedBeforeOk returns a tuple with the CreatedBefore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBefore

`func (o *PageStationDeliveriesReq) SetCreatedBefore(v time.Time)`

SetCreatedBefore sets CreatedBefore field to given value.

### HasCreatedBefore

`func (o *PageStationDeliveriesReq) HasCreatedBefore() bool`

HasCreatedBefore returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


