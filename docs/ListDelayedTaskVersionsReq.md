# ListDelayedTaskVersionsReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DelayedTaskId** | Pointer to **string** | 延迟任务 ID。 | [optional] 
**Page** | Pointer to [**PageReq**](PageReq.md) | 分页参数。 | [optional] 

## Methods

### NewListDelayedTaskVersionsReq

`func NewListDelayedTaskVersionsReq() *ListDelayedTaskVersionsReq`

NewListDelayedTaskVersionsReq instantiates a new ListDelayedTaskVersionsReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListDelayedTaskVersionsReqWithDefaults

`func NewListDelayedTaskVersionsReqWithDefaults() *ListDelayedTaskVersionsReq`

NewListDelayedTaskVersionsReqWithDefaults instantiates a new ListDelayedTaskVersionsReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDelayedTaskId

`func (o *ListDelayedTaskVersionsReq) GetDelayedTaskId() string`

GetDelayedTaskId returns the DelayedTaskId field if non-nil, zero value otherwise.

### GetDelayedTaskIdOk

`func (o *ListDelayedTaskVersionsReq) GetDelayedTaskIdOk() (*string, bool)`

GetDelayedTaskIdOk returns a tuple with the DelayedTaskId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDelayedTaskId

`func (o *ListDelayedTaskVersionsReq) SetDelayedTaskId(v string)`

SetDelayedTaskId sets DelayedTaskId field to given value.

### HasDelayedTaskId

`func (o *ListDelayedTaskVersionsReq) HasDelayedTaskId() bool`

HasDelayedTaskId returns a boolean if a field has been set.

### GetPage

`func (o *ListDelayedTaskVersionsReq) GetPage() PageReq`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *ListDelayedTaskVersionsReq) GetPageOk() (*PageReq, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *ListDelayedTaskVersionsReq) SetPage(v PageReq)`

SetPage sets Page field to given value.

### HasPage

`func (o *ListDelayedTaskVersionsReq) HasPage() bool`

HasPage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


