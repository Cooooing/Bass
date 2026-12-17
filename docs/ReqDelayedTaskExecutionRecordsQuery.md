# ReqDelayedTaskExecutionRecordsQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DelayedTaskId** | Pointer to **string** | 延迟任务 ID。 | [optional] 
**IdempotencyKey** | Pointer to **string** | 本次延迟执行幂等键。 | [optional] 
**Status** | Pointer to **string** | 执行状态。 | [optional] 
**TriggerType** | Pointer to **string** | 触发类型。 | [optional] 
**ScheduledAtRange** | Pointer to [**TimeRange**](TimeRange.md) | 计划执行时间范围。 | [optional] 
**StartedAtRange** | Pointer to [**TimeRange**](TimeRange.md) | 实际开始时间范围。 | [optional] 
**FinishedAtRange** | Pointer to [**TimeRange**](TimeRange.md) | 实际结束时间范围。 | [optional] 
**DurationMsRange** | Pointer to [**Int64Range**](Int64Range.md) | 执行耗时毫秒范围。 | [optional] 

## Methods

### NewReqDelayedTaskExecutionRecordsQuery

`func NewReqDelayedTaskExecutionRecordsQuery() *ReqDelayedTaskExecutionRecordsQuery`

NewReqDelayedTaskExecutionRecordsQuery instantiates a new ReqDelayedTaskExecutionRecordsQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReqDelayedTaskExecutionRecordsQueryWithDefaults

`func NewReqDelayedTaskExecutionRecordsQueryWithDefaults() *ReqDelayedTaskExecutionRecordsQuery`

NewReqDelayedTaskExecutionRecordsQueryWithDefaults instantiates a new ReqDelayedTaskExecutionRecordsQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDelayedTaskId

`func (o *ReqDelayedTaskExecutionRecordsQuery) GetDelayedTaskId() string`

GetDelayedTaskId returns the DelayedTaskId field if non-nil, zero value otherwise.

### GetDelayedTaskIdOk

`func (o *ReqDelayedTaskExecutionRecordsQuery) GetDelayedTaskIdOk() (*string, bool)`

GetDelayedTaskIdOk returns a tuple with the DelayedTaskId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDelayedTaskId

`func (o *ReqDelayedTaskExecutionRecordsQuery) SetDelayedTaskId(v string)`

SetDelayedTaskId sets DelayedTaskId field to given value.

### HasDelayedTaskId

`func (o *ReqDelayedTaskExecutionRecordsQuery) HasDelayedTaskId() bool`

HasDelayedTaskId returns a boolean if a field has been set.

### GetIdempotencyKey

`func (o *ReqDelayedTaskExecutionRecordsQuery) GetIdempotencyKey() string`

GetIdempotencyKey returns the IdempotencyKey field if non-nil, zero value otherwise.

### GetIdempotencyKeyOk

`func (o *ReqDelayedTaskExecutionRecordsQuery) GetIdempotencyKeyOk() (*string, bool)`

GetIdempotencyKeyOk returns a tuple with the IdempotencyKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdempotencyKey

`func (o *ReqDelayedTaskExecutionRecordsQuery) SetIdempotencyKey(v string)`

SetIdempotencyKey sets IdempotencyKey field to given value.

### HasIdempotencyKey

`func (o *ReqDelayedTaskExecutionRecordsQuery) HasIdempotencyKey() bool`

HasIdempotencyKey returns a boolean if a field has been set.

### GetStatus

