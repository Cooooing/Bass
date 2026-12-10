# PageAccountRolesReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UserId** | Pointer to **string** | 账号 ID。 | [optional] 
**Realm** | Pointer to **string** | 登录域。 | [optional] 
**Page** | Pointer to [**PageReq**](PageReq.md) | 分页参数。 | [optional] 

## Methods

### NewPageAccountRolesReq

`func NewPageAccountRolesReq() *PageAccountRolesReq`

NewPageAccountRolesReq instantiates a new PageAccountRolesReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageAccountRolesReqWithDefaults

`func NewPageAccountRolesReqWithDefaults() *PageAccountRolesReq`

NewPageAccountRolesReqWithDefaults instantiates a new PageAccountRolesReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUserId

`func (o *PageAccountRolesReq) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *PageAccountRolesReq) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *PageAccountRolesReq) SetUserId(v string)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *PageAccountRolesReq) HasUserId() bool`

HasUserId returns a boolean if a field has been set.

### GetRealm

`func (o *PageAccountRolesReq) GetRealm() string`

GetRealm returns the Realm field if non-nil, zero value otherwise.

### GetRealmOk

`func (o *PageAccountRolesReq) GetRealmOk() (*string, bool)`

GetRealmOk returns a tuple with the Realm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRealm

`func (o *PageAccountRolesReq) SetRealm(v string)`

SetRealm sets Realm field to given value.

### HasRealm

`func (o *PageAccountRolesReq) HasRealm() bool`

HasRealm returns a boolean if a field has been set.

### GetPage

`func (o *PageAccountRolesReq) GetPage() PageReq`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PageAccountRolesReq) GetPageOk() (*PageReq, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PageAccountRolesReq) SetPage(v PageReq)`

SetPage sets Page field to given value.

### HasPage

`func (o *PageAccountRolesReq) HasPage() bool`

HasPage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


