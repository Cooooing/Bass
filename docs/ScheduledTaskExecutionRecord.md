# ScheduledTaskExecutionRecord

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | 执行记录 ID。 | [optional] 
**ScheduledTaskId** | Pointer to **string** | 定时任务 ID。 | [optional] 
**ScheduledTaskVersion** | Pointer to **string** | 定时任务配置版本。 | [optional] 
**TriggerType** | Pointer to **string** | 触发类型。 | [optional] 
**ScheduleKey** | Pointer to **string** | 调度消息唯一键。 | [optional] 
**ScheduledAt** | Pointer to **time.Time** | 计划执行时间。 | [optional] 
**StartedAt** | Pointer to **time.Time** | 开始时间。 | [optional] 
**FinishedAt** | Pointer to **time.Time** | 结束时间。 | [optional] 
**DurationMs** | Pointer to **string** | 执行耗时毫秒。 | [optional] 
**Status** | Pointer to **string** | 执行状态。 | [optional] 
**Attempt** | Pointer to **int32** | 当前尝试次数。 | [optional] 
**MaxAttempts** | Pointer to **int32** | 最大尝试次数。 | [optional] 
**TimeoutSeconds** | Pointer to **int32** | 执行超时秒数。 | [optional] 
**WorkerId** | Pointer to **string** | 执行节点标识。 | [optional] 
**Payload** | Pointer to **string** | 执行参数快照。 | [optional] 
**LastError** | Pointer to **string** | 最近错误摘要。 | [optional] 
**TraceId** | Pointer to **string** | 链路追踪标识。 | [optional] 
**MisfirePolicy** | Pointer to **string** | 错过计划时间后的处理策略。 | [optional] 
**StaleAfterSeconds** | Pointer to **int32** | 过期判断秒数；空值表示不过期。 | [optional] 
**OperatorId** | Pointer to **string** | 手动触发操作人 ID；自动调度为 0。 | [optional] 
**CanceledById** | Pointer to **string** | 取消操作人 ID；未取消为 0。 | [optional] 
**CreatedAt** | Pointer to **time.Time** | 创建时间。 | [optional] 
**UpdatedAt** | Pointer to **time.Time** | 更新时间。 | [optional] 
**TaskTitle** | Pointer to **string** | 关联定时任务的名称。 | [optional] 
**OperatorName** | Pointer to **string** | 发起人的用户名。 | [optional] 
**CanceledByName** | Pointer to **string** | 取消人的用户名。 | [optional] 
**TaskHandlerName** | Pointer to **string** | 关联任务的处理器，用于按原处理器重新触发。 | [optional] 

## Methods

### NewScheduledTaskExecutionRecord

`func NewScheduledTaskExecutionRecord() *ScheduledTaskExecutionRecord`

NewScheduledTaskExecutionRecord instantiates a new ScheduledTaskExecutionRecord object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduledTaskExecutionRecordWithDefaults

`func NewScheduledTaskExecutionRecordWithDefaults() *ScheduledTaskExecutionRecord`

