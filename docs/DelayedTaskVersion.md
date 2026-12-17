# DelayedTaskVersion

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | 历史快照 ID。 | [optional] 
**DelayedTaskId** | Pointer to **string** | 延迟任务 ID。 | [optional] 
**Version** | Pointer to **string** | 配置版本号。 | [optional] 
**HandlerName** | Pointer to **string** | 代码内任务处理器快照。 | [optional] 
**Title** | Pointer to **string** | 展示标题快照。 | [optional] 
**Description** | Pointer to **string** | 任务说明快照。 | [optional] 
**Enabled** | Pointer to **bool** | 是否启用快照。 | [optional] 
**TimeoutSeconds** | Pointer to **int32** | 超时秒数快照。 | [optional] 
**StaleAfterSeconds** | Pointer to **int32** | 过期窗口秒数快照；为空表示不过期。 | [optional] 
**MaxAttempts** | Pointer to **int32** | 最大尝试次数快照。 | [optional] 
**MisfirePolicy** | Pointer to **string** | 错过计划时间的处理策略快照。 | [optional] 
**CreatedAt** | Pointer to **time.Time** | 快照创建时间。 | [optional] 
**UpdatedAt** | Pointer to **time.Time** | 快照更新时间。 | [optional] 

## Methods

### NewDelayedTaskVersion

`func NewDelayedTaskVersion() *DelayedTaskVersion`

NewDelayedTaskVersion instantiates a new DelayedTaskVersion object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDelayedTaskVersionWithDefaults

`func NewDelayedTaskVersionWithDefaults() *DelayedTaskVersion`

NewDelayedTaskVersionWithDefaults instantiates a new DelayedTaskVersion object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DelayedTaskVersion) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DelayedTaskVersion) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DelayedTaskVersion) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DelayedTaskVersion) HasId() bool`

HasId returns a boolean if a field has been set.

### GetDelayedTaskId

`func (o *DelayedTaskVersion) GetDelayedTaskId() string`

GetDelayedTaskId returns the DelayedTaskId field if non-nil, zero value otherwise.

### GetDelayedTaskIdOk

`func (o *DelayedTaskVersion) GetDelayedTaskIdOk() (*string, bool)`

GetDelayedTaskIdOk returns a tuple with the DelayedTaskId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDelayedTaskId

`func (o *DelayedTaskVersion) SetDelayedTaskId(v string)`

SetDelayedTaskId sets DelayedTaskId field to given value.

### HasDelayedTaskId

`func (o *DelayedTaskVersion) HasDelayedTaskId() bool`

HasDelayedTaskId returns a boolean if a field has been set.

### GetVersion

`func (o *DelayedTaskVersion) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *DelayedTaskVersion) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *DelayedTaskVersion) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *DelayedTaskVersion) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetHandlerName

`func (o *DelayedTaskVersion) GetHandlerName() string`

GetHandlerName returns the HandlerName field if non-nil, zero value otherwise.

### GetHandlerNameOk

`func (o *DelayedTaskVersion) GetHandlerNameOk() (*string, bool)`

GetHandlerNameOk returns a tuple with the HandlerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandlerName

`func (o *DelayedTaskVersion) SetHandlerName(v string)`

SetHandlerName sets HandlerName field to given value.

### HasHandlerName

`func (o *DelayedTaskVersion) HasHandlerName() bool`

HasHandlerName returns a boolean if a field has been set.

### GetTitle

`func (o *DelayedTaskVersion) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *DelayedTaskVersion) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *DelayedTaskVersion) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *DelayedTaskVersion) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetDescription

`func (o *DelayedTaskVersion) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *DelayedTaskVersion) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *DelayedTaskVersion) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *DelayedTaskVersion) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetEnabled

`func (o *DelayedTaskVersion) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *DelayedTaskVersion) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *DelayedTaskVersion) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *DelayedTaskVersion) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetTimeoutSeconds

`func (o *DelayedTaskVersion) GetTimeoutSeconds() int32`

GetTimeoutSeconds returns the TimeoutSeconds field if non-nil, zero value otherwise.

### GetTimeoutSecondsOk

`func (o *DelayedTaskVersion) GetTimeoutSecondsOk() (*int32, bool)`

GetTimeoutSecondsOk returns a tuple with the TimeoutSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeoutSeconds

`func (o *DelayedTaskVersion) SetTimeoutSeconds(v int32)`

SetTimeoutSeconds sets TimeoutSeconds field to given value.

### HasTimeoutSeconds

`func (o *DelayedTaskVersion) HasTimeoutSeconds() bool`

HasTimeoutSeconds returns a boolean if a field has been set.

### GetStaleAfterSeconds

`func (o *DelayedTaskVersion) GetStaleAfterSeconds() int32`

GetStaleAfterSeconds returns the StaleAfterSeconds field if non-nil, zero value otherwise.

### GetStaleAfterSecondsOk

`func (o *DelayedTaskVersion) GetStaleAfterSecondsOk() (*int32, bool)`

GetStaleAfterSecondsOk returns a tuple with the StaleAfterSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStaleAfterSeconds

`func (o *DelayedTaskVersion) SetStaleAfterSeconds(v int32)`

SetStaleAfterSeconds sets StaleAfterSeconds field to given value.

### HasStaleAfterSeconds

`func (o *DelayedTaskVersion) HasStaleAfterSeconds() bool`

HasStaleAfterSeconds returns a boolean if a field has been set.

### GetMaxAttempts

`func (o *DelayedTaskVersion) GetMaxAttempts() int32`

GetMaxAttempts returns the MaxAttempts field if non-nil, zero value otherwise.

### GetMaxAttemptsOk

`func (o *DelayedTaskVersion) GetMaxAttemptsOk() (*int32, bool)`

GetMaxAttemptsOk returns a tuple with the MaxAttempts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxAttempts

`func (o *DelayedTaskVersion) SetMaxAttempts(v int32)`

SetMaxAttempts sets MaxAttempts field to given value.

### HasMaxAttempts

`func (o *DelayedTaskVersion) HasMaxAttempts() bool`

HasMaxAttempts returns a boolean if a field has been set.

### GetMisfirePolicy

`func (o *DelayedTaskVersion) GetMisfirePolicy() string`

GetMisfirePolicy returns the MisfirePolicy field if non-nil, zero value otherwise.

### GetMisfirePolicyOk

`func (o *DelayedTaskVersion) GetMisfirePolicyOk() (*string, bool)`

GetMisfirePolicyOk returns a tuple with the MisfirePolicy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMisfirePolicy

`func (o *DelayedTaskVersion) SetMisfirePolicy(v string)`

SetMisfirePolicy sets MisfirePolicy field to given value.

### HasMisfirePolicy

`func (o *DelayedTaskVersion) HasMisfirePolicy() bool`

HasMisfirePolicy returns a boolean if a field has been set.

### GetCreatedAt

`func (o *DelayedTaskVersion) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *DelayedTaskVersion) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *DelayedTaskVersion) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *DelayedTaskVersion) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *DelayedTaskVersion) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *DelayedTaskVersion) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *DelayedTaskVersion) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *DelayedTaskVersion) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


