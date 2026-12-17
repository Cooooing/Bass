# ReqScheduledTaskExecutionRecordsQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Ids** | Pointer to **[]string** | 执行记录 ID 列表。 | [optional] 
**ScheduledTaskId** | Pointer to **string** | 定时任务 ID。 | [optional] 
**Status** | Pointer to **string** | 执行状态。 | [optional] 
**TriggerType** | Pointer to **string** | 触发类型。 | [optional] 
**ScheduledAtRange** | Pointer to [**TimeRange**](TimeRange.md) | 计划执行时间范围。 | [optional] 
**StartedAtRange** | Pointer to [**TimeRange**](TimeRange.md) | 实际开始时间范围。 | [optional] 
**FinishedAtRange** | Pointer to [**TimeRange**](TimeRange.md) | 实际结束时间范围。 | [optional] 
**DurationMsRange** | Pointer to [**Int64Range**](Int64Range.md) | 执行耗时毫秒范围。 | [optional] 

## Methods

### NewReqScheduledTaskExecutionRecordsQuery

`func NewReqScheduledTaskExecutionRecordsQuery() *ReqScheduledTaskExecutionRecordsQuery`

NewReqScheduledTaskExecutionRecordsQuery instantiates a new ReqScheduledTaskExecutionRecordsQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReqScheduledTaskExecutionRecordsQueryWithDefaults

`func NewReqScheduledTaskExecutionRecordsQueryWithDefaults() *ReqScheduledTaskExecutionRecordsQuery`

NewReqScheduledTaskExecutionRecordsQueryWithDefaults instantiates a new ReqScheduledTaskExecutionRecordsQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIds

`func (o *ReqScheduledTaskExecutionRecordsQuery) GetIds() []string`

GetIds returns the Ids field if non-nil, zero value otherwise.

### GetIdsOk

`func (o *ReqScheduledTaskExecutionRecordsQuery) GetIdsOk() (*[]string, bool)`

GetIdsOk returns a tuple with the Ids field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIds

`func (o *ReqScheduledTaskExecutionRecordsQuery) SetIds(v []string)`

SetIds sets Ids field to given value.

### HasIds

`func (o *ReqScheduledTaskExecutionRecordsQuery) HasIds() bool`

HasIds returns a boolean if a field has been set.

### GetScheduledTaskId

`func (o *ReqScheduledTaskExecutionRecordsQuery) GetScheduledTaskId() string`

GetScheduledTaskId returns the ScheduledTaskId field if non-nil, zero value otherwise.

### GetScheduledTaskIdOk

`func (o *ReqScheduledTaskExecutionRecordsQuery) GetScheduledTaskIdOk() (*string, bool)`

GetScheduledTaskIdOk returns a tuple with the ScheduledTaskId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledTaskId

`func (o *ReqScheduledTaskExecutionRecordsQuery) SetScheduledTaskId(v string)`

SetScheduledTaskId sets ScheduledTaskId field to given value.

### HasScheduledTaskId

`func (o *ReqScheduledTaskExecutionRecordsQuery) HasScheduledTaskId() bool`

HasScheduledTaskId returns a boolean if a field has been set.

### GetStatus

`func (o *ReqScheduledTaskExecutionRecordsQuery) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ReqScheduledTaskExecutionRecordsQuery) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ReqScheduledTaskExecutionRecordsQuery) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *ReqScheduledTaskExecutionRecordsQuery) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTriggerType

`func (o *ReqScheduledTaskExecutionRecordsQuery) GetTriggerType() string`

GetTriggerType returns the TriggerType field if non-nil, zero value otherwise.

### GetTriggerTypeOk

`func (o *ReqScheduledTaskExecutionRecordsQuery) GetTriggerTypeOk() (*string, bool)`

GetTriggerTypeOk returns a tuple with the TriggerType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTriggerType

`func (o *ReqScheduledTaskExecutionRecordsQuery) SetTriggerType(v string)`

SetTriggerType sets TriggerType field to given value.

### HasTriggerType

`func (o *ReqScheduledTaskExecutionRecordsQuery) HasTriggerType() bool`

HasTriggerType returns a boolean if a field has been set.

### GetScheduledAtRange

`func (o *ReqScheduledTaskExecutionRecordsQuery) GetScheduledAtRange() TimeRange`

GetScheduledAtRange returns the ScheduledAtRange field if non-nil, zero value otherwise.

### GetScheduledAtRangeOk

`func (o *ReqScheduledTaskExecutionRecordsQuery) GetScheduledAtRangeOk() (*TimeRange, bool)`

GetScheduledAtRangeOk returns a tuple with the ScheduledAtRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledAtRange

`func (o *ReqScheduledTaskExecutionRecordsQuery) SetScheduledAtRange(v TimeRange)`

SetScheduledAtRange sets ScheduledAtRange field to given value.

### HasScheduledAtRange

`func (o *ReqScheduledTaskExecutionRecordsQuery) HasScheduledAtRange() bool`

HasScheduledAtRange returns a boolean if a field has been set.

### GetStartedAtRange

`func (o *ReqScheduledTaskExecutionRecordsQuery) GetStartedAtRange() TimeRange`

GetStartedAtRange returns the StartedAtRange field if non-nil, zero value otherwise.

### GetStartedAtRangeOk

`func (o *ReqScheduledTaskExecutionRecordsQuery) GetStartedAtRangeOk() (*TimeRange, bool)`

GetStartedAtRangeOk returns a tuple with the StartedAtRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartedAtRange

`func (o *ReqScheduledTaskExecutionRecordsQuery) SetStartedAtRange(v TimeRange)`

SetStartedAtRange sets StartedAtRange field to given value.

### HasStartedAtRange

`func (o *ReqScheduledTaskExecutionRecordsQuery) HasStartedAtRange() bool`

HasStartedAtRange returns a boolean if a field has been set.

### GetFinishedAtRange

`func (o *ReqScheduledTaskExecutionRecordsQuery) GetFinishedAtRange() TimeRange`

GetFinishedAtRange returns the FinishedAtRange field if non-nil, zero value otherwise.

### GetFinishedAtRangeOk

`func (o *ReqScheduledTaskExecutionRecordsQuery) GetFinishedAtRangeOk() (*TimeRange, bool)`

GetFinishedAtRangeOk returns a tuple with the FinishedAtRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFinishedAtRange

`func (o *ReqScheduledTaskExecutionRecordsQuery) SetFinishedAtRange(v TimeRange)`

SetFinishedAtRange sets FinishedAtRange field to given value.

### HasFinishedAtRange

`func (o *ReqScheduledTaskExecutionRecordsQuery) HasFinishedAtRange() bool`

HasFinishedAtRange returns a boolean if a field has been set.

### GetDurationMsRange

`func (o *ReqScheduledTaskExecutionRecordsQuery) GetDurationMsRange() Int64Range`

GetDurationMsRange returns the DurationMsRange field if non-nil, zero value otherwise.

### GetDurationMsRangeOk

`func (o *ReqScheduledTaskExecutionRecordsQuery) GetDurationMsRangeOk() (*Int64Range, bool)`

GetDurationMsRangeOk returns a tuple with the DurationMsRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationMsRange

`func (o *ReqScheduledTaskExecutionRecordsQuery) SetDurationMsRange(v Int64Range)`

SetDurationMsRange sets DurationMsRange field to given value.

### HasDurationMsRange

`func (o *ReqScheduledTaskExecutionRecordsQuery) HasDurationMsRange() bool`

HasDurationMsRange returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


