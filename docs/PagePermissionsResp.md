# PagePermissionsResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Rows** | Pointer to [**[]Permission**](Permission.md) | 根菜单分页结果；每个根菜单包含匹配节点及其必要祖先路径。 | [optional] 
**Page** | Pointer to [**PageResp**](PageResp.md) | 分页结果。 | [optional] 

## Methods

### NewPagePermissionsResp

`func NewPagePermissionsResp() *PagePermissionsResp`

NewPagePermissionsResp instantiates a new PagePermissionsResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagePermissionsRespWithDefaults

`func NewPagePermissionsRespWithDefaults() *PagePermissionsResp`

NewPagePermissionsRespWithDefaults instantiates a new PagePermissionsResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRows

`func (o *PagePermissionsResp) GetRows() []Permission`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *PagePermissionsResp) GetRowsOk() (*[]Permission, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *PagePermissionsResp) SetRows(v []Permission)`

SetRows sets Rows field to given value.

### HasRows

`func (o *PagePermissionsResp) HasRows() bool`

HasRows returns a boolean if a field has been set.

### GetPage

`func (o *PagePermissionsResp) GetPage() PageResp`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PagePermissionsResp) GetPageOk() (*PageResp, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PagePermissionsResp) SetPage(v PageResp)`

SetPage sets Page field to given value.

### HasPage

`func (o *PagePermissionsResp) HasPage() bool`

HasPage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


