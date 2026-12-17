# ScheduledTaskVersion

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | 历史快照 ID。 | [optional] 
**ScheduledTaskId** | Pointer to **string** | 定时任务 ID。 | [optional] 
**Version** | Pointer to **string** | 配置版本号。 | [optional] 
**HandlerName** | Pointer to **string** | 代码内任务处理器快照。 | [optional] 
**Title** | Pointer to **string** | 展示标题快照。 | [optional] 
**Description** | Pointer to **string** | 任务说明快照。 | [optional] 
**Enabled** | Pointer to **bool** | 是否启用快照。 | [optional] 
**CronSpec** | Pointer to **string** | Cron 表达式快照。 | [optional] 
**Payload** | Pointer to **string** | 默认 JSON 参数快照。 | [optional] 
**TimeoutSeconds** | Pointer to **int32** | 超时秒数快照。 | [optional] 
**StaleAfterSeconds** | Pointer to **int32** | 过期窗口秒数快照；为空表示不过期。 | [optional] 
**MaxAttempts** | Pointer to **int32** | 最大尝试次数快照。 | [optional] 
**MisfirePolicy** | Pointer to **string** | 错过计划时间的处理策略快照。 | [optional] 
**AllowOverlap** | Pointer to **bool** | 是否允许重叠执行快照。 | [optional] 
**CreatedAt** | Pointer to **time.Time** | 快照创建时间。 | [optional] 
**UpdatedAt** | Pointer to **time.Time** | 快照更新时间。 | [optional] 

## Methods

### NewScheduledTaskVersion

`func NewScheduledTaskVersion() *ScheduledTaskVersion`

NewScheduledTaskVersion instantiates a new ScheduledTaskVersion object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduledTaskVersionWithDefaults

`func NewScheduledTaskVersionWithDefaults() *ScheduledTaskVersion`

NewScheduledTaskVersionWithDefaults instantiates a new ScheduledTaskVersion object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ScheduledTaskVersion) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ScheduledTaskVersion) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ScheduledTaskVersion) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ScheduledTaskVersion) HasId() bool`

HasId returns a boolean if a field has been set.

### GetScheduledTaskId

`func (o *ScheduledTaskVersion) GetScheduledTaskId() string`

GetScheduledTaskId returns the ScheduledTaskId field if non-nil, zero value otherwise.

### GetScheduledTaskIdOk

`func (o *ScheduledTaskVersion) GetScheduledTaskIdOk() (*string, bool)`

GetScheduledTaskIdOk returns a tuple with the ScheduledTaskId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledTaskId

`func (o *ScheduledTaskVersion) SetScheduledTaskId(v string)`

SetScheduledTaskId sets ScheduledTaskId field to given value.

### HasScheduledTaskId

`func (o *ScheduledTaskVersion) HasScheduledTaskId() bool`

HasScheduledTaskId returns a boolean if a field has been set.

### GetVersion

`func (o *ScheduledTaskVersion) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *ScheduledTaskVersion) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *ScheduledTaskVersion) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *ScheduledTaskVersion) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetHandlerName

`func (o *ScheduledTaskVersion) GetHandlerName() string`

GetHandlerName returns the HandlerName field if non-nil, zero value otherwise.

### GetHandlerNameOk

`func (o *ScheduledTaskVersion) GetHandlerNameOk() (*string, bool)`

GetHandlerNameOk returns a tuple with the HandlerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandlerName

`func (o *ScheduledTaskVersion) SetHandlerName(v string)`

SetHandlerName sets HandlerName field to given value.

### HasHandlerName

`func (o *ScheduledTaskVersion) HasHandlerName() bool`

HasHandlerName returns a boolean if a field has been set.

### GetTitle

`func (o *ScheduledTaskVersion) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ScheduledTaskVersion) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ScheduledTaskVersion) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *ScheduledTaskVersion) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetDescription

`func (o *ScheduledTaskVersion) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ScheduledTaskVersion) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ScheduledTaskVersion) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ScheduledTaskVersion) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetEnabled

