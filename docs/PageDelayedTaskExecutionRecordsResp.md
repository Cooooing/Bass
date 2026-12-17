# PageDelayedTaskExecutionRecordsResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Page** | Pointer to [**PageResp**](PageResp.md) | 分页结果。 | [optional] 
**Rows** | Pointer to [**[]DelayedTaskExecutionRecord**](DelayedTaskExecutionRecord.md) | 执行记录列表。 | [optional] 

## Methods

### NewPageDelayedTaskExecutionRecordsResp

`func NewPageDelayedTaskExecutionRecordsResp() *PageDelayedTaskExecutionRecordsResp`

NewPageDelayedTaskExecutionRecordsResp instantiates a new PageDelayedTaskExecutionRecordsResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageDelayedTaskExecutionRecordsRespWithDefaults

`func NewPageDelayedTaskExecutionRecordsRespWithDefaults() *PageDelayedTaskExecutionRecordsResp`

NewPageDelayedTaskExecutionRecordsRespWithDefaults instantiates a new PageDelayedTaskExecutionRecordsResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPage

`func (o *PageDelayedTaskExecutionRecordsResp) GetPage() PageResp`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PageDelayedTaskExecutionRecordsResp) GetPageOk() (*PageResp, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PageDelayedTaskExecutionRecordsResp) SetPage(v PageResp)`

SetPage sets Page field to given value.

### HasPage

`func (o *PageDelayedTaskExecutionRecordsResp) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetRows

`func (o *PageDelayedTaskExecutionRecordsResp) GetRows() []DelayedTaskExecutionRecord`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *PageDelayedTaskExecutionRecordsResp) GetRowsOk() (*[]DelayedTaskExecutionRecord, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *PageDelayedTaskExecutionRecordsResp) SetRows(v []DelayedTaskExecutionRecord)`

SetRows sets Rows field to given value.

### HasRows

`func (o *PageDelayedTaskExecutionRecordsResp) HasRows() bool`

HasRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


