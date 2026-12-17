# TriggerScheduledTaskReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**HandlerName** | Pointer to **string** | 代码内任务处理器。 | [optional] 
**Payload** | Pointer to **string** | 手动触发参数，空值使用默认参数。 | [optional] 

## Methods

### NewTriggerScheduledTaskReq

`func NewTriggerScheduledTaskReq() *TriggerScheduledTaskReq`

NewTriggerScheduledTaskReq instantiates a new TriggerScheduledTaskReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTriggerScheduledTaskReqWithDefaults

`func NewTriggerScheduledTaskReqWithDefaults() *TriggerScheduledTaskReq`

NewTriggerScheduledTaskReqWithDefaults instantiates a new TriggerScheduledTaskReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHandlerName

`func (o *TriggerScheduledTaskReq) GetHandlerName() string`

GetHandlerName returns the HandlerName field if non-nil, zero value otherwise.

### GetHandlerNameOk

`func (o *TriggerScheduledTaskReq) GetHandlerNameOk() (*string, bool)`

GetHandlerNameOk returns a tuple with the HandlerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandlerName

`func (o *TriggerScheduledTaskReq) SetHandlerName(v string)`

SetHandlerName sets HandlerName field to given value.

### HasHandlerName

`func (o *TriggerScheduledTaskReq) HasHandlerName() bool`

HasHandlerName returns a boolean if a field has been set.

### GetPayload

`func (o *TriggerScheduledTaskReq) GetPayload() string`

GetPayload returns the Payload field if non-nil, zero value otherwise.

### GetPayloadOk

`func (o *TriggerScheduledTaskReq) GetPayloadOk() (*string, bool)`

GetPayloadOk returns a tuple with the Payload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPayload

`func (o *TriggerScheduledTaskReq) SetPayload(v string)`

SetPayload sets Payload field to given value.

### HasPayload

`func (o *TriggerScheduledTaskReq) HasPayload() bool`

HasPayload returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