NewScheduledTaskExecutionRecordWithDefaults instantiates a new ScheduledTaskExecutionRecord object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ScheduledTaskExecutionRecord) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ScheduledTaskExecutionRecord) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ScheduledTaskExecutionRecord) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ScheduledTaskExecutionRecord) HasId() bool`

HasId returns a boolean if a field has been set.

### GetScheduledTaskId

`func (o *ScheduledTaskExecutionRecord) GetScheduledTaskId() string`

GetScheduledTaskId returns the ScheduledTaskId field if non-nil, zero value otherwise.

### GetScheduledTaskIdOk

`func (o *ScheduledTaskExecutionRecord) GetScheduledTaskIdOk() (*string, bool)`

GetScheduledTaskIdOk returns a tuple with the ScheduledTaskId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledTaskId

`func (o *ScheduledTaskExecutionRecord) SetScheduledTaskId(v string)`

SetScheduledTaskId sets ScheduledTaskId field to given value.

### HasScheduledTaskId

`func (o *ScheduledTaskExecutionRecord) HasScheduledTaskId() bool`

HasScheduledTaskId returns a boolean if a field has been set.

### GetScheduledTaskVersion

`func (o *ScheduledTaskExecutionRecord) GetScheduledTaskVersion() string`

GetScheduledTaskVersion returns the ScheduledTaskVersion field if non-nil, zero value otherwise.

### GetScheduledTaskVersionOk

`func (o *ScheduledTaskExecutionRecord) GetScheduledTaskVersionOk() (*string, bool)`

GetScheduledTaskVersionOk returns a tuple with the ScheduledTaskVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledTaskVersion

`func (o *ScheduledTaskExecutionRecord) SetScheduledTaskVersion(v string)`

SetScheduledTaskVersion sets ScheduledTaskVersion field to given value.

### HasScheduledTaskVersion

`func (o *ScheduledTaskExecutionRecord) HasScheduledTaskVersion() bool`

HasScheduledTaskVersion returns a boolean if a field has been set.

### GetTriggerType

`func (o *ScheduledTaskExecutionRecord) GetTriggerType() string`

GetTriggerType returns the TriggerType field if non-nil, zero value otherwise.

### GetTriggerTypeOk

`func (o *ScheduledTaskExecutionRecord) GetTriggerTypeOk() (*string, bool)`

GetTriggerTypeOk returns a tuple with the TriggerType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTriggerType

`func (o *ScheduledTaskExecutionRecord) SetTriggerType(v string)`

SetTriggerType sets TriggerType field to given value.

### HasTriggerType

`func (o *ScheduledTaskExecutionRecord) HasTriggerType() bool`

HasTriggerType returns a boolean if a field has been set.

### GetScheduleKey

`func (o *ScheduledTaskExecutionRecord) GetScheduleKey() string`

GetScheduleKey returns the ScheduleKey field if non-nil, zero value otherwise.

### GetScheduleKeyOk

`func (o *ScheduledTaskExecutionRecord) GetScheduleKeyOk() (*string, bool)`

GetScheduleKeyOk returns a tuple with the ScheduleKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduleKey

`func (o *ScheduledTaskExecutionRecord) SetScheduleKey(v string)`

SetScheduleKey sets ScheduleKey field to given value.

### HasScheduleKey

`func (o *ScheduledTaskExecutionRecord) HasScheduleKey() bool`

HasScheduleKey returns a boolean if a field has been set.

### GetScheduledAt

`func (o *ScheduledTaskExecutionRecord) GetScheduledAt() time.Time`

GetScheduledAt returns the ScheduledAt field if non-nil, zero value otherwise.

### GetScheduledAtOk

`func (o *ScheduledTaskExecutionRecord) GetScheduledAtOk() (*time.Time, bool)`

GetScheduledAtOk returns a tuple with the ScheduledAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledAt

`func (o *ScheduledTaskExecutionRecord) SetScheduledAt(v time.Time)`

SetScheduledAt sets ScheduledAt field to given value.

### HasScheduledAt

`func (o *ScheduledTaskExecutionRecord) HasScheduledAt() bool`

HasScheduledAt returns a boolean if a field has been set.

### GetStartedAt

`func (o *ScheduledTaskExecutionRecord) GetStartedAt() time.Time`

GetStartedAt returns the StartedAt field if non-nil, zero value otherwise.

### GetStartedAtOk

`func (o *ScheduledTaskExecutionRecord) GetStartedAtOk() (*time.Time, bool)`

GetStartedAtOk returns a tuple with the StartedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartedAt

`func (o *ScheduledTaskExecutionRecord) SetStartedAt(v time.Time)`

SetStartedAt sets StartedAt field to given value.

### HasStartedAt

`func (o *ScheduledTaskExecutionRecord) HasStartedAt() bool`

HasStartedAt returns a boolean if a field has been set.

### GetFinishedAt

`func (o *ScheduledTaskExecutionRecord) GetFinishedAt() time.Time`

GetFinishedAt returns the FinishedAt field if non-nil, zero value otherwise.

### GetFinishedAtOk

`func (o *ScheduledTaskExecutionRecord) GetFinishedAtOk() (*time.Time, bool)`

GetFinishedAtOk returns a tuple with the FinishedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFinishedAt

`func (o *ScheduledTaskExecutionRecord) SetFinishedAt(v time.Time)`

SetFinishedAt sets FinishedAt field to given value.

### HasFinishedAt

`func (o *ScheduledTaskExecutionRecord) HasFinishedAt() bool`

HasFinishedAt returns a boolean if a field has been set.

### GetDurationMs

`func (o *ScheduledTaskExecutionRecord) GetDurationMs() string`

GetDurationMs returns the DurationMs field if non-nil, zero value otherwise.

### GetDurationMsOk

`func (o *ScheduledTaskExecutionRecord) GetDurationMsOk() (*string, bool)`

GetDurationMsOk returns a tuple with the DurationMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationMs

`func (o *ScheduledTaskExecutionRecord) SetDurationMs(v string)`

SetDurationMs sets DurationMs field to given value.

### HasDurationMs

`func (o *ScheduledTaskExecutionRecord) HasDurationMs() bool`

HasDurationMs returns a boolean if a field has been set.

### GetStatus

`func (o *ScheduledTaskExecutionRecord) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ScheduledTaskExecutionRecord) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ScheduledTaskExecutionRecord) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *ScheduledTaskExecutionRecord) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetAttempt

