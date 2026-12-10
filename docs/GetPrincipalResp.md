# GetPrincipalResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Roles** | Pointer to [**[]RespRole**](RespRole.md) | 当前账号拥有的启用角色。 | [optional] 
**Permissions** | Pointer to [**[]RespPermission**](RespPermission.md) | 可见菜单和按钮权限树的扁平节点。 | [optional] 

## Methods

### NewGetPrincipalResp

`func NewGetPrincipalResp() *GetPrincipalResp`

NewGetPrincipalResp instantiates a new GetPrincipalResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetPrincipalRespWithDefaults

`func NewGetPrincipalRespWithDefaults() *GetPrincipalResp`

NewGetPrincipalRespWithDefaults instantiates a new GetPrincipalResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRoles

`func (o *GetPrincipalResp) GetRoles() []RespRole`

GetRoles returns the Roles field if non-nil, zero value otherwise.

### GetRolesOk

`func (o *GetPrincipalResp) GetRolesOk() (*[]RespRole, bool)`

GetRolesOk returns a tuple with the Roles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoles

`func (o *GetPrincipalResp) SetRoles(v []RespRole)`

SetRoles sets Roles field to given value.

### HasRoles

`func (o *GetPrincipalResp) HasRoles() bool`

HasRoles returns a boolean if a field has been set.

### GetPermissions

`func (o *GetPrincipalResp) GetPermissions() []RespPermission`

GetPermissions returns the Permissions field if non-nil, zero value otherwise.

### GetPermissionsOk

`func (o *GetPrincipalResp) GetPermissionsOk() (*[]RespPermission, bool)`

GetPermissionsOk returns a tuple with the Permissions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPermissions

`func (o *GetPrincipalResp) SetPermissions(v []RespPermission)`

SetPermissions sets Permissions field to given value.

### HasPermissions

`func (o *GetPrincipalResp) HasPermissions() bool`

HasPermissions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


