# UpsertRoleReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | 角色 ID；零表示新增。 | [optional] 
**Realm** | Pointer to **string** | 登录域。 | [optional] 
**Name** | Pointer to **string** | 角色名称。 | [optional] 
**Description** | Pointer to **string** | 角色说明。 | [optional] 
**Enabled** | Pointer to **bool** | 是否启用；新增时未设置默认启用，修改时未设置保持现状。 | [optional] 

## Methods

### NewUpsertRoleReq

`func NewUpsertRoleReq() *UpsertRoleReq`

NewUpsertRoleReq instantiates a new UpsertRoleReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpsertRoleReqWithDefaults

`func NewUpsertRoleReqWithDefaults() *UpsertRoleReq`

NewUpsertRoleReqWithDefaults instantiates a new UpsertRoleReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *UpsertRoleReq) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UpsertRoleReq) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UpsertRoleReq) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *UpsertRoleReq) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRealm

`func (o *UpsertRoleReq) GetRealm() string`

GetRealm returns the Realm field if non-nil, zero value otherwise.

### GetRealmOk

`func (o *UpsertRoleReq) GetRealmOk() (*string, bool)`

GetRealmOk returns a tuple with the Realm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRealm

`func (o *UpsertRoleReq) SetRealm(v string)`

SetRealm sets Realm field to given value.

### HasRealm

`func (o *UpsertRoleReq) HasRealm() bool`

HasRealm returns a boolean if a field has been set.

### GetName

`func (o *UpsertRoleReq) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *UpsertRoleReq) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *UpsertRoleReq) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *UpsertRoleReq) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDescription

`func (o *UpsertRoleReq) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *UpsertRoleReq) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *UpsertRoleReq) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *UpsertRoleReq) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetEnabled

`func (o *UpsertRoleReq) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *UpsertRoleReq) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *UpsertRoleReq) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *UpsertRoleReq) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


