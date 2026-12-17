# PageLarkWebhookDeliveriesReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Page** | Pointer to [**PageReq**](PageReq.md) | Pagination parameters. | [optional] 
**WebhookId** | Pointer to **string** | Webhook identifier. | [optional] 
**EventId** | Pointer to **string** | Event ID. | [optional] 
**NotificationType** | Pointer to **string** | Notification type. | [optional] 
**Status** | Pointer to **string** | Delivery status. | [optional] 
**CreatedAfter** | Pointer to **time.Time** | Inclusive creation time lower bound. | [optional] 
**CreatedBefore** | Pointer to **time.Time** | Inclusive creation time upper bound. | [optional] 

## Methods

### NewPageLarkWebhookDeliveriesReq

`func NewPageLarkWebhookDeliveriesReq() *PageLarkWebhookDeliveriesReq`

NewPageLarkWebhookDeliveriesReq instantiates a new PageLarkWebhookDeliveriesReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageLarkWebhookDeliveriesReqWithDefaults

`func NewPageLarkWebhookDeliveriesReqWithDefaults() *PageLarkWebhookDeliveriesReq`

NewPageLarkWebhookDeliveriesReqWithDefaults instantiates a new PageLarkWebhookDeliveriesReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPage

`func (o *PageLarkWebhookDeliveriesReq) GetPage() PageReq`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PageLarkWebhookDeliveriesReq) GetPageOk() (*PageReq, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PageLarkWebhookDeliveriesReq) SetPage(v PageReq)`

SetPage sets Page field to given value.

### HasPage

`func (o *PageLarkWebhookDeliveriesReq) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetWebhookId

`func (o *PageLarkWebhookDeliveriesReq) GetWebhookId() string`

GetWebhookId returns the WebhookId field if non-nil, zero value otherwise.

### GetWebhookIdOk

`func (o *PageLarkWebhookDeliveriesReq) GetWebhookIdOk() (*string, bool)`

GetWebhookIdOk returns a tuple with the WebhookId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookId

`func (o *PageLarkWebhookDeliveriesReq) SetWebhookId(v string)`

SetWebhookId sets WebhookId field to given value.

### HasWebhookId

`func (o *PageLarkWebhookDeliveriesReq) HasWebhookId() bool`

HasWebhookId returns a boolean if a field has been set.

### GetEventId

`func (o *PageLarkWebhookDeliveriesReq) GetEventId() string`

GetEventId returns the EventId field if non-nil, zero value otherwise.

### GetEventIdOk

`func (o *PageLarkWebhookDeliveriesReq) GetEventIdOk() (*string, bool)`

GetEventIdOk returns a tuple with the EventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventId

`func (o *PageLarkWebhookDeliveriesReq) SetEventId(v string)`

SetEventId sets EventId field to given value.

### HasEventId

`func (o *PageLarkWebhookDeliveriesReq) HasEventId() bool`

HasEventId returns a boolean if a field has been set.

### GetNotificationType

`func (o *PageLarkWebhookDeliveriesReq) GetNotificationType() string`

GetNotificationType returns the NotificationType field if non-nil, zero value otherwise.

### GetNotificationTypeOk

`func (o *PageLarkWebhookDeliveriesReq) GetNotificationTypeOk() (*string, bool)`

GetNotificationTypeOk returns a tuple with the NotificationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationType

`func (o *PageLarkWebhookDeliveriesReq) SetNotificationType(v string)`

SetNotificationType sets NotificationType field to given value.

### HasNotificationType

`func (o *PageLarkWebhookDeliveriesReq) HasNotificationType() bool`

HasNotificationType returns a boolean if a field has been set.

### GetStatus

`func (o *PageLarkWebhookDeliveriesReq) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *PageLarkWebhookDeliveriesReq) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *PageLarkWebhookDeliveriesReq) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *PageLarkWebhookDeliveriesReq) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetCreatedAfter

`func (o *PageLarkWebhookDeliveriesReq) GetCreatedAfter() time.Time`

GetCreatedAfter returns the CreatedAfter field if non-nil, zero value otherwise.

### GetCreatedAfterOk

`func (o *PageLarkWebhookDeliveriesReq) GetCreatedAfterOk() (*time.Time, bool)`

GetCreatedAfterOk returns a tuple with the CreatedAfter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAfter

`func (o *PageLarkWebhookDeliveriesReq) SetCreatedAfter(v time.Time)`

SetCreatedAfter sets CreatedAfter field to given value.

### HasCreatedAfter

`func (o *PageLarkWebhookDeliveriesReq) HasCreatedAfter() bool`

HasCreatedAfter returns a boolean if a field has been set.

### GetCreatedBefore

`func (o *PageLarkWebhookDeliveriesReq) GetCreatedBefore() time.Time`

GetCreatedBefore returns the CreatedBefore field if non-nil, zero value otherwise.

### GetCreatedBeforeOk

`func (o *PageLarkWebhookDeliveriesReq) GetCreatedBeforeOk() (*time.Time, bool)`

GetCreatedBeforeOk returns a tuple with the CreatedBefore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBefore

`func (o *PageLarkWebhookDeliveriesReq) SetCreatedBefore(v time.Time)`

SetCreatedBefore sets CreatedBefore field to given value.

### HasCreatedBefore

`func (o *PageLarkWebhookDeliveriesReq) HasCreatedBefore() bool`

HasCreatedBefore returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


