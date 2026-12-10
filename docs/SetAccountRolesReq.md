# SetAccountRolesReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UserId** | Pointer to **string** | 被授权账号 ID。 | [optional] 
**Realm** | Pointer to **string** | 登录域。 | [optional] 
**Assignments** | Pointer to [**[]AccountRoleAssignment**](AccountRoleAssignment.md) | 指定登录域内完整角色授权集合。 | [optional] 

## Methods

### NewSetAccountRolesReq

`func NewSetAccountRolesReq() *SetAccountRolesReq`

NewSetAccountRolesReq instantiates a new SetAccountRolesReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetAccountRolesReqWithDefaults

`func NewSetAccountRolesReqWithDefaults() *SetAccountRolesReq`

NewSetAccountRolesReqWithDefaults instantiates a new SetAccountRolesReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUserId

`func (o *SetAccountRolesReq) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *SetAccountRolesReq) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *SetAccountRolesReq) SetUserId(v string)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *SetAccountRolesReq) HasUserId() bool`

HasUserId returns a boolean if a field has been set.

### GetRealm

`func (o *SetAccountRolesReq) GetRealm() string`

GetRealm returns the Realm field if non-nil, zero value otherwise.

### GetRealmOk

`func (o *SetAccountRolesReq) GetRealmOk() (*string, bool)`

GetRealmOk returns a tuple with the Realm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRealm

`func (o *SetAccountRolesReq) SetRealm(v string)`

SetRealm sets Realm field to given value.

### HasRealm

`func (o *SetAccountRolesReq) HasRealm() bool`

HasRealm returns a boolean if a field has been set.

### GetAssignments

`func (o *SetAccountRolesReq) GetAssignments() []AccountRoleAssignment`

GetAssignments returns the Assignments field if non-nil, zero value otherwise.

### GetAssignmentsOk

`func (o *SetAccountRolesReq) GetAssignmentsOk() (*[]AccountRoleAssignment, bool)`

GetAssignmentsOk returns a tuple with the Assignments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignments

`func (o *SetAccountRolesReq) SetAssignments(v []AccountRoleAssignment)`

SetAssignments sets Assignments field to given value.

### HasAssignments

`func (o *SetAccountRolesReq) HasAssignments() bool`

HasAssignments returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


