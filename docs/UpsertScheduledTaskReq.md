# UpsertScheduledTaskReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | 定时任务 ID，创建时为空。 | [optional] 
**HandlerName** | Pointer to **string** | 代码内任务处理器。 | [optional] 
**Title** | Pointer to **string** | 展示标题。 | [optional] 
**Description** | Pointer to **string** | 任务说明。 | [optional] 
**Enabled** | Pointer to **bool** | 是否启用调度。 | [optional] 
**CronSpec** | Pointer to **string** | cron 表达式。 | [optional] 
**Payload** | Pointer to **string** | 默认执行参数，JSON 字符串。 | [optional] 
**TimeoutSeconds** | Pointer to **int32** | 单次执行超时秒数。 | [optional] 
**AllowOverlap** | Pointer to **bool** | 是否允许重叠执行。 | [optional] 
**MaxAttempts** | Pointer to **int32** | 最大尝试次数，0 表示使用 Scheduler 配置中的兜底值。 | [optional] 
**MisfirePolicy** | Pointer to **string** | 错过计划时间后的处理策略。 | [optional] 
**StaleAfterSeconds** | Pointer to **int32** | 过期判断秒数；空值表示不过期。 | [optional] 

## Methods

### NewUpsertScheduledTaskReq

`func NewUpsertScheduledTaskReq() *UpsertScheduledTaskReq`

NewUpsertScheduledTaskReq instantiates a new UpsertScheduledTaskReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpsertScheduledTaskReqWithDefaults

`func NewUpsertScheduledTaskReqWithDefaults() *UpsertScheduledTaskReq`

NewUpsertScheduledTaskReqWithDefaults instantiates a new UpsertScheduledTaskReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *UpsertScheduledTaskReq) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UpsertScheduledTaskReq) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UpsertScheduledTaskReq) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *UpsertScheduledTaskReq) HasId() bool`

HasId returns a boolean if a field has been set.

### GetHandlerName

`func (o *UpsertScheduledTaskReq) GetHandlerName() string`

GetHandlerName returns the HandlerName field if non-nil, zero value otherwise.

### GetHandlerNameOk

`func (o *UpsertScheduledTaskReq) GetHandlerNameOk() (*string, bool)`

GetHandlerNameOk returns a tuple with the HandlerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandlerName

`func (o *UpsertScheduledTaskReq) SetHandlerName(v string)`

SetHandlerName sets HandlerName field to given value.

### HasHandlerName

`func (o *UpsertScheduledTaskReq) HasHandlerName() bool`

HasHandlerName returns a boolean if a field has been set.

### GetTitle

`func (o *UpsertScheduledTaskReq) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *UpsertScheduledTaskReq) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *UpsertScheduledTaskReq) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *UpsertScheduledTaskReq) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetDescription

`func (o *UpsertScheduledTaskReq) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *UpsertScheduledTaskReq) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *UpsertScheduledTaskReq) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *UpsertScheduledTaskReq) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetEnabled

`func (o *UpsertScheduledTaskReq) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *UpsertScheduledTaskReq) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *UpsertScheduledTaskReq) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *UpsertScheduledTaskReq) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetCronSpec

`func (o *UpsertScheduledTaskReq) GetCronSpec() string`

GetCronSpec returns the CronSpec field if non-nil, zero value otherwise.

### GetCronSpecOk

`func (o *UpsertScheduledTaskReq) GetCronSpecOk() (*string, bool)`

GetCronSpecOk returns a tuple with the CronSpec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCronSpec

`func (o *UpsertScheduledTaskReq) SetCronSpec(v string)`

SetCronSpec sets CronSpec field to given value.

### HasCronSpec

`func (o *UpsertScheduledTaskReq) HasCronSpec() bool`

HasCronSpec returns a boolean if a field has been set.

### GetPayload

`func (o *UpsertScheduledTaskReq) GetPayload() string`

GetPayload returns the Payload field if non-nil, zero value otherwise.

### GetPayloadOk

`func (o *UpsertScheduledTaskReq) GetPayloadOk() (*string, bool)`

GetPayloadOk returns a tuple with the Payload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPayload

