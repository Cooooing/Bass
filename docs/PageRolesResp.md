# PageRolesResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Rows** | Pointer to [**[]Role**](Role.md) | 角色列表。 | [optional] 
**Page** | Pointer to [**PageResp**](PageResp.md) | 分页结果。 | [optional] 

## Methods

### NewPageRolesResp

`func NewPageRolesResp() *PageRolesResp`

NewPageRolesResp instantiates a new PageRolesResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageRolesRespWithDefaults

`func NewPageRolesRespWithDefaults() *PageRolesResp`

NewPageRolesRespWithDefaults instantiates a new PageRolesResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRows

`func (o *PageRolesResp) GetRows() []Role`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *PageRolesResp) GetRowsOk() (*[]Role, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *PageRolesResp) SetRows(v []Role)`

SetRows sets Rows field to given value.

### HasRows

`func (o *PageRolesResp) HasRows() bool`

HasRows returns a boolean if a field has been set.

### GetPage

`func (o *PageRolesResp) GetPage() PageResp`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PageRolesResp) GetPageOk() (*PageResp, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PageRolesResp) SetPage(v PageResp)`

SetPage sets Page field to given value.

### HasPage

`func (o *PageRolesResp) HasPage() bool`

HasPage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


