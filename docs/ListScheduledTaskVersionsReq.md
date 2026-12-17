# ListScheduledTaskVersionsReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ScheduledTaskId** | Pointer to **string** | 定时任务 ID。 | [optional] 
**Page** | Pointer to [**PageReq**](PageReq.md) | 分页参数。 | [optional] 

## Methods

### NewListScheduledTaskVersionsReq

`func NewListScheduledTaskVersionsReq() *ListScheduledTaskVersionsReq`

NewListScheduledTaskVersionsReq instantiates a new ListScheduledTaskVersionsReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListScheduledTaskVersionsReqWithDefaults

`func NewListScheduledTaskVersionsReqWithDefaults() *ListScheduledTaskVersionsReq`

NewListScheduledTaskVersionsReqWithDefaults instantiates a new ListScheduledTaskVersionsReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetScheduledTaskId

`func (o *ListScheduledTaskVersionsReq) GetScheduledTaskId() string`

GetScheduledTaskId returns the ScheduledTaskId field if non-nil, zero value otherwise.

### GetScheduledTaskIdOk

`func (o *ListScheduledTaskVersionsReq) GetScheduledTaskIdOk() (*string, bool)`

GetScheduledTaskIdOk returns a tuple with the ScheduledTaskId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledTaskId

`func (o *ListScheduledTaskVersionsReq) SetScheduledTaskId(v string)`

SetScheduledTaskId sets ScheduledTaskId field to given value.

### HasScheduledTaskId

`func (o *ListScheduledTaskVersionsReq) HasScheduledTaskId() bool`

HasScheduledTaskId returns a boolean if a field has been set.

### GetPage

`func (o *ListScheduledTaskVersionsReq) GetPage() PageReq`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *ListScheduledTaskVersionsReq) GetPageOk() (*PageReq, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *ListScheduledTaskVersionsReq) SetPage(v PageReq)`

SetPage sets Page field to given value.

### HasPage

`func (o *ListScheduledTaskVersionsReq) HasPage() bool`

HasPage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


