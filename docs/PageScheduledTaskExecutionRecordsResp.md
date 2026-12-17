# PageScheduledTaskExecutionRecordsResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Page** | Pointer to [**PageResp**](PageResp.md) | 分页结果。 | [optional] 
**Rows** | Pointer to [**[]ScheduledTaskExecutionRecord**](ScheduledTaskExecutionRecord.md) | 执行记录列表。 | [optional] 

## Methods

### NewPageScheduledTaskExecutionRecordsResp

`func NewPageScheduledTaskExecutionRecordsResp() *PageScheduledTaskExecutionRecordsResp`

NewPageScheduledTaskExecutionRecordsResp instantiates a new PageScheduledTaskExecutionRecordsResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageScheduledTaskExecutionRecordsRespWithDefaults

`func NewPageScheduledTaskExecutionRecordsRespWithDefaults() *PageScheduledTaskExecutionRecordsResp`

NewPageScheduledTaskExecutionRecordsRespWithDefaults instantiates a new PageScheduledTaskExecutionRecordsResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPage

`func (o *PageScheduledTaskExecutionRecordsResp) GetPage() PageResp`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PageScheduledTaskExecutionRecordsResp) GetPageOk() (*PageResp, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PageScheduledTaskExecutionRecordsResp) SetPage(v PageResp)`

SetPage sets Page field to given value.

### HasPage

`func (o *PageScheduledTaskExecutionRecordsResp) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetRows

`func (o *PageScheduledTaskExecutionRecordsResp) GetRows() []ScheduledTaskExecutionRecord`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *PageScheduledTaskExecutionRecordsResp) GetRowsOk() (*[]ScheduledTaskExecutionRecord, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *PageScheduledTaskExecutionRecordsResp) SetRows(v []ScheduledTaskExecutionRecord)`

SetRows sets Rows field to given value.

### HasRows

`func (o *PageScheduledTaskExecutionRecordsResp) HasRows() bool`

HasRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


