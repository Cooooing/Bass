# ReqDelayedTasksQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Ids** | Pointer to **[]string** | 延迟任务 ID 列表。 | [optional] 
**HandlerName** | Pointer to **string** | 代码内任务处理器。 | [optional] 
**Title** | Pointer to **string** | 展示标题。 | [optional] 
**Enabled** | Pointer to **bool** | 是否启用。 | [optional] 

## Methods

### NewReqDelayedTasksQuery

`func NewReqDelayedTasksQuery() *ReqDelayedTasksQuery`

NewReqDelayedTasksQuery instantiates a new ReqDelayedTasksQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReqDelayedTasksQueryWithDefaults

`func NewReqDelayedTasksQueryWithDefaults() *ReqDelayedTasksQuery`

NewReqDelayedTasksQueryWithDefaults instantiates a new ReqDelayedTasksQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIds

`func (o *ReqDelayedTasksQuery) GetIds() []string`

GetIds returns the Ids field if non-nil, zero value otherwise.

### GetIdsOk

`func (o *ReqDelayedTasksQuery) GetIdsOk() (*[]string, bool)`

GetIdsOk returns a tuple with the Ids field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIds

`func (o *ReqDelayedTasksQuery) SetIds(v []string)`

SetIds sets Ids field to given value.

### HasIds

`func (o *ReqDelayedTasksQuery) HasIds() bool`

HasIds returns a boolean if a field has been set.

### GetHandlerName

`func (o *ReqDelayedTasksQuery) GetHandlerName() string`

GetHandlerName returns the HandlerName field if non-nil, zero value otherwise.

### GetHandlerNameOk

`func (o *ReqDelayedTasksQuery) GetHandlerNameOk() (*string, bool)`

GetHandlerNameOk returns a tuple with the HandlerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandlerName

`func (o *ReqDelayedTasksQuery) SetHandlerName(v string)`

SetHandlerName sets HandlerName field to given value.

### HasHandlerName

`func (o *ReqDelayedTasksQuery) HasHandlerName() bool`

HasHandlerName returns a boolean if a field has been set.

### GetTitle

`func (o *ReqDelayedTasksQuery) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ReqDelayedTasksQuery) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ReqDelayedTasksQuery) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *ReqDelayedTasksQuery) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetEnabled

`func (o *ReqDelayedTasksQuery) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *ReqDelayedTasksQuery) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *ReqDelayedTasksQuery) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *ReqDelayedTasksQuery) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


