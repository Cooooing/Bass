# DelayedTaskExecutionRecord

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | 执行记录 ID。 | [optional] 
**DelayedTaskId** | Pointer to **string** | 延迟任务 ID。 | [optional] 
**DelayedTaskVersion** | Pointer to **string** | 延迟任务配置版本。 | [optional] 
**IdempotencyKey** | Pointer to **string** | 本次延迟执行幂等键。 | [optional] 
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
**BusinessKey** | Pointer to **string** | 业务对象关联键。 | [optional] 
**MisfirePolicy** | Pointer to **string** | 错过计划时间后的处理策略。 | [optional] 
**StaleAfterSeconds** | Pointer to **int32** | 过期判断秒数；空值表示不过期。 | [optional] 
**OperatorId** | Pointer to **string** | 创建或注册操作人 ID；自动调度为 0。 | [optional] 
**CanceledById** | Pointer to **string** | 取消操作人 ID；未取消为 0。 | [optional] 
**CreatedAt** | Pointer to **time.Time** | 创建时间。 | [optional] 
**UpdatedAt** | Pointer to **time.Time** | 更新时间。 | [optional] 
**TaskTitle** | Pointer to **string** | 关联延迟任务的名称。 | [optional] 
**OperatorName** | Pointer to **string** | 发起人的用户名。 | [optional] 
**CanceledByName** | Pointer to **string** | 取消人的用户名。 | [optional] 
**TaskHandlerName** | Pointer to **string** | 关联任务的处理器，用于按原处理器重新触发。 | [optional] 

## Methods

### NewDelayedTaskExecutionRecord

`func NewDelayedTaskExecutionRecord() *DelayedTaskExecutionRecord`

NewDelayedTaskExecutionRecord instantiates a new DelayedTaskExecutionRecord object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDelayedTaskExecutionRecordWithDefaults

`func NewDelayedTaskExecutionRecordWithDefaults() *DelayedTaskExecutionRecord`