`func (o *ReqDelayedTaskExecutionRecordsQuery) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ReqDelayedTaskExecutionRecordsQuery) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ReqDelayedTaskExecutionRecordsQuery) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *ReqDelayedTaskExecutionRecordsQuery) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTriggerType

`func (o *ReqDelayedTaskExecutionRecordsQuery) GetTriggerType() string`

GetTriggerType returns the TriggerType field if non-nil, zero value otherwise.

### GetTriggerTypeOk

`func (o *ReqDelayedTaskExecutionRecordsQuery) GetTriggerTypeOk() (*string, bool)`

GetTriggerTypeOk returns a tuple with the TriggerType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTriggerType

`func (o *ReqDelayedTaskExecutionRecordsQuery) SetTriggerType(v string)`

SetTriggerType sets TriggerType field to given value.

### HasTriggerType

`func (o *ReqDelayedTaskExecutionRecordsQuery) HasTriggerType() bool`

HasTriggerType returns a boolean if a field has been set.

### GetScheduledAtRange

`func (o *ReqDelayedTaskExecutionRecordsQuery) GetScheduledAtRange() TimeRange`

GetScheduledAtRange returns the ScheduledAtRange field if non-nil, zero value otherwise.

### GetScheduledAtRangeOk

`func (o *ReqDelayedTaskExecutionRecordsQuery) GetScheduledAtRangeOk() (*TimeRange, bool)`

GetScheduledAtRangeOk returns a tuple with the ScheduledAtRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledAtRange

`func (o *ReqDelayedTaskExecutionRecordsQuery) SetScheduledAtRange(v TimeRange)`

SetScheduledAtRange sets ScheduledAtRange field to given value.

### HasScheduledAtRange

`func (o *ReqDelayedTaskExecutionRecordsQuery) HasScheduledAtRange() bool`

HasScheduledAtRange returns a boolean if a field has been set.

### GetStartedAtRange

`func (o *ReqDelayedTaskExecutionRecordsQuery) GetStartedAtRange() TimeRange`

GetStartedAtRange returns the StartedAtRange field if non-nil, zero value otherwise.

### GetStartedAtRangeOk

`func (o *ReqDelayedTaskExecutionRecordsQuery) GetStartedAtRangeOk() (*TimeRange, bool)`

GetStartedAtRangeOk returns a tuple with the StartedAtRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartedAtRange

`func (o *ReqDelayedTaskExecutionRecordsQuery) SetStartedAtRange(v TimeRange)`

SetStartedAtRange sets StartedAtRange field to given value.

### HasStartedAtRange

`func (o *ReqDelayedTaskExecutionRecordsQuery) HasStartedAtRange() bool`

HasStartedAtRange returns a boolean if a field has been set.

### GetFinishedAtRange

`func (o *ReqDelayedTaskExecutionRecordsQuery) GetFinishedAtRange() TimeRange`

GetFinishedAtRange returns the FinishedAtRange field if non-nil, zero value otherwise.

### GetFinishedAtRangeOk

`func (o *ReqDelayedTaskExecutionRecordsQuery) GetFinishedAtRangeOk() (*TimeRange, bool)`

GetFinishedAtRangeOk returns a tuple with the FinishedAtRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFinishedAtRange

`func (o *ReqDelayedTaskExecutionRecordsQuery) SetFinishedAtRange(v TimeRange)`

SetFinishedAtRange sets FinishedAtRange field to given value.

### HasFinishedAtRange

`func (o *ReqDelayedTaskExecutionRecordsQuery) HasFinishedAtRange() bool`

HasFinishedAtRange returns a boolean if a field has been set.

### GetDurationMsRange

`func (o *ReqDelayedTaskExecutionRecordsQuery) GetDurationMsRange() Int64Range`

GetDurationMsRange returns the DurationMsRange field if non-nil, zero value otherwise.

### GetDurationMsRangeOk

`func (o *ReqDelayedTaskExecutionRecordsQuery) GetDurationMsRangeOk() (*Int64Range, bool)`

GetDurationMsRangeOk returns a tuple with the DurationMsRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationMsRange

`func (o *ReqDelayedTaskExecutionRecordsQuery) SetDurationMsRange(v Int64Range)`

SetDurationMsRange sets DurationMsRange field to given value.

### HasDurationMsRange

`func (o *ReqDelayedTaskExecutionRecordsQuery) HasDurationMsRange() bool`

HasDurationMsRange returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