`func (o *ScheduledTaskExecutionRecord) GetAttempt() int32`

GetAttempt returns the Attempt field if non-nil, zero value otherwise.

### GetAttemptOk

`func (o *ScheduledTaskExecutionRecord) GetAttemptOk() (*int32, bool)`

GetAttemptOk returns a tuple with the Attempt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttempt

`func (o *ScheduledTaskExecutionRecord) SetAttempt(v int32)`

SetAttempt sets Attempt field to given value.

### HasAttempt

`func (o *ScheduledTaskExecutionRecord) HasAttempt() bool`

HasAttempt returns a boolean if a field has been set.

### GetMaxAttempts

`func (o *ScheduledTaskExecutionRecord) GetMaxAttempts() int32`

GetMaxAttempts returns the MaxAttempts field if non-nil, zero value otherwise.

### GetMaxAttemptsOk

`func (o *ScheduledTaskExecutionRecord) GetMaxAttemptsOk() (*int32, bool)`

GetMaxAttemptsOk returns a tuple with the MaxAttempts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxAttempts

`func (o *ScheduledTaskExecutionRecord) SetMaxAttempts(v int32)`

SetMaxAttempts sets MaxAttempts field to given value.

### HasMaxAttempts

`func (o *ScheduledTaskExecutionRecord) HasMaxAttempts() bool`

HasMaxAttempts returns a boolean if a field has been set.

### GetTimeoutSeconds

`func (o *ScheduledTaskExecutionRecord) GetTimeoutSeconds() int32`

GetTimeoutSeconds returns the TimeoutSeconds field if non-nil, zero value otherwise.

### GetTimeoutSecondsOk

`func (o *ScheduledTaskExecutionRecord) GetTimeoutSecondsOk() (*int32, bool)`

GetTimeoutSecondsOk returns a tuple with the TimeoutSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeoutSeconds

`func (o *ScheduledTaskExecutionRecord) SetTimeoutSeconds(v int32)`

SetTimeoutSeconds sets TimeoutSeconds field to given value.

### HasTimeoutSeconds

`func (o *ScheduledTaskExecutionRecord) HasTimeoutSeconds() bool`

HasTimeoutSeconds returns a boolean if a field has been set.

### GetWorkerId

`func (o *ScheduledTaskExecutionRecord) GetWorkerId() string`

GetWorkerId returns the WorkerId field if non-nil, zero value otherwise.

### GetWorkerIdOk

`func (o *ScheduledTaskExecutionRecord) GetWorkerIdOk() (*string, bool)`

GetWorkerIdOk returns a tuple with the WorkerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkerId

`func (o *ScheduledTaskExecutionRecord) SetWorkerId(v string)`

SetWorkerId sets WorkerId field to given value.

### HasWorkerId

`func (o *ScheduledTaskExecutionRecord) HasWorkerId() bool`