NewDelayedTaskExecutionRecordWithDefaults instantiates a new DelayedTaskExecutionRecord object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DelayedTaskExecutionRecord) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DelayedTaskExecutionRecord) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DelayedTaskExecutionRecord) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DelayedTaskExecutionRecord) HasId() bool`

HasId returns a boolean if a field has been set.

### GetDelayedTaskId

`func (o *DelayedTaskExecutionRecord) GetDelayedTaskId() string`

GetDelayedTaskId returns the DelayedTaskId field if non-nil, zero value otherwise.

### GetDelayedTaskIdOk

`func (o *DelayedTaskExecutionRecord) GetDelayedTaskIdOk() (*string, bool)`

GetDelayedTaskIdOk returns a tuple with the DelayedTaskId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDelayedTaskId

`func (o *DelayedTaskExecutionRecord) SetDelayedTaskId(v string)`

SetDelayedTaskId sets DelayedTaskId field to given value.

### HasDelayedTaskId

`func (o *DelayedTaskExecutionRecord) HasDelayedTaskId() bool`

HasDelayedTaskId returns a boolean if a field has been set.

### GetDelayedTaskVersion

`func (o *DelayedTaskExecutionRecord) GetDelayedTaskVersion() string`

GetDelayedTaskVersion returns the DelayedTaskVersion field if non-nil, zero value otherwise.

### GetDelayedTaskVersionOk

`func (o *DelayedTaskExecutionRecord) GetDelayedTaskVersionOk() (*string, bool)`

GetDelayedTaskVersionOk returns a tuple with the DelayedTaskVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDelayedTaskVersion

`func (o *DelayedTaskExecutionRecord) SetDelayedTaskVersion(v string)`

SetDelayedTaskVersion sets DelayedTaskVersion field to given value.

### HasDelayedTaskVersion

`func (o *DelayedTaskExecutionRecord) HasDelayedTaskVersion() bool`

HasDelayedTaskVersion returns a boolean if a field has been set.

### GetIdempotencyKey

`func (o *DelayedTaskExecutionRecord) GetIdempotencyKey() string`

GetIdempotencyKey returns the IdempotencyKey field if non-nil, zero value otherwise.

### GetIdempotencyKeyOk

`func (o *DelayedTaskExecutionRecord) GetIdempotencyKeyOk() (*string, bool)`

GetIdempotencyKeyOk returns a tuple with the IdempotencyKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdempotencyKey

`func (o *DelayedTaskExecutionRecord) SetIdempotencyKey(v string)`

SetIdempotencyKey sets IdempotencyKey field to given value.

### HasIdempotencyKey

`func (o *DelayedTaskExecutionRecord) HasIdempotencyKey() bool`

HasIdempotencyKey returns a boolean if a field has been set.

### GetTriggerType

`func (o *DelayedTaskExecutionRecord) GetTriggerType() string`

GetTriggerType returns the TriggerType field if non-nil, zero value otherwise.

### GetTriggerTypeOk

`func (o *DelayedTaskExecutionRecord) GetTriggerTypeOk() (*string, bool)`

GetTriggerTypeOk returns a tuple with the TriggerType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTriggerType

`func (o *DelayedTaskExecutionRecord) SetTriggerType(v string)`

SetTriggerType sets TriggerType field to given value.

### HasTriggerType

`func (o *DelayedTaskExecutionRecord) HasTriggerType() bool`

HasTriggerType returns a boolean if a field has been set.

### GetScheduleKey

`func (o *DelayedTaskExecutionRecord) GetScheduleKey() string`

GetScheduleKey returns the ScheduleKey field if non-nil, zero value otherwise.

### GetScheduleKeyOk

`func (o *DelayedTaskExecutionRecord) GetScheduleKeyOk() (*string, bool)`

GetScheduleKeyOk returns a tuple with the ScheduleKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduleKey

`func (o *DelayedTaskExecutionRecord) SetScheduleKey(v string)`

SetScheduleKey sets ScheduleKey field to given value.

### HasScheduleKey

`func (o *DelayedTaskExecutionRecord) HasScheduleKey() bool`

HasScheduleKey returns a boolean if a field has been set.

### GetScheduledAt

`func (o *DelayedTaskExecutionRecord) GetScheduledAt() time.Time`

GetScheduledAt returns the ScheduledAt field if non-nil, zero value otherwise.

### GetScheduledAtOk

`func (o *DelayedTaskExecutionRecord) GetScheduledAtOk() (*time.Time, bool)`

GetScheduledAtOk returns a tuple with the ScheduledAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledAt

`func (o *DelayedTaskExecutionRecord) SetScheduledAt(v time.Time)`

SetScheduledAt sets ScheduledAt field to given value.

### HasScheduledAt

`func (o *DelayedTaskExecutionRecord) HasScheduledAt() bool`

HasScheduledAt returns a boolean if a field has been set.

### GetStartedAt

`func (o *DelayedTaskExecutionRecord) GetStartedAt() time.Time`

GetStartedAt returns the StartedAt field if non-nil, zero value otherwise.

### GetStartedAtOk

`func (o *DelayedTaskExecutionRecord) GetStartedAtOk() (*time.Time, bool)`

GetStartedAtOk returns a tuple with the StartedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartedAt

`func (o *DelayedTaskExecutionRecord) SetStartedAt(v time.Time)`

SetStartedAt sets StartedAt field to given value.

### HasStartedAt

`func (o *DelayedTaskExecutionRecord) HasStartedAt() bool`

HasStartedAt returns a boolean if a field has been set.

### GetFinishedAt

`func (o *DelayedTaskExecutionRecord) GetFinishedAt() time.Time`

GetFinishedAt returns the FinishedAt field if non-nil, zero value otherwise.

### GetFinishedAtOk

`func (o *DelayedTaskExecutionRecord) GetFinishedAtOk() (*time.Time, bool)`

GetFinishedAtOk returns a tuple with the FinishedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFinishedAt

`func (o *DelayedTaskExecutionRecord) SetFinishedAt(v time.Time)`

SetFinishedAt sets FinishedAt field to given value.

### HasFinishedAt

`func (o *DelayedTaskExecutionRecord) HasFinishedAt() bool`

HasFinishedAt returns a boolean if a field has been set.

### GetDurationMs

`func (o *DelayedTaskExecutionRecord) GetDurationMs() string`

GetDurationMs returns the DurationMs field if non-nil, zero value otherwise.

### GetDurationMsOk

`func (o *DelayedTaskExecutionRecord) GetDurationMsOk() (*string, bool)`

GetDurationMsOk returns a tuple with the DurationMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationMs

`func (o *DelayedTaskExecutionRecord) SetDurationMs(v string)`

SetDurationMs sets DurationMs field to given value.

### HasDurationMs

`func (o *DelayedTaskExecutionRecord) HasDurationMs() bool`

HasDurationMs returns a boolean if a field has been set.

### GetStatus

`func (o *DelayedTaskExecutionRecord) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *DelayedTaskExecutionRecord) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *DelayedTaskExecutionRecord) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *DelayedTaskExecutionRecord) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetAttempt

`func (o *DelayedTaskExecutionRecord) GetAttempt() int32`

GetAttempt returns the Attempt field if non-nil, zero value otherwise.

### GetAttemptOk

`func (o *DelayedTaskExecutionRecord) GetAttemptOk() (*int32, bool)`

GetAttemptOk returns a tuple with the Attempt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttempt

`func (o *DelayedTaskExecutionRecord) SetAttempt(v int32)`

SetAttempt sets Attempt field to given value.

### HasAttempt

`func (o *DelayedTaskExecutionRecord) HasAttempt() bool`

HasAttempt returns a boolean if a field has been set.

### GetMaxAttempts

`func (o *DelayedTaskExecutionRecord) GetMaxAttempts() int32`

GetMaxAttempts returns the MaxAttempts field if non-nil, zero value otherwise.

### GetMaxAttemptsOk

`func (o *DelayedTaskExecutionRecord) GetMaxAttemptsOk() (*int32, bool)`

GetMaxAttemptsOk returns a tuple with the MaxAttempts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxAttempts

`func (o *DelayedTaskExecutionRecord) SetMaxAttempts(v int32)`

SetMaxAttempts sets MaxAttempts field to given value.

### HasMaxAttempts

`func (o *DelayedTaskExecutionRecord) HasMaxAttempts() bool`

HasMaxAttempts returns a boolean if a field has been set.

### GetTimeoutSeconds

`func (o *DelayedTaskExecutionRecord) GetTimeoutSeconds() int32`

GetTimeoutSeconds returns the TimeoutSeconds field if non-nil, zero value otherwise.

### GetTimeoutSecondsOk

`func (o *DelayedTaskExecutionRecord) GetTimeoutSecondsOk() (*int32, bool)`

GetTimeoutSecondsOk returns a tuple with the TimeoutSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeoutSeconds

`func (o *DelayedTaskExecutionRecord) SetTimeoutSeconds(v int32)`

SetTimeoutSeconds sets TimeoutSeconds field to given value.

### HasTimeoutSeconds

`func (o *DelayedTaskExecutionRecord) HasTimeoutSeconds() bool`

HasTimeoutSeconds returns a boolean if a field has been set.

### GetWorkerId

`func (o *DelayedTaskExecutionRecord) GetWorkerId() string`

GetWorkerId returns the WorkerId field if non-nil, zero value otherwise.

### GetWorkerIdOk

`func (o *DelayedTaskExecutionRecord) GetWorkerIdOk() (*string, bool)`

GetWorkerIdOk returns a tuple with the WorkerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkerId

`func (o *DelayedTaskExecutionRecord) SetWorkerId(v string)`

SetWorkerId sets WorkerId field to given value.

### HasWorkerId

`func (o *DelayedTaskExecutionRecord) HasWorkerId() bool`

HasWorkerId returns a boolean if a field has been set.

### GetPayload

`func (o *DelayedTaskExecutionRecord) GetPayload() string`

GetPayload returns the Payload field if non-nil, zero value otherwise.

### GetPayloadOk

`func (o *DelayedTaskExecutionRecord) GetPayloadOk() (*string, bool)`

GetPayloadOk returns a tuple with the Payload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPayload

`func (o *DelayedTaskExecutionRecord) SetPayload(v string)`

SetPayload sets Payload field to given value.

