# DelayedTask

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | 延迟任务 ID。 | [optional] 
**HandlerName** | Pointer to **string** | 代码内任务处理器。 | [optional] 
**Title** | Pointer to **string** | 展示标题。 | [optional] 
**Description** | Pointer to **string** | 任务说明。 | [optional] 
**Enabled** | Pointer to **bool** | 是否启用。 | [optional] 
**TimeoutSeconds** | Pointer to **int32** | 单次执行超时秒数。 | [optional] 
**MaxAttempts** | Pointer to **int32** | 最大尝试次数。 | [optional] 
**MisfirePolicy** | Pointer to **string** | 错过计划时间后的处理策略。 | [optional] 
**StaleAfterSeconds** | Pointer to **int32** | 过期判断秒数；空值表示不过期。 | [optional] 
**CreatedAt** | Pointer to **time.Time** | 创建时间。 | [optional] 
**UpdatedAt** | Pointer to **time.Time** | 更新时间。 | [optional] 
**UpdatedById** | Pointer to **string** | 最近修改操作人 ID。 | [optional] 
**UpdatedByName** | Pointer to **string** | 最近修改操作人用户名。 | [optional] 

## Methods

### NewDelayedTask

`func NewDelayedTask() *DelayedTask`

NewDelayedTask instantiates a new DelayedTask object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDelayedTaskWithDefaults

`func NewDelayedTaskWithDefaults() *DelayedTask`

NewDelayedTaskWithDefaults instantiates a new DelayedTask object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DelayedTask) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DelayedTask) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DelayedTask) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DelayedTask) HasId() bool`

HasId returns a boolean if a field has been set.

### GetHandlerName

`func (o *DelayedTask) GetHandlerName() string`

GetHandlerName returns the HandlerName field if non-nil, zero value otherwise.

### GetHandlerNameOk

`func (o *DelayedTask) GetHandlerNameOk() (*string, bool)`

GetHandlerNameOk returns a tuple with the HandlerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandlerName

`func (o *DelayedTask) SetHandlerName(v string)`

SetHandlerName sets HandlerName field to given value.

### HasHandlerName

`func (o *DelayedTask) HasHandlerName() bool`

HasHandlerName returns a boolean if a field has been set.

### GetTitle

`func (o *DelayedTask) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *DelayedTask) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *DelayedTask) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *DelayedTask) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetDescription

`func (o *DelayedTask) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *DelayedTask) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *DelayedTask) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *DelayedTask) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetEnabled

`func (o *DelayedTask) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *DelayedTask) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *DelayedTask) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *DelayedTask) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetTimeoutSeconds

`func (o *DelayedTask) GetTimeoutSeconds() int32`

GetTimeoutSeconds returns the TimeoutSeconds field if non-nil, zero value otherwise.

### GetTimeoutSecondsOk

`func (o *DelayedTask) GetTimeoutSecondsOk() (*int32, bool)`

GetTimeoutSecondsOk returns a tuple with the TimeoutSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeoutSeconds

`func (o *DelayedTask) SetTimeoutSeconds(v int32)`

SetTimeoutSeconds sets TimeoutSeconds field to given value.

### HasTimeoutSeconds

`func (o *DelayedTask) HasTimeoutSeconds() bool`

HasTimeoutSeconds returns a boolean if a field has been set.

### GetMaxAttempts

`func (o *DelayedTask) GetMaxAttempts() int32`

GetMaxAttempts returns the MaxAttempts field if non-nil, zero value otherwise.

### GetMaxAttemptsOk

`func (o *DelayedTask) GetMaxAttemptsOk() (*int32, bool)`

GetMaxAttemptsOk returns a tuple with the MaxAttempts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxAttempts

`func (o *DelayedTask) SetMaxAttempts(v int32)`

SetMaxAttempts sets MaxAttempts field to given value.

### HasMaxAttempts

`func (o *DelayedTask) HasMaxAttempts() bool`

HasMaxAttempts returns a boolean if a field has been set.

### GetMisfirePolicy

`func (o *DelayedTask) GetMisfirePolicy() string`

GetMisfirePolicy returns the MisfirePolicy field if non-nil, zero value otherwise.

### GetMisfirePolicyOk

`func (o *DelayedTask) GetMisfirePolicyOk() (*string, bool)`

GetMisfirePolicyOk returns a tuple with the MisfirePolicy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMisfirePolicy

`func (o *DelayedTask) SetMisfirePolicy(v string)`

SetMisfirePolicy sets MisfirePolicy field to given value.

### HasMisfirePolicy

`func (o *DelayedTask) HasMisfirePolicy() bool`

HasMisfirePolicy returns a boolean if a field has been set.

### GetStaleAfterSeconds

`func (o *DelayedTask) GetStaleAfterSeconds() int32`

GetStaleAfterSeconds returns the StaleAfterSeconds field if non-nil, zero value otherwise.

### GetStaleAfterSecondsOk

`func (o *DelayedTask) GetStaleAfterSecondsOk() (*int32, bool)`

GetStaleAfterSecondsOk returns a tuple with the StaleAfterSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStaleAfterSeconds

`func (o *DelayedTask) SetStaleAfterSeconds(v int32)`

SetStaleAfterSeconds sets StaleAfterSeconds field to given value.

### HasStaleAfterSeconds

`func (o *DelayedTask) HasStaleAfterSeconds() bool`

HasStaleAfterSeconds returns a boolean if a field has been set.

### GetCreatedAt

`func (o *DelayedTask) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *DelayedTask) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *DelayedTask) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *DelayedTask) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *DelayedTask) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *DelayedTask) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *DelayedTask) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *DelayedTask) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUpdatedById

`func (o *DelayedTask) GetUpdatedById() string`

GetUpdatedById returns the UpdatedById field if non-nil, zero value otherwise.

### GetUpdatedByIdOk

`func (o *DelayedTask) GetUpdatedByIdOk() (*string, bool)`

GetUpdatedByIdOk returns a tuple with the UpdatedById field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedById

`func (o *DelayedTask) SetUpdatedById(v string)`

SetUpdatedById sets UpdatedById field to given value.

### HasUpdatedById

`func (o *DelayedTask) HasUpdatedById() bool`

HasUpdatedById returns a boolean if a field has been set.

### GetUpdatedByName

`func (o *DelayedTask) GetUpdatedByName() string`

GetUpdatedByName returns the UpdatedByName field if non-nil, zero value otherwise.

### GetUpdatedByNameOk

`func (o *DelayedTask) GetUpdatedByNameOk() (*string, bool)`

GetUpdatedByNameOk returns a tuple with the UpdatedByName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedByName

`func (o *DelayedTask) SetUpdatedByName(v string)`

SetUpdatedByName sets UpdatedByName field to given value.

### HasUpdatedByName

`func (o *DelayedTask) HasUpdatedByName() bool`

HasUpdatedByName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