HasWorkerId returns a boolean if a field has been set.

### GetPayload

`func (o *ScheduledTaskExecutionRecord) GetPayload() string`

GetPayload returns the Payload field if non-nil, zero value otherwise.

### GetPayloadOk

`func (o *ScheduledTaskExecutionRecord) GetPayloadOk() (*string, bool)`

GetPayloadOk returns a tuple with the Payload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPayload

`func (o *ScheduledTaskExecutionRecord) SetPayload(v string)`

SetPayload sets Payload field to given value.

### HasPayload

`func (o *ScheduledTaskExecutionRecord) HasPayload() bool`

HasPayload returns a boolean if a field has been set.

### GetLastError

`func (o *ScheduledTaskExecutionRecord) GetLastError() string`

GetLastError returns the LastError field if non-nil, zero value otherwise.

### GetLastErrorOk

`func (o *ScheduledTaskExecutionRecord) GetLastErrorOk() (*string, bool)`

GetLastErrorOk returns a tuple with the LastError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastError

`func (o *ScheduledTaskExecutionRecord) SetLastError(v string)`

SetLastError sets LastError field to given value.

### HasLastError

`func (o *ScheduledTaskExecutionRecord) HasLastError() bool`

HasLastError returns a boolean if a field has been set.

### GetTraceId

`func (o *ScheduledTaskExecutionRecord) GetTraceId() string`

GetTraceId returns the TraceId field if non-nil, zero value otherwise.

### GetTraceIdOk

`func (o *ScheduledTaskExecutionRecord) GetTraceIdOk() (*string, bool)`

GetTraceIdOk returns a tuple with the TraceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTraceId

`func (o *ScheduledTaskExecutionRecord) SetTraceId(v string)`

SetTraceId sets TraceId field to given value.

### HasTraceId

`func (o *ScheduledTaskExecutionRecord) HasTraceId() bool`

HasTraceId returns a boolean if a field has been set.

### GetMisfirePolicy

`func (o *ScheduledTaskExecutionRecord) GetMisfirePolicy() string`

GetMisfirePolicy returns the MisfirePolicy field if non-nil, zero value otherwise.

### GetMisfirePolicyOk

`func (o *ScheduledTaskExecutionRecord) GetMisfirePolicyOk() (*string, bool)`

GetMisfirePolicyOk returns a tuple with the MisfirePolicy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMisfirePolicy

`func (o *ScheduledTaskExecutionRecord) SetMisfirePolicy(v string)`

SetMisfirePolicy sets MisfirePolicy field to given value.

### HasMisfirePolicy

`func (o *ScheduledTaskExecutionRecord) HasMisfirePolicy() bool`

HasMisfirePolicy returns a boolean if a field has been set.

### GetStaleAfterSeconds

`func (o *ScheduledTaskExecutionRecord) GetStaleAfterSeconds() int32`

GetStaleAfterSeconds returns the StaleAfterSeconds field if non-nil, zero value otherwise.

### GetStaleAfterSecondsOk

`func (o *ScheduledTaskExecutionRecord) GetStaleAfterSecondsOk() (*int32, bool)`

GetStaleAfterSecondsOk returns a tuple with the StaleAfterSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStaleAfterSeconds

`func (o *ScheduledTaskExecutionRecord) SetStaleAfterSeconds(v int32)`

SetStaleAfterSeconds sets StaleAfterSeconds field to given value.

### HasStaleAfterSeconds

`func (o *ScheduledTaskExecutionRecord) HasStaleAfterSeconds() bool`

HasStaleAfterSeconds returns a boolean if a field has been set.

### GetOperatorId

`func (o *ScheduledTaskExecutionRecord) GetOperatorId() string`

GetOperatorId returns the OperatorId field if non-nil, zero value otherwise.

### GetOperatorIdOk

`func (o *ScheduledTaskExecutionRecord) GetOperatorIdOk() (*string, bool)`

GetOperatorIdOk returns a tuple with the OperatorId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperatorId

`func (o *ScheduledTaskExecutionRecord) SetOperatorId(v string)`

SetOperatorId sets OperatorId field to given value.