### HasPayload

`func (o *DelayedTaskExecutionRecord) HasPayload() bool`

HasPayload returns a boolean if a field has been set.

### GetLastError

`func (o *DelayedTaskExecutionRecord) GetLastError() string`

GetLastError returns the LastError field if non-nil, zero value otherwise.

### GetLastErrorOk

`func (o *DelayedTaskExecutionRecord) GetLastErrorOk() (*string, bool)`

GetLastErrorOk returns a tuple with the LastError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastError

`func (o *DelayedTaskExecutionRecord) SetLastError(v string)`

SetLastError sets LastError field to given value.

### HasLastError

`func (o *DelayedTaskExecutionRecord) HasLastError() bool`

HasLastError returns a boolean if a field has been set.

### GetTraceId

`func (o *DelayedTaskExecutionRecord) GetTraceId() string`

GetTraceId returns the TraceId field if non-nil, zero value otherwise.

### GetTraceIdOk

`func (o *DelayedTaskExecutionRecord) GetTraceIdOk() (*string, bool)`

GetTraceIdOk returns a tuple with the TraceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTraceId

`func (o *DelayedTaskExecutionRecord) SetTraceId(v string)`

SetTraceId sets TraceId field to given value.

### HasTraceId

`func (o *DelayedTaskExecutionRecord) HasTraceId() bool`

HasTraceId returns a boolean if a field has been set.

### GetBusinessKey

`func (o *DelayedTaskExecutionRecord) GetBusinessKey() string`

GetBusinessKey returns the BusinessKey field if non-nil, zero value otherwise.

### GetBusinessKeyOk

`func (o *DelayedTaskExecutionRecord) GetBusinessKeyOk() (*string, bool)`

GetBusinessKeyOk returns a tuple with the BusinessKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBusinessKey

`func (o *DelayedTaskExecutionRecord) SetBusinessKey(v string)`

SetBusinessKey sets BusinessKey field to given value.

### HasBusinessKey

`func (o *DelayedTaskExecutionRecord) HasBusinessKey() bool`

HasBusinessKey returns a boolean if a field has been set.

### GetMisfirePolicy

`func (o *DelayedTaskExecutionRecord) GetMisfirePolicy() string`

GetMisfirePolicy returns the MisfirePolicy field if non-nil, zero value otherwise.

### GetMisfirePolicyOk

`func (o *DelayedTaskExecutionRecord) GetMisfirePolicyOk() (*string, bool)`

GetMisfirePolicyOk returns a tuple with the MisfirePolicy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMisfirePolicy

`func (o *DelayedTaskExecutionRecord) SetMisfirePolicy(v string)`

SetMisfirePolicy sets MisfirePolicy field to given value.

### HasMisfirePolicy

`func (o *DelayedTaskExecutionRecord) HasMisfirePolicy() bool`

HasMisfirePolicy returns a boolean if a field has been set.

### GetStaleAfterSeconds

`func (o *DelayedTaskExecutionRecord) GetStaleAfterSeconds() int32`

GetStaleAfterSeconds returns the StaleAfterSeconds field if non-nil, zero value otherwise.

### GetStaleAfterSecondsOk

`func (o *DelayedTaskExecutionRecord) GetStaleAfterSecondsOk() (*int32, bool)`

GetStaleAfterSecondsOk returns a tuple with the StaleAfterSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStaleAfterSeconds

`func (o *DelayedTaskExecutionRecord) SetStaleAfterSeconds(v int32)`

SetStaleAfterSeconds sets StaleAfterSeconds field to given value.

### HasStaleAfterSeconds

`func (o *DelayedTaskExecutionRecord) HasStaleAfterSeconds() bool`

HasStaleAfterSeconds returns a boolean if a field has been set.

### GetOperatorId

`func (o *DelayedTaskExecutionRecord) GetOperatorId() string`

GetOperatorId returns the OperatorId field if non-nil, zero value otherwise.

### GetOperatorIdOk

`func (o *DelayedTaskExecutionRecord) GetOperatorIdOk() (*string, bool)`

GetOperatorIdOk returns a tuple with the OperatorId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperatorId

