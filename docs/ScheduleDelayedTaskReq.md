# ScheduleDelayedTaskReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**HandlerName** | Pointer to **string** | 代码内任务处理器。 | [optional] 
**Payload** | Pointer to **string** | 本次执行参数，JSON 字符串。 | [optional] 
**ScheduledAt** | Pointer to **time.Time** | 计划执行时间 | [optional] 
**IdempotencyKey** | Pointer to **string** | 本次延迟执行幂等键 | [optional] 
**BusinessKey** | Pointer to **string** | 业务对象关联键，用于替换未完成执行 | [optional] 

## Methods

### NewScheduleDelayedTaskReq

`func NewScheduleDelayedTaskReq() *ScheduleDelayedTaskReq`

NewScheduleDelayedTaskReq instantiates a new ScheduleDelayedTaskReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleDelayedTaskReqWithDefaults

`func NewScheduleDelayedTaskReqWithDefaults() *ScheduleDelayedTaskReq`

NewScheduleDelayedTaskReqWithDefaults instantiates a new ScheduleDelayedTaskReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHandlerName

`func (o *ScheduleDelayedTaskReq) GetHandlerName() string`

GetHandlerName returns the HandlerName field if non-nil, zero value otherwise.

### GetHandlerNameOk

`func (o *ScheduleDelayedTaskReq) GetHandlerNameOk() (*string, bool)`

GetHandlerNameOk returns a tuple with the HandlerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandlerName

`func (o *ScheduleDelayedTaskReq) SetHandlerName(v string)`

SetHandlerName sets HandlerName field to given value.

### HasHandlerName

`func (o *ScheduleDelayedTaskReq) HasHandlerName() bool`

HasHandlerName returns a boolean if a field has been set.

### GetPayload

`func (o *ScheduleDelayedTaskReq) GetPayload() string`

GetPayload returns the Payload field if non-nil, zero value otherwise.

### GetPayloadOk

`func (o *ScheduleDelayedTaskReq) GetPayloadOk() (*string, bool)`

GetPayloadOk returns a tuple with the Payload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPayload

`func (o *ScheduleDelayedTaskReq) SetPayload(v string)`

SetPayload sets Payload field to given value.

### HasPayload

`func (o *ScheduleDelayedTaskReq) HasPayload() bool`

HasPayload returns a boolean if a field has been set.

### GetScheduledAt

`func (o *ScheduleDelayedTaskReq) GetScheduledAt() time.Time`

GetScheduledAt returns the ScheduledAt field if non-nil, zero value otherwise.

### GetScheduledAtOk

`func (o *ScheduleDelayedTaskReq) GetScheduledAtOk() (*time.Time, bool)`

GetScheduledAtOk returns a tuple with the ScheduledAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledAt

`func (o *ScheduleDelayedTaskReq) SetScheduledAt(v time.Time)`

SetScheduledAt sets ScheduledAt field to given value.

### HasScheduledAt

`func (o *ScheduleDelayedTaskReq) HasScheduledAt() bool`

HasScheduledAt returns a boolean if a field has been set.

### GetIdempotencyKey

`func (o *ScheduleDelayedTaskReq) GetIdempotencyKey() string`

GetIdempotencyKey returns the IdempotencyKey field if non-nil, zero value otherwise.

### GetIdempotencyKeyOk

`func (o *ScheduleDelayedTaskReq) GetIdempotencyKeyOk() (*string, bool)`

GetIdempotencyKeyOk returns a tuple with the IdempotencyKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdempotencyKey

`func (o *ScheduleDelayedTaskReq) SetIdempotencyKey(v string)`

SetIdempotencyKey sets IdempotencyKey field to given value.

### HasIdempotencyKey

`func (o *ScheduleDelayedTaskReq) HasIdempotencyKey() bool`

HasIdempotencyKey returns a boolean if a field has been set.

### GetBusinessKey

`func (o *ScheduleDelayedTaskReq) GetBusinessKey() string`

GetBusinessKey returns the BusinessKey field if non-nil, zero value otherwise.

### GetBusinessKeyOk

`func (o *ScheduleDelayedTaskReq) GetBusinessKeyOk() (*string, bool)`

GetBusinessKeyOk returns a tuple with the BusinessKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBusinessKey

`func (o *ScheduleDelayedTaskReq) SetBusinessKey(v string)`

SetBusinessKey sets BusinessKey field to given value.

### HasBusinessKey

`func (o *ScheduleDelayedTaskReq) HasBusinessKey() bool`

HasBusinessKey returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


