# Api

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | API ID。 | [optional] 
**Realm** | Pointer to **string** | 登录域。 | [optional] 
**OperationCode** | Pointer to **string** | 稳定 operation 编码。 | [optional] 
**Name** | Pointer to **string** | API 名称。 | [optional] 
**AuthorizationRequired** | Pointer to **bool** | 是否需要角色权限授权。 | [optional] 
**Active** | Pointer to **bool** | 是否启用。 | [optional] 

## Methods

### NewApi

`func NewApi() *Api`

NewApi instantiates a new Api object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiWithDefaults

`func NewApiWithDefaults() *Api`

NewApiWithDefaults instantiates a new Api object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Api) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Api) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Api) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Api) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRealm

`func (o *Api) GetRealm() string`

GetRealm returns the Realm field if non-nil, zero value otherwise.

### GetRealmOk

`func (o *Api) GetRealmOk() (*string, bool)`

GetRealmOk returns a tuple with the Realm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRealm

`func (o *Api) SetRealm(v string)`

SetRealm sets Realm field to given value.

### HasRealm

`func (o *Api) HasRealm() bool`

HasRealm returns a boolean if a field has been set.

### GetOperationCode

`func (o *Api) GetOperationCode() string`

GetOperationCode returns the OperationCode field if non-nil, zero value otherwise.

### GetOperationCodeOk

`func (o *Api) GetOperationCodeOk() (*string, bool)`

GetOperationCodeOk returns a tuple with the OperationCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperationCode

`func (o *Api) SetOperationCode(v string)`

SetOperationCode sets OperationCode field to given value.

### HasOperationCode

`func (o *Api) HasOperationCode() bool`

HasOperationCode returns a boolean if a field has been set.

### GetName

`func (o *Api) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Api) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Api) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *Api) HasName() bool`

HasName returns a boolean if a field has been set.

### GetAuthorizationRequired

`func (o *Api) GetAuthorizationRequired() bool`

GetAuthorizationRequired returns the AuthorizationRequired field if non-nil, zero value otherwise.

### GetAuthorizationRequiredOk

`func (o *Api) GetAuthorizationRequiredOk() (*bool, bool)`

GetAuthorizationRequiredOk returns a tuple with the AuthorizationRequired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizationRequired

`func (o *Api) SetAuthorizationRequired(v bool)`

SetAuthorizationRequired sets AuthorizationRequired field to given value.

### HasAuthorizationRequired

`func (o *Api) HasAuthorizationRequired() bool`

HasAuthorizationRequired returns a boolean if a field has been set.

### GetActive

`func (o *Api) GetActive() bool`

GetActive returns the Active field if non-nil, zero value otherwise.

### GetActiveOk

`func (o *Api) GetActiveOk() (*bool, bool)`

GetActiveOk returns a tuple with the Active field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActive

`func (o *Api) SetActive(v bool)`

SetActive sets Active field to given value.

### HasActive

`func (o *Api) HasActive() bool`

HasActive returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