`func (o *ScheduledTaskVersion) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *ScheduledTaskVersion) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *ScheduledTaskVersion) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *ScheduledTaskVersion) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetCronSpec

`func (o *ScheduledTaskVersion) GetCronSpec() string`

GetCronSpec returns the CronSpec field if non-nil, zero value otherwise.

### GetCronSpecOk

`func (o *ScheduledTaskVersion) GetCronSpecOk() (*string, bool)`

GetCronSpecOk returns a tuple with the CronSpec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCronSpec

`func (o *ScheduledTaskVersion) SetCronSpec(v string)`

SetCronSpec sets CronSpec field to given value.

### HasCronSpec

`func (o *ScheduledTaskVersion) HasCronSpec() bool`

HasCronSpec returns a boolean if a field has been set.

### GetPayload

`func (o *ScheduledTaskVersion) GetPayload() string`

GetPayload returns the Payload field if non-nil, zero value otherwise.

### GetPayloadOk

`func (o *ScheduledTaskVersion) GetPayloadOk() (*string, bool)`

GetPayloadOk returns a tuple with the Payload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPayload

`func (o *ScheduledTaskVersion) SetPayload(v string)`

SetPayload sets Payload field to given value.

### HasPayload

`func (o *ScheduledTaskVersion) HasPayload() bool`

HasPayload returns a boolean if a field has been set.

### GetTimeoutSeconds

`func (o *ScheduledTaskVersion) GetTimeoutSeconds() int32`

GetTimeoutSeconds returns the TimeoutSeconds field if non-nil, zero value otherwise.

### GetTimeoutSecondsOk

`func (o *ScheduledTaskVersion) GetTimeoutSecondsOk() (*int32, bool)`

GetTimeoutSecondsOk returns a tuple with the TimeoutSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeoutSeconds

`func (o *ScheduledTaskVersion) SetTimeoutSeconds(v int32)`

SetTimeoutSeconds sets TimeoutSeconds field to given value.

### HasTimeoutSeconds

`func (o *ScheduledTaskVersion) HasTimeoutSeconds() bool`

HasTimeoutSeconds returns a boolean if a field has been set.

### GetStaleAfterSeconds

`func (o *ScheduledTaskVersion) GetStaleAfterSeconds() int32`

GetStaleAfterSeconds returns the StaleAfterSeconds field if non-nil, zero value otherwise.

### GetStaleAfterSecondsOk

`func (o *ScheduledTaskVersion) GetStaleAfterSecondsOk() (*int32, bool)`

GetStaleAfterSecondsOk returns a tuple with the StaleAfterSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStaleAfterSeconds

`func (o *ScheduledTaskVersion) SetStaleAfterSeconds(v int32)`

SetStaleAfterSeconds sets StaleAfterSeconds field to given value.

### HasStaleAfterSeconds

`func (o *ScheduledTaskVersion) HasStaleAfterSeconds() bool`

HasStaleAfterSeconds returns a boolean if a field has been set.

### GetMaxAttempts

`func (o *ScheduledTaskVersion) GetMaxAttempts() int32`

GetMaxAttempts returns the MaxAttempts field if non-nil, zero value otherwise.

### GetMaxAttemptsOk

`func (o *ScheduledTaskVersion) GetMaxAttemptsOk() (*int32, bool)`

GetMaxAttemptsOk returns a tuple with the MaxAttempts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxAttempts

`func (o *ScheduledTaskVersion) SetMaxAttempts(v int32)`

SetMaxAttempts sets MaxAttempts field to given value.

### HasMaxAttempts

`func (o *ScheduledTaskVersion) HasMaxAttempts() bool`

HasMaxAttempts returns a boolean if a field has been set.

### GetMisfirePolicy

`func (o *ScheduledTaskVersion) GetMisfirePolicy() string`

GetMisfirePolicy returns the MisfirePolicy field if non-nil, zero value otherwise.

### GetMisfirePolicyOk

`func (o *ScheduledTaskVersion) GetMisfirePolicyOk() (*string, bool)`

GetMisfirePolicyOk returns a tuple with the MisfirePolicy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMisfirePolicy

`func (o *ScheduledTaskVersion) SetMisfirePolicy(v string)`

SetMisfirePolicy sets MisfirePolicy field to given value.

### HasMisfirePolicy

`func (o *ScheduledTaskVersion) HasMisfirePolicy() bool`

HasMisfirePolicy returns a boolean if a field has been set.

### GetAllowOverlap

`func (o *ScheduledTaskVersion) GetAllowOverlap() bool`

GetAllowOverlap returns the AllowOverlap field if non-nil, zero value otherwise.

### GetAllowOverlapOk

`func (o *ScheduledTaskVersion) GetAllowOverlapOk() (*bool, bool)`

GetAllowOverlapOk returns a tuple with the AllowOverlap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowOverlap

`func (o *ScheduledTaskVersion) SetAllowOverlap(v bool)`

SetAllowOverlap sets AllowOverlap field to given value.

### HasAllowOverlap

`func (o *ScheduledTaskVersion) HasAllowOverlap() bool`

HasAllowOverlap returns a boolean if a field has been set.

### GetCreatedAt

`func (o *ScheduledTaskVersion) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ScheduledTaskVersion) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ScheduledTaskVersion) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *ScheduledTaskVersion) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *ScheduledTaskVersion) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ScheduledTaskVersion) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ScheduledTaskVersion) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *ScheduledTaskVersion) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


