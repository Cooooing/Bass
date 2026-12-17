# UpsertDelayedTaskReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | 延迟任务 ID，创建时为空。 | [optional] 
**HandlerName** | Pointer to **string** | 代码内任务处理器。 | [optional] 
**Title** | Pointer to **string** | 展示标题。 | [optional] 
**Description** | Pointer to **string** | 任务说明。 | [optional] 
**Enabled** | Pointer to **bool** | 是否启用。 | [optional] 
**TimeoutSeconds** | Pointer to **int32** | 单次执行超时秒数。 | [optional] 
**MaxAttempts** | Pointer to **int32** | 最大尝试次数，0 表示使用 Scheduler 配置中的兜底值。 | [optional] 
**MisfirePolicy** | Pointer to **string** | 错过计划时间后的处理策略。 | [optional] 
**StaleAfterSeconds** | Pointer to **int32** | 过期判断秒数；空值表示不过期。 | [optional] 

## Methods

### NewUpsertDelayedTaskReq

`func NewUpsertDelayedTaskReq() *UpsertDelayedTaskReq`

NewUpsertDelayedTaskReq instantiates a new UpsertDelayedTaskReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpsertDelayedTaskReqWithDefaults

`func NewUpsertDelayedTaskReqWithDefaults() *UpsertDelayedTaskReq`

NewUpsertDelayedTaskReqWithDefaults instantiates a new UpsertDelayedTaskReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *UpsertDelayedTaskReq) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UpsertDelayedTaskReq) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UpsertDelayedTaskReq) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *UpsertDelayedTaskReq) HasId() bool`

HasId returns a boolean if a field has been set.

### GetHandlerName

`func (o *UpsertDelayedTaskReq) GetHandlerName() string`

GetHandlerName returns the HandlerName field if non-nil, zero value otherwise.

### GetHandlerNameOk

`func (o *UpsertDelayedTaskReq) GetHandlerNameOk() (*string, bool)`

GetHandlerNameOk returns a tuple with the HandlerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandlerName

`func (o *UpsertDelayedTaskReq) SetHandlerName(v string)`

SetHandlerName sets HandlerName field to given value.

### HasHandlerName

`func (o *UpsertDelayedTaskReq) HasHandlerName() bool`

HasHandlerName returns a boolean if a field has been set.

### GetTitle

`func (o *UpsertDelayedTaskReq) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *UpsertDelayedTaskReq) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *UpsertDelayedTaskReq) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *UpsertDelayedTaskReq) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetDescription

`func (o *UpsertDelayedTaskReq) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *UpsertDelayedTaskReq) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *UpsertDelayedTaskReq) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *UpsertDelayedTaskReq) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetEnabled

`func (o *UpsertDelayedTaskReq) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *UpsertDelayedTaskReq) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *UpsertDelayedTaskReq) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *UpsertDelayedTaskReq) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetTimeoutSeconds

`func (o *UpsertDelayedTaskReq) GetTimeoutSeconds() int32`

GetTimeoutSeconds returns the TimeoutSeconds field if non-nil, zero value otherwise.

### GetTimeoutSecondsOk

`func (o *UpsertDelayedTaskReq) GetTimeoutSecondsOk() (*int32, bool)`

GetTimeoutSecondsOk returns a tuple with the TimeoutSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeoutSeconds

`func (o *UpsertDelayedTaskReq) SetTimeoutSeconds(v int32)`

SetTimeoutSeconds sets TimeoutSeconds field to given value.

### HasTimeoutSeconds

`func (o *UpsertDelayedTaskReq) HasTimeoutSeconds() bool`

HasTimeoutSeconds returns a boolean if a field has been set.

### GetMaxAttempts

`func (o *UpsertDelayedTaskReq) GetMaxAttempts() int32`

GetMaxAttempts returns the MaxAttempts field if non-nil, zero value otherwise.

### GetMaxAttemptsOk

`func (o *UpsertDelayedTaskReq) GetMaxAttemptsOk() (*int32, bool)`

GetMaxAttemptsOk returns a tuple with the MaxAttempts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxAttempts

`func (o *UpsertDelayedTaskReq) SetMaxAttempts(v int32)`

SetMaxAttempts sets MaxAttempts field to given value.

### HasMaxAttempts

`func (o *UpsertDelayedTaskReq) HasMaxAttempts() bool`

HasMaxAttempts returns a boolean if a field has been set.

### GetMisfirePolicy

`func (o *UpsertDelayedTaskReq) GetMisfirePolicy() string`

GetMisfirePolicy returns the MisfirePolicy field if non-nil, zero value otherwise.

### GetMisfirePolicyOk

`func (o *UpsertDelayedTaskReq) GetMisfirePolicyOk() (*string, bool)`

GetMisfirePolicyOk returns a tuple with the MisfirePolicy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMisfirePolicy

`func (o *UpsertDelayedTaskReq) SetMisfirePolicy(v string)`

SetMisfirePolicy sets MisfirePolicy field to given value.

### HasMisfirePolicy

`func (o *UpsertDelayedTaskReq) HasMisfirePolicy() bool`

HasMisfirePolicy returns a boolean if a field has been set.

### GetStaleAfterSeconds

`func (o *UpsertDelayedTaskReq) GetStaleAfterSeconds() int32`

GetStaleAfterSeconds returns the StaleAfterSeconds field if non-nil, zero value otherwise.

### GetStaleAfterSecondsOk

`func (o *UpsertDelayedTaskReq) GetStaleAfterSecondsOk() (*int32, bool)`

GetStaleAfterSecondsOk returns a tuple with the StaleAfterSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStaleAfterSeconds

`func (o *UpsertDelayedTaskReq) SetStaleAfterSeconds(v int32)`

SetStaleAfterSeconds sets StaleAfterSeconds field to given value.

### HasStaleAfterSeconds

`func (o *UpsertDelayedTaskReq) HasStaleAfterSeconds() bool`

HasStaleAfterSeconds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


