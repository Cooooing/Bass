# ReqScheduledTasksQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Ids** | Pointer to **[]string** | 定时任务 ID 列表。 | [optional] 
**HandlerName** | Pointer to **string** | 代码内任务处理器。 | [optional] 
**Title** | Pointer to **string** | 展示标题。 | [optional] 
**Enabled** | Pointer to **bool** | 是否启用调度。 | [optional] 

## Methods

### NewReqScheduledTasksQuery

`func NewReqScheduledTasksQuery() *ReqScheduledTasksQuery`

NewReqScheduledTasksQuery instantiates a new ReqScheduledTasksQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReqScheduledTasksQueryWithDefaults

`func NewReqScheduledTasksQueryWithDefaults() *ReqScheduledTasksQuery`

NewReqScheduledTasksQueryWithDefaults instantiates a new ReqScheduledTasksQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIds

`func (o *ReqScheduledTasksQuery) GetIds() []string`

GetIds returns the Ids field if non-nil, zero value otherwise.

### GetIdsOk

`func (o *ReqScheduledTasksQuery) GetIdsOk() (*[]string, bool)`

GetIdsOk returns a tuple with the Ids field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIds

`func (o *ReqScheduledTasksQuery) SetIds(v []string)`

SetIds sets Ids field to given value.

### HasIds

`func (o *ReqScheduledTasksQuery) HasIds() bool`

HasIds returns a boolean if a field has been set.

### GetHandlerName

`func (o *ReqScheduledTasksQuery) GetHandlerName() string`

GetHandlerName returns the HandlerName field if non-nil, zero value otherwise.

### GetHandlerNameOk

`func (o *ReqScheduledTasksQuery) GetHandlerNameOk() (*string, bool)`

GetHandlerNameOk returns a tuple with the HandlerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandlerName

`func (o *ReqScheduledTasksQuery) SetHandlerName(v string)`

SetHandlerName sets HandlerName field to given value.

### HasHandlerName

`func (o *ReqScheduledTasksQuery) HasHandlerName() bool`

HasHandlerName returns a boolean if a field has been set.

### GetTitle

`func (o *ReqScheduledTasksQuery) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ReqScheduledTasksQuery) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ReqScheduledTasksQuery) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *ReqScheduledTasksQuery) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetEnabled

`func (o *ReqScheduledTasksQuery) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *ReqScheduledTasksQuery) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *ReqScheduledTasksQuery) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *ReqScheduledTasksQuery) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


