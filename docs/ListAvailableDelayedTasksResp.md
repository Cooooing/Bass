# ListAvailableDelayedTasksResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Rows** | Pointer to [**[]RespAvailableTask**](RespAvailableTask.md) | 可用任务列表。 | [optional] 

## Methods

### NewListAvailableDelayedTasksResp

`func NewListAvailableDelayedTasksResp() *ListAvailableDelayedTasksResp`

NewListAvailableDelayedTasksResp instantiates a new ListAvailableDelayedTasksResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListAvailableDelayedTasksRespWithDefaults

`func NewListAvailableDelayedTasksRespWithDefaults() *ListAvailableDelayedTasksResp`

NewListAvailableDelayedTasksRespWithDefaults instantiates a new ListAvailableDelayedTasksResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRows

`func (o *ListAvailableDelayedTasksResp) GetRows() []RespAvailableTask`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *ListAvailableDelayedTasksResp) GetRowsOk() (*[]RespAvailableTask, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *ListAvailableDelayedTasksResp) SetRows(v []RespAvailableTask)`

SetRows sets Rows field to given value.

### HasRows

`func (o *ListAvailableDelayedTasksResp) HasRows() bool`

HasRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


