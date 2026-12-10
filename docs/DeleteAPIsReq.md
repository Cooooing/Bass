# DeleteAPIsReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Realm** | Pointer to **string** | 登录域。 | [optional] 
**Ids** | Pointer to **[]string** | API 目录 ID。 | [optional] 

## Methods

### NewDeleteAPIsReq

`func NewDeleteAPIsReq() *DeleteAPIsReq`

NewDeleteAPIsReq instantiates a new DeleteAPIsReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeleteAPIsReqWithDefaults

`func NewDeleteAPIsReqWithDefaults() *DeleteAPIsReq`

NewDeleteAPIsReqWithDefaults instantiates a new DeleteAPIsReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRealm

`func (o *DeleteAPIsReq) GetRealm() string`

GetRealm returns the Realm field if non-nil, zero value otherwise.

### GetRealmOk

`func (o *DeleteAPIsReq) GetRealmOk() (*string, bool)`

GetRealmOk returns a tuple with the Realm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRealm

`func (o *DeleteAPIsReq) SetRealm(v string)`

SetRealm sets Realm field to given value.

### HasRealm

`func (o *DeleteAPIsReq) HasRealm() bool`

HasRealm returns a boolean if a field has been set.

### GetIds

`func (o *DeleteAPIsReq) GetIds() []string`

GetIds returns the Ids field if non-nil, zero value otherwise.

### GetIdsOk

`func (o *DeleteAPIsReq) GetIdsOk() (*[]string, bool)`

GetIdsOk returns a tuple with the Ids field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIds

`func (o *DeleteAPIsReq) SetIds(v []string)`

SetIds sets Ids field to given value.

### HasIds

`func (o *DeleteAPIsReq) HasIds() bool`

HasIds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


