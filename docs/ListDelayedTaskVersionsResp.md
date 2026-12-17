# ListDelayedTaskVersionsResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Page** | Pointer to [**PageResp**](PageResp.md) | 分页结果。 | [optional] 
**Rows** | Pointer to [**[]DelayedTaskVersion**](DelayedTaskVersion.md) | 配置快照，按版本号倒序排列。 | [optional] 

## Methods

### NewListDelayedTaskVersionsResp

`func NewListDelayedTaskVersionsResp() *ListDelayedTaskVersionsResp`

NewListDelayedTaskVersionsResp instantiates a new ListDelayedTaskVersionsResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListDelayedTaskVersionsRespWithDefaults

`func NewListDelayedTaskVersionsRespWithDefaults() *ListDelayedTaskVersionsResp`

NewListDelayedTaskVersionsRespWithDefaults instantiates a new ListDelayedTaskVersionsResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPage

`func (o *ListDelayedTaskVersionsResp) GetPage() PageResp`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *ListDelayedTaskVersionsResp) GetPageOk() (*PageResp, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *ListDelayedTaskVersionsResp) SetPage(v PageResp)`

SetPage sets Page field to given value.

### HasPage

`func (o *ListDelayedTaskVersionsResp) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetRows

`func (o *ListDelayedTaskVersionsResp) GetRows() []DelayedTaskVersion`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *ListDelayedTaskVersionsResp) GetRowsOk() (*[]DelayedTaskVersion, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *ListDelayedTaskVersionsResp) SetRows(v []DelayedTaskVersion)`

SetRows sets Rows field to given value.

### HasRows

`func (o *ListDelayedTaskVersionsResp) HasRows() bool`

HasRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


