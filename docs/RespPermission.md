# RespPermission

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | 权限 ID。 | [optional] 
**Type** | Pointer to **string** | 节点类型，取值为 root_menu、menu 或 button。 | [optional] 
**ParentId** | Pointer to **string** | 父节点 ID；根菜单不设置。 | [optional] 
**Route** | Pointer to **string** | 前端路由或按钮权限标识。 | [optional] 
**Icon** | Pointer to **string** | 前端图标标识。 | [optional] 
**Sort** | Pointer to **int32** | 同级排序值。 | [optional] 

## Methods

### NewRespPermission

`func NewRespPermission() *RespPermission`

NewRespPermission instantiates a new RespPermission object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRespPermissionWithDefaults

`func NewRespPermissionWithDefaults() *RespPermission`

NewRespPermissionWithDefaults instantiates a new RespPermission object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *RespPermission) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RespPermission) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RespPermission) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RespPermission) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *RespPermission) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RespPermission) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RespPermission) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *RespPermission) HasType() bool`

HasType returns a boolean if a field has been set.

### GetParentId

`func (o *RespPermission) GetParentId() string`

GetParentId returns the ParentId field if non-nil, zero value otherwise.

### GetParentIdOk

`func (o *RespPermission) GetParentIdOk() (*string, bool)`

GetParentIdOk returns a tuple with the ParentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentId

`func (o *RespPermission) SetParentId(v string)`

SetParentId sets ParentId field to given value.

### HasParentId

`func (o *RespPermission) HasParentId() bool`

HasParentId returns a boolean if a field has been set.

### GetRoute

`func (o *RespPermission) GetRoute() string`

GetRoute returns the Route field if non-nil, zero value otherwise.

### GetRouteOk

`func (o *RespPermission) GetRouteOk() (*string, bool)`

GetRouteOk returns a tuple with the Route field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoute

`func (o *RespPermission) SetRoute(v string)`

SetRoute sets Route field to given value.

### HasRoute

`func (o *RespPermission) HasRoute() bool`

HasRoute returns a boolean if a field has been set.

### GetIcon

`func (o *RespPermission) GetIcon() string`

GetIcon returns the Icon field if non-nil, zero value otherwise.

### GetIconOk

`func (o *RespPermission) GetIconOk() (*string, bool)`

GetIconOk returns a tuple with the Icon field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIcon

`func (o *RespPermission) SetIcon(v string)`

SetIcon sets Icon field to given value.

### HasIcon

`func (o *RespPermission) HasIcon() bool`

HasIcon returns a boolean if a field has been set.

### GetSort

`func (o *RespPermission) GetSort() int32`

GetSort returns the Sort field if non-nil, zero value otherwise.

### GetSortOk

`func (o *RespPermission) GetSortOk() (*int32, bool)`

GetSortOk returns a tuple with the Sort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSort

`func (o *RespPermission) SetSort(v int32)`

SetSort sets Sort field to given value.

### HasSort

`func (o *RespPermission) HasSort() bool`

HasSort returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


