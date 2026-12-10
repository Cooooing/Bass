# AccountRoleAssignment

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RoleId** | Pointer to **string** | 角色 ID。 | [optional] 
**ExpiresAt** | Pointer to **time.Time** | 授权过期时间；未设置表示永久。 | [optional] 

## Methods

### NewAccountRoleAssignment

`func NewAccountRoleAssignment() *AccountRoleAssignment`

NewAccountRoleAssignment instantiates a new AccountRoleAssignment object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAccountRoleAssignmentWithDefaults

`func NewAccountRoleAssignmentWithDefaults() *AccountRoleAssignment`

NewAccountRoleAssignmentWithDefaults instantiates a new AccountRoleAssignment object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRoleId

`func (o *AccountRoleAssignment) GetRoleId() string`

GetRoleId returns the RoleId field if non-nil, zero value otherwise.

### GetRoleIdOk

`func (o *AccountRoleAssignment) GetRoleIdOk() (*string, bool)`

GetRoleIdOk returns a tuple with the RoleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoleId

`func (o *AccountRoleAssignment) SetRoleId(v string)`

SetRoleId sets RoleId field to given value.

### HasRoleId

`func (o *AccountRoleAssignment) HasRoleId() bool`

HasRoleId returns a boolean if a field has been set.

### GetExpiresAt

`func (o *AccountRoleAssignment) GetExpiresAt() time.Time`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *AccountRoleAssignment) GetExpiresAtOk() (*time.Time, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *AccountRoleAssignment) SetExpiresAt(v time.Time)`

SetExpiresAt sets ExpiresAt field to given value.

### HasExpiresAt

`func (o *AccountRoleAssignment) HasExpiresAt() bool`

HasExpiresAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


