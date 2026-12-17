# CancelScheduledTaskExecutionResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Row** | Pointer to [**ScheduledTaskExecutionRecord**](ScheduledTaskExecutionRecord.md) | 执行记录。 | [optional] 

## Methods

### NewCancelScheduledTaskExecutionResp

`func NewCancelScheduledTaskExecutionResp() *CancelScheduledTaskExecutionResp`

NewCancelScheduledTaskExecutionResp instantiates a new CancelScheduledTaskExecutionResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCancelScheduledTaskExecutionRespWithDefaults

`func NewCancelScheduledTaskExecutionRespWithDefaults() *CancelScheduledTaskExecutionResp`

NewCancelScheduledTaskExecutionRespWithDefaults instantiates a new CancelScheduledTaskExecutionResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRow

`func (o *CancelScheduledTaskExecutionResp) GetRow() ScheduledTaskExecutionRecord`

GetRow returns the Row field if non-nil, zero value otherwise.

### GetRowOk

`func (o *CancelScheduledTaskExecutionResp) GetRowOk() (*ScheduledTaskExecutionRecord, bool)`

GetRowOk returns a tuple with the Row field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRow

`func (o *CancelScheduledTaskExecutionResp) SetRow(v ScheduledTaskExecutionRecord)`

SetRow sets Row field to given value.

### HasRow

`func (o *CancelScheduledTaskExecutionResp) HasRow() bool`

HasRow returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


