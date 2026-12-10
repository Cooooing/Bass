# SetRolePermissionsReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RoleId** | Pointer to **string** | 角色 ID。 | [optional] 
**Realm** | Pointer to **string** | 登录域。 | [optional] 
**PermissionIds** | Pointer to **[]string** | 完整权限 ID 集合。 | [optional] 

## Methods

### NewSetRolePermissionsReq

`func NewSetRolePermissionsReq() *SetRolePermissionsReq`

NewSetRolePermissionsReq instantiates a new SetRolePermissionsReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetRolePermissionsReqWithDefaults

`func NewSetRolePermissionsReqWithDefaults() *SetRolePermissionsReq`

NewSetRolePermissionsReqWithDefaults instantiates a new SetRolePermissionsReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRoleId

`func (o *SetRolePermissionsReq) GetRoleId() string`

GetRoleId returns the RoleId field if non-nil, zero value otherwise.

### GetRoleIdOk

`func (o *SetRolePermissionsReq) GetRoleIdOk() (*string, bool)`

GetRoleIdOk returns a tuple with the RoleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoleId

`func (o *SetRolePermissionsReq) SetRoleId(v string)`

SetRoleId sets RoleId field to given value.

### HasRoleId

`func (o *SetRolePermissionsReq) HasRoleId() bool`

HasRoleId returns a boolean if a field has been set.

### GetRealm

`func (o *SetRolePermissionsReq) GetRealm() string`

GetRealm returns the Realm field if non-nil, zero value otherwise.

### GetRealmOk

`func (o *SetRolePermissionsReq) GetRealmOk() (*string, bool)`

GetRealmOk returns a tuple with the Realm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRealm

`func (o *SetRolePermissionsReq) SetRealm(v string)`

SetRealm sets Realm field to given value.

### HasRealm

`func (o *SetRolePermissionsReq) HasRealm() bool`

HasRealm returns a boolean if a field has been set.

### GetPermissionIds

`func (o *SetRolePermissionsReq) GetPermissionIds() []string`

GetPermissionIds returns the PermissionIds field if non-nil, zero value otherwise.

### GetPermissionIdsOk

`func (o *SetRolePermissionsReq) GetPermissionIdsOk() (*[]string, bool)`

GetPermissionIdsOk returns a tuple with the PermissionIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPermissionIds

`func (o *SetRolePermissionsReq) SetPermissionIds(v []string)`

SetPermissionIds sets PermissionIds field to given value.

### HasPermissionIds

`func (o *SetRolePermissionsReq) HasPermissionIds() bool`

HasPermissionIds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