### HasOperatorId

`func (o *ScheduledTaskExecutionRecord) HasOperatorId() bool`

HasOperatorId returns a boolean if a field has been set.

### GetCanceledById

`func (o *ScheduledTaskExecutionRecord) GetCanceledById() string`

GetCanceledById returns the CanceledById field if non-nil, zero value otherwise.

### GetCanceledByIdOk

`func (o *ScheduledTaskExecutionRecord) GetCanceledByIdOk() (*string, bool)`

GetCanceledByIdOk returns a tuple with the CanceledById field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanceledById

`func (o *ScheduledTaskExecutionRecord) SetCanceledById(v string)`

SetCanceledById sets CanceledById field to given value.

### HasCanceledById

`func (o *ScheduledTaskExecutionRecord) HasCanceledById() bool`

HasCanceledById returns a boolean if a field has been set.

### GetCreatedAt

`func (o *ScheduledTaskExecutionRecord) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ScheduledTaskExecutionRecord) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ScheduledTaskExecutionRecord) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *ScheduledTaskExecutionRecord) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *ScheduledTaskExecutionRecord) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ScheduledTaskExecutionRecord) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ScheduledTaskExecutionRecord) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *ScheduledTaskExecutionRecord) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetTaskTitle

`func (o *ScheduledTaskExecutionRecord) GetTaskTitle() string`

GetTaskTitle returns the TaskTitle field if non-nil, zero value otherwise.

### GetTaskTitleOk

`func (o *ScheduledTaskExecutionRecord) GetTaskTitleOk() (*string, bool)`

GetTaskTitleOk returns a tuple with the TaskTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaskTitle

`func (o *ScheduledTaskExecutionRecord) SetTaskTitle(v string)`

SetTaskTitle sets TaskTitle field to given value.

### HasTaskTitle

`func (o *ScheduledTaskExecutionRecord) HasTaskTitle() bool`

HasTaskTitle returns a boolean if a field has been set.

### GetOperatorName

`func (o *ScheduledTaskExecutionRecord) GetOperatorName() string`

GetOperatorName returns the OperatorName field if non-nil, zero value otherwise.

### GetOperatorNameOk

`func (o *ScheduledTaskExecutionRecord) GetOperatorNameOk() (*string, bool)`

GetOperatorNameOk returns a tuple with the OperatorName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperatorName

`func (o *ScheduledTaskExecutionRecord) SetOperatorName(v string)`

SetOperatorName sets OperatorName field to given value.

### HasOperatorName

`func (o *ScheduledTaskExecutionRecord) HasOperatorName() bool`

HasOperatorName returns a boolean if a field has been set.

### GetCanceledByName

`func (o *ScheduledTaskExecutionRecord) GetCanceledByName() string`

GetCanceledByName returns the CanceledByName field if non-nil, zero value otherwise.

### GetCanceledByNameOk

`func (o *ScheduledTaskExecutionRecord) GetCanceledByNameOk() (*string, bool)`

GetCanceledByNameOk returns a tuple with the CanceledByName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanceledByName

`func (o *ScheduledTaskExecutionRecord) SetCanceledByName(v string)`

SetCanceledByName sets CanceledByName field to given value.

### HasCanceledByName

`func (o *ScheduledTaskExecutionRecord) HasCanceledByName() bool`

HasCanceledByName returns a boolean if a field has been set.

### GetTaskHandlerName

`func (o *ScheduledTaskExecutionRecord) GetTaskHandlerName() string`

GetTaskHandlerName returns the TaskHandlerName field if non-nil, zero value otherwise.

### GetTaskHandlerNameOk

`func (o *ScheduledTaskExecutionRecord) GetTaskHandlerNameOk() (*string, bool)`

GetTaskHandlerNameOk returns a tuple with the TaskHandlerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaskHandlerName

`func (o *ScheduledTaskExecutionRecord) SetTaskHandlerName(v string)`

SetTaskHandlerName sets TaskHandlerName field to given value.

### HasTaskHandlerName

`func (o *ScheduledTaskExecutionRecord) HasTaskHandlerName() bool`

HasTaskHandlerName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


