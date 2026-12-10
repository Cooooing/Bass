# UpsertRoleResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Row** | Pointer to [**Role**](Role.md) | 已保存角色。 | [optional] 

## Methods

### NewUpsertRoleResp

`func NewUpsertRoleResp() *UpsertRoleResp`

NewUpsertRoleResp instantiates a new UpsertRoleResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpsertRoleRespWithDefaults

`func NewUpsertRoleRespWithDefaults() *UpsertRoleResp`

NewUpsertRoleRespWithDefaults instantiates a new UpsertRoleResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRow

`func (o *UpsertRoleResp) GetRow() Role`

GetRow returns the Row field if non-nil, zero value otherwise.

### GetRowOk

`func (o *UpsertRoleResp) GetRowOk() (*Role, bool)`

GetRowOk returns a tuple with the Row field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRow

`func (o *UpsertRoleResp) SetRow(v Role)`

SetRow sets Row field to given value.

### HasRow

`func (o *UpsertRoleResp) HasRow() bool`

HasRow returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