`func (o *DelayedTaskExecutionRecord) SetOperatorId(v string)`

SetOperatorId sets OperatorId field to given value.

### HasOperatorId

`func (o *DelayedTaskExecutionRecord) HasOperatorId() bool`

HasOperatorId returns a boolean if a field has been set.

### GetCanceledById

`func (o *DelayedTaskExecutionRecord) GetCanceledById() string`

GetCanceledById returns the CanceledById field if non-nil, zero value otherwise.

### GetCanceledByIdOk

`func (o *DelayedTaskExecutionRecord) GetCanceledByIdOk() (*string, bool)`

GetCanceledByIdOk returns a tuple with the CanceledById field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanceledById

`func (o *DelayedTaskExecutionRecord) SetCanceledById(v string)`

SetCanceledById sets CanceledById field to given value.

### HasCanceledById

`func (o *DelayedTaskExecutionRecord) HasCanceledById() bool`

HasCanceledById returns a boolean if a field has been set.

### GetCreatedAt

`func (o *DelayedTaskExecutionRecord) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *DelayedTaskExecutionRecord) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *DelayedTaskExecutionRecord) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *DelayedTaskExecutionRecord) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *DelayedTaskExecutionRecord) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *DelayedTaskExecutionRecord) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *DelayedTaskExecutionRecord) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *DelayedTaskExecutionRecord) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetTaskTitle

`func (o *DelayedTaskExecutionRecord) GetTaskTitle() string`

GetTaskTitle returns the TaskTitle field if non-nil, zero value otherwise.

### GetTaskTitleOk

`func (o *DelayedTaskExecutionRecord) GetTaskTitleOk() (*string, bool)`

GetTaskTitleOk returns a tuple with the TaskTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaskTitle

`func (o *DelayedTaskExecutionRecord) SetTaskTitle(v string)`

SetTaskTitle sets TaskTitle field to given value.

### HasTaskTitle

`func (o *DelayedTaskExecutionRecord) HasTaskTitle() bool`

HasTaskTitle returns a boolean if a field has been set.

### GetOperatorName

`func (o *DelayedTaskExecutionRecord) GetOperatorName() string`

GetOperatorName returns the OperatorName field if non-nil, zero value otherwise.

### GetOperatorNameOk

`func (o *DelayedTaskExecutionRecord) GetOperatorNameOk() (*string, bool)`

GetOperatorNameOk returns a tuple with the OperatorName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperatorName

`func (o *DelayedTaskExecutionRecord) SetOperatorName(v string)`

SetOperatorName sets OperatorName field to given value.

### HasOperatorName

`func (o *DelayedTaskExecutionRecord) HasOperatorName() bool`

HasOperatorName returns a boolean if a field has been set.

### GetCanceledByName

`func (o *DelayedTaskExecutionRecord) GetCanceledByName() string`

GetCanceledByName returns the CanceledByName field if non-nil, zero value otherwise.

### GetCanceledByNameOk

`func (o *DelayedTaskExecutionRecord) GetCanceledByNameOk() (*string, bool)`

GetCanceledByNameOk returns a tuple with the CanceledByName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanceledByName

`func (o *DelayedTaskExecutionRecord) SetCanceledByName(v string)`

SetCanceledByName sets CanceledByName field to given value.

### HasCanceledByName

`func (o *DelayedTaskExecutionRecord) HasCanceledByName() bool`

HasCanceledByName returns a boolean if a field has been set.

### GetTaskHandlerName

`func (o *DelayedTaskExecutionRecord) GetTaskHandlerName() string`

GetTaskHandlerName returns the TaskHandlerName field if non-nil, zero value otherwise.

### GetTaskHandlerNameOk

`func (o *DelayedTaskExecutionRecord) GetTaskHandlerNameOk() (*string, bool)`

GetTaskHandlerNameOk returns a tuple with the TaskHandlerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaskHandlerName

`func (o *DelayedTaskExecutionRecord) SetTaskHandlerName(v string)`

SetTaskHandlerName sets TaskHandlerName field to given value.

### HasTaskHandlerName

`func (o *DelayedTaskExecutionRecord) HasTaskHandlerName() bool`

HasTaskHandlerName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


