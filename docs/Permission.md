# Permission

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | 权限 ID。 | [optional] 
**Realm** | Pointer to **string** | 登录域。 | [optional] 
**Description** | Pointer to **string** | 管理员可读说明。 | [optional] 
**Type** | Pointer to **string** | 节点类型，取值为 root_menu、menu 或 button。 | [optional] 
**ParentId** | Pointer to **string** | 父节点 ID；根菜单不设置。 | [optional] 
**Route** | Pointer to **string** | realm 内唯一的前端路由或按钮权限标识。 | [optional] 
**Icon** | Pointer to **string** | 前端图标标识。 | [optional] 
**Sort** | Pointer to **int32** | 同级排序值。 | [optional] 
**Enabled** | Pointer to **bool** | 是否启用。 | [optional] 
**ApiIds** | Pointer to **[]string** | 关联 API 目录 ID。 | [optional] 
**CreatedBy** | Pointer to [**AccountReference**](AccountReference.md) | 创建人账号。 | [optional] 
**UpdatedBy** | Pointer to [**AccountReference**](AccountReference.md) | 最后更新人账号。 | [optional] 
**CreatedAt** | Pointer to **time.Time** | 创建时间。 | [optional] 
**UpdatedAt** | Pointer to **time.Time** | 更新时间。 | [optional] 
**Children** | Pointer to [**[]Permission**](Permission.md) | 子权限节点，按同级排序值升序排列。 | [optional] 

## Methods

### NewPermission

`func NewPermission() *Permission`

NewPermission instantiates a new Permission object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPermissionWithDefaults

`func NewPermissionWithDefaults() *Permission`

NewPermissionWithDefaults instantiates a new Permission object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Permission) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Permission) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Permission) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Permission) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRealm

`func (o *Permission) GetRealm() string`

GetRealm returns the Realm field if non-nil, zero value otherwise.

### GetRealmOk

`func (o *Permission) GetRealmOk() (*string, bool)`

GetRealmOk returns a tuple with the Realm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRealm

`func (o *Permission) SetRealm(v string)`

SetRealm sets Realm field to given value.

### HasRealm

`func (o *Permission) HasRealm() bool`

HasRealm returns a boolean if a field has been set.

### GetDescription

`func (o *Permission) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *Permission) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *Permission) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *Permission) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetType

`func (o *Permission) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Permission) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Permission) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *Permission) HasType() bool`

HasType returns a boolean if a field has been set.

### GetParentId

`func (o *Permission) GetParentId() string`

GetParentId returns the ParentId field if non-nil, zero value otherwise.

### GetParentIdOk

`func (o *Permission) GetParentIdOk() (*string, bool)`

GetParentIdOk returns a tuple with the ParentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentId

`func (o *Permission) SetParentId(v string)`

SetParentId sets ParentId field to given value.

### HasParentId

`func (o *Permission) HasParentId() bool`

HasParentId returns a boolean if a field has been set.

### GetRoute

`func (o *Permission) GetRoute() string`

GetRoute returns the Route field if non-nil, zero value otherwise.

### GetRouteOk

`func (o *Permission) GetRouteOk() (*string, bool)`

GetRouteOk returns a tuple with the Route field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoute

`func (o *Permission) SetRoute(v string)`

SetRoute sets Route field to given value.

### HasRoute

`func (o *Permission) HasRoute() bool`

HasRoute returns a boolean if a field has been set.

### GetIcon

`func (o *Permission) GetIcon() string`

GetIcon returns the Icon field if non-nil, zero value otherwise.

### GetIconOk

`func (o *Permission) GetIconOk() (*string, bool)`

GetIconOk returns a tuple with the Icon field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIcon

`func (o *Permission) SetIcon(v string)`

SetIcon sets Icon field to given value.

### HasIcon

`func (o *Permission) HasIcon() bool`

HasIcon returns a boolean if a field has been set.

### GetSort

`func (o *Permission) GetSort() int32`

GetSort returns the Sort field if non-nil, zero value otherwise.

### GetSortOk

`func (o *Permission) GetSortOk() (*int32, bool)`

GetSortOk returns a tuple with the Sort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSort

`func (o *Permission) SetSort(v int32)`

SetSort sets Sort field to given value.

### HasSort

`func (o *Permission) HasSort() bool`

HasSort returns a boolean if a field has been set.

### GetEnabled

`func (o *Permission) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *Permission) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *Permission) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *Permission) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetApiIds

`func (o *Permission) GetApiIds() []string`

GetApiIds returns the ApiIds field if non-nil, zero value otherwise.

### GetApiIdsOk

`func (o *Permission) GetApiIdsOk() (*[]string, bool)`

GetApiIdsOk returns a tuple with the ApiIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiIds

`func (o *Permission) SetApiIds(v []string)`

SetApiIds sets ApiIds field to given value.

### HasApiIds

`func (o *Permission) HasApiIds() bool`

HasApiIds returns a boolean if a field has been set.

### GetCreatedBy

`func (o *Permission) GetCreatedBy() AccountReference`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *Permission) GetCreatedByOk() (*AccountReference, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *Permission) SetCreatedBy(v AccountReference)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *Permission) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetUpdatedBy

`func (o *Permission) GetUpdatedBy() AccountReference`

GetUpdatedBy returns the UpdatedBy field if non-nil, zero value otherwise.

### GetUpdatedByOk

`func (o *Permission) GetUpdatedByOk() (*AccountReference, bool)`

GetUpdatedByOk returns a tuple with the UpdatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedBy

`func (o *Permission) SetUpdatedBy(v AccountReference)`

SetUpdatedBy sets UpdatedBy field to given value.

### HasUpdatedBy

`func (o *Permission) HasUpdatedBy() bool`

HasUpdatedBy returns a boolean if a field has been set.

### GetCreatedAt

`func (o *Permission) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *Permission) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *Permission) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *Permission) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *Permission) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *Permission) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *Permission) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *Permission) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetChildren

`func (o *Permission) GetChildren() []Permission`

GetChildren returns the Children field if non-nil, zero value otherwise.

### GetChildrenOk

`func (o *Permission) GetChildrenOk() (*[]Permission, bool)`

GetChildrenOk returns a tuple with the Children field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChildren

`func (o *Permission) SetChildren(v []Permission)`

SetChildren sets Children field to given value.

### HasChildren

`func (o *Permission) HasChildren() bool`

HasChildren returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


