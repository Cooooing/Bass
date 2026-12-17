# TriggerDelayedTaskReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**HandlerName** | Pointer to **string** | 代码内任务处理器。 | [optional] 
**Payload** | Pointer to **string** | 手动触发参数，空值使用空对象。 | [optional] 
**BusinessKey** | Pointer to **string** | 业务对象关联键；传入时会替换尚未完成的同业务执行。 | [optional] 

## Methods

### NewTriggerDelayedTaskReq

`func NewTriggerDelayedTaskReq() *TriggerDelayedTaskReq`

NewTriggerDelayedTaskReq instantiates a new TriggerDelayedTaskReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTriggerDelayedTaskReqWithDefaults

`func NewTriggerDelayedTaskReqWithDefaults() *TriggerDelayedTaskReq`

NewTriggerDelayedTaskReqWithDefaults instantiates a new TriggerDelayedTaskReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHandlerName

`func (o *TriggerDelayedTaskReq) GetHandlerName() string`

GetHandlerName returns the HandlerName field if non-nil, zero value otherwise.

### GetHandlerNameOk

`func (o *TriggerDelayedTaskReq) GetHandlerNameOk() (*string, bool)`

GetHandlerNameOk returns a tuple with the HandlerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandlerName

`func (o *TriggerDelayedTaskReq) SetHandlerName(v string)`

SetHandlerName sets HandlerName field to given value.

### HasHandlerName

`func (o *TriggerDelayedTaskReq) HasHandlerName() bool`

HasHandlerName returns a boolean if a field has been set.

### GetPayload

`func (o *TriggerDelayedTaskReq) GetPayload() string`

GetPayload returns the Payload field if non-nil, zero value otherwise.

### GetPayloadOk

`func (o *TriggerDelayedTaskReq) GetPayloadOk() (*string, bool)`

GetPayloadOk returns a tuple with the Payload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPayload

`func (o *TriggerDelayedTaskReq) SetPayload(v string)`

SetPayload sets Payload field to given value.

### HasPayload

`func (o *TriggerDelayedTaskReq) HasPayload() bool`

HasPayload returns a boolean if a field has been set.

### GetBusinessKey

`func (o *TriggerDelayedTaskReq) GetBusinessKey() string`

GetBusinessKey returns the BusinessKey field if non-nil, zero value otherwise.

### GetBusinessKeyOk

`func (o *TriggerDelayedTaskReq) GetBusinessKeyOk() (*string, bool)`

GetBusinessKeyOk returns a tuple with the BusinessKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBusinessKey

`func (o *TriggerDelayedTaskReq) SetBusinessKey(v string)`

SetBusinessKey sets BusinessKey field to given value.

### HasBusinessKey

`func (o *TriggerDelayedTaskReq) HasBusinessKey() bool`

HasBusinessKey returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