`func (o *UpsertScheduledTaskReq) SetPayload(v string)`

SetPayload sets Payload field to given value.

### HasPayload

`func (o *UpsertScheduledTaskReq) HasPayload() bool`

HasPayload returns a boolean if a field has been set.

### GetTimeoutSeconds

`func (o *UpsertScheduledTaskReq) GetTimeoutSeconds() int32`

GetTimeoutSeconds returns the TimeoutSeconds field if non-nil, zero value otherwise.

### GetTimeoutSecondsOk

`func (o *UpsertScheduledTaskReq) GetTimeoutSecondsOk() (*int32, bool)`

GetTimeoutSecondsOk returns a tuple with the TimeoutSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeoutSeconds

`func (o *UpsertScheduledTaskReq) SetTimeoutSeconds(v int32)`

SetTimeoutSeconds sets TimeoutSeconds field to given value.

### HasTimeoutSeconds

`func (o *UpsertScheduledTaskReq) HasTimeoutSeconds() bool`

HasTimeoutSeconds returns a boolean if a field has been set.

### GetAllowOverlap

`func (o *UpsertScheduledTaskReq) GetAllowOverlap() bool`

GetAllowOverlap returns the AllowOverlap field if non-nil, zero value otherwise.

### GetAllowOverlapOk

`func (o *UpsertScheduledTaskReq) GetAllowOverlapOk() (*bool, bool)`

GetAllowOverlapOk returns a tuple with the AllowOverlap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowOverlap

`func (o *UpsertScheduledTaskReq) SetAllowOverlap(v bool)`

SetAllowOverlap sets AllowOverlap field to given value.

### HasAllowOverlap

`func (o *UpsertScheduledTaskReq) HasAllowOverlap() bool`

HasAllowOverlap returns a boolean if a field has been set.

### GetMaxAttempts

`func (o *UpsertScheduledTaskReq) GetMaxAttempts() int32`

GetMaxAttempts returns the MaxAttempts field if non-nil, zero value otherwise.

### GetMaxAttemptsOk

`func (o *UpsertScheduledTaskReq) GetMaxAttemptsOk() (*int32, bool)`

GetMaxAttemptsOk returns a tuple with the MaxAttempts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxAttempts

`func (o *UpsertScheduledTaskReq) SetMaxAttempts(v int32)`

SetMaxAttempts sets MaxAttempts field to given value.

### HasMaxAttempts

`func (o *UpsertScheduledTaskReq) HasMaxAttempts() bool`

HasMaxAttempts returns a boolean if a field has been set.

### GetMisfirePolicy

`func (o *UpsertScheduledTaskReq) GetMisfirePolicy() string`

GetMisfirePolicy returns the MisfirePolicy field if non-nil, zero value otherwise.

### GetMisfirePolicyOk

`func (o *UpsertScheduledTaskReq) GetMisfirePolicyOk() (*string, bool)`

GetMisfirePolicyOk returns a tuple with the MisfirePolicy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMisfirePolicy

`func (o *UpsertScheduledTaskReq) SetMisfirePolicy(v string)`

SetMisfirePolicy sets MisfirePolicy field to given value.

### HasMisfirePolicy

`func (o *UpsertScheduledTaskReq) HasMisfirePolicy() bool`

HasMisfirePolicy returns a boolean if a field has been set.

### GetStaleAfterSeconds

`func (o *UpsertScheduledTaskReq) GetStaleAfterSeconds() int32`

GetStaleAfterSeconds returns the StaleAfterSeconds field if non-nil, zero value otherwise.

### GetStaleAfterSecondsOk

`func (o *UpsertScheduledTaskReq) GetStaleAfterSecondsOk() (*int32, bool)`

GetStaleAfterSecondsOk returns a tuple with the StaleAfterSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStaleAfterSeconds

`func (o *UpsertScheduledTaskReq) SetStaleAfterSeconds(v int32)`

SetStaleAfterSeconds sets StaleAfterSeconds field to given value.

### HasStaleAfterSeconds

`func (o *UpsertScheduledTaskReq) HasStaleAfterSeconds() bool`

HasStaleAfterSeconds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


