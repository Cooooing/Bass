# UpsertPermissionReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | 权限 ID；零表示新增。 | [optional] 
**Realm** | Pointer to **string** | 登录域。 | [optional] 
**Description** | Pointer to **string** | 管理员可读说明。 | [optional] 
**Type** | Pointer to **string** | 节点类型，取值为 root_menu、menu 或 button。 | [optional] 
**ParentId** | Pointer to **string** | 父节点 ID；根菜单不设置。 | [optional] 
**Route** | Pointer to **string** | realm 内唯一的前端路由或按钮权限标识。 | [optional] 
**Icon** | Pointer to **string** | 前端图标标识。 | [optional] 
**Sort** | Pointer to **int32** | 同级排序值。 | [optional] 
**Enabled** | Pointer to **bool** | 是否启用；新增时未设置默认启用，修改时未设置保持现状。 | [optional] 
**ApiIds** | Pointer to **[]string** | 关联 API 目录 ID。 | [optional] 

## Methods

### NewUpsertPermissionReq

`func NewUpsertPermissionReq() *UpsertPermissionReq`

NewUpsertPermissionReq instantiates a new UpsertPermissionReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpsertPermissionReqWithDefaults

`func NewUpsertPermissionReqWithDefaults() *UpsertPermissionReq`

NewUpsertPermissionReqWithDefaults instantiates a new UpsertPermissionReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *UpsertPermissionReq) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UpsertPermissionReq) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UpsertPermissionReq) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *UpsertPermissionReq) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRealm

`func (o *UpsertPermissionReq) GetRealm() string`

GetRealm returns the Realm field if non-nil, zero value otherwise.

### GetRealmOk

`func (o *UpsertPermissionReq) GetRealmOk() (*string, bool)`

GetRealmOk returns a tuple with the Realm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRealm

`func (o *UpsertPermissionReq) SetRealm(v string)`

SetRealm sets Realm field to given value.

### HasRealm

`func (o *UpsertPermissionReq) HasRealm() bool`

HasRealm returns a boolean if a field has been set.

### GetDescription

`func (o *UpsertPermissionReq) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *UpsertPermissionReq) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *UpsertPermissionReq) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *UpsertPermissionReq) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetType

`func (o *UpsertPermissionReq) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *UpsertPermissionReq) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *UpsertPermissionReq) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *UpsertPermissionReq) HasType() bool`

HasType returns a boolean if a field has been set.

### GetParentId

`func (o *UpsertPermissionReq) GetParentId() string`

GetParentId returns the ParentId field if non-nil, zero value otherwise.

### GetParentIdOk

`func (o *UpsertPermissionReq) GetParentIdOk() (*string, bool)`

GetParentIdOk returns a tuple with the ParentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentId

`func (o *UpsertPermissionReq) SetParentId(v string)`

SetParentId sets ParentId field to given value.

### HasParentId

`func (o *UpsertPermissionReq) HasParentId() bool`

HasParentId returns a boolean if a field has been set.

### GetRoute

`func (o *UpsertPermissionReq) GetRoute() string`

GetRoute returns the Route field if non-nil, zero value otherwise.

### GetRouteOk

`func (o *UpsertPermissionReq) GetRouteOk() (*string, bool)`

GetRouteOk returns a tuple with the Route field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoute

`func (o *UpsertPermissionReq) SetRoute(v string)`

SetRoute sets Route field to given value.

### HasRoute

`func (o *UpsertPermissionReq) HasRoute() bool`

HasRoute returns a boolean if a field has been set.

### GetIcon

`func (o *UpsertPermissionReq) GetIcon() string`

GetIcon returns the Icon field if non-nil, zero value otherwise.

### GetIconOk

`func (o *UpsertPermissionReq) GetIconOk() (*string, bool)`

GetIconOk returns a tuple with the Icon field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIcon

`func (o *UpsertPermissionReq) SetIcon(v string)`

SetIcon sets Icon field to given value.

### HasIcon

`func (o *UpsertPermissionReq) HasIcon() bool`

HasIcon returns a boolean if a field has been set.

### GetSort

`func (o *UpsertPermissionReq) GetSort() int32`

GetSort returns the Sort field if non-nil, zero value otherwise.

### GetSortOk

`func (o *UpsertPermissionReq) GetSortOk() (*int32, bool)`

GetSortOk returns a tuple with the Sort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSort

`func (o *UpsertPermissionReq) SetSort(v int32)`

SetSort sets Sort field to given value.

### HasSort

`func (o *UpsertPermissionReq) HasSort() bool`

HasSort returns a boolean if a field has been set.

### GetEnabled

`func (o *UpsertPermissionReq) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *UpsertPermissionReq) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *UpsertPermissionReq) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *UpsertPermissionReq) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetApiIds

`func (o *UpsertPermissionReq) GetApiIds() []string`

GetApiIds returns the ApiIds field if non-nil, zero value otherwise.

### GetApiIdsOk

`func (o *UpsertPermissionReq) GetApiIdsOk() (*[]string, bool)`

GetApiIdsOk returns a tuple with the ApiIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiIds

`func (o *UpsertPermissionReq) SetApiIds(v []string)`

SetApiIds sets ApiIds field to given value.

### HasApiIds

`func (o *UpsertPermissionReq) HasApiIds() bool`

HasApiIds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


