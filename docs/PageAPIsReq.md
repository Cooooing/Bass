# PageAPIsReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Page** | Pointer to [**PageReq**](PageReq.md) | 分页参数。 | [optional] 
**Realm** | Pointer to **string** | 登录域。 | [optional] 
**Name** | Pointer to **string** | API 名称；未设置时不过滤。 | [optional] 
**OperationCode** | Pointer to **string** | operation 编码；未设置时不过滤。 | [optional] 
**AuthorizationRequired** | Pointer to **bool** | 是否需要角色权限；未设置时不过滤。 | [optional] 
**Active** | Pointer to **bool** | 是否启用；未设置时不过滤。 | [optional] 

## Methods

### NewPageAPIsReq

`func NewPageAPIsReq() *PageAPIsReq`

NewPageAPIsReq instantiates a new PageAPIsReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageAPIsReqWithDefaults

`func NewPageAPIsReqWithDefaults() *PageAPIsReq`

NewPageAPIsReqWithDefaults instantiates a new PageAPIsReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPage

`func (o *PageAPIsReq) GetPage() PageReq`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PageAPIsReq) GetPageOk() (*PageReq, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PageAPIsReq) SetPage(v PageReq)`

SetPage sets Page field to given value.

### HasPage

`func (o *PageAPIsReq) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetRealm

`func (o *PageAPIsReq) GetRealm() string`

GetRealm returns the Realm field if non-nil, zero value otherwise.

### GetRealmOk

`func (o *PageAPIsReq) GetRealmOk() (*string, bool)`

GetRealmOk returns a tuple with the Realm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRealm

`func (o *PageAPIsReq) SetRealm(v string)`

SetRealm sets Realm field to given value.

### HasRealm

`func (o *PageAPIsReq) HasRealm() bool`

HasRealm returns a boolean if a field has been set.

### GetName

`func (o *PageAPIsReq) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *PageAPIsReq) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *PageAPIsReq) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *PageAPIsReq) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOperationCode

`func (o *PageAPIsReq) GetOperationCode() string`

GetOperationCode returns the OperationCode field if non-nil, zero value otherwise.

### GetOperationCodeOk

`func (o *PageAPIsReq) GetOperationCodeOk() (*string, bool)`

GetOperationCodeOk returns a tuple with the OperationCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperationCode

`func (o *PageAPIsReq) SetOperationCode(v string)`

SetOperationCode sets OperationCode field to given value.

### HasOperationCode

`func (o *PageAPIsReq) HasOperationCode() bool`

HasOperationCode returns a boolean if a field has been set.

### GetAuthorizationRequired

`func (o *PageAPIsReq) GetAuthorizationRequired() bool`

GetAuthorizationRequired returns the AuthorizationRequired field if non-nil, zero value otherwise.

### GetAuthorizationRequiredOk

`func (o *PageAPIsReq) GetAuthorizationRequiredOk() (*bool, bool)`

GetAuthorizationRequiredOk returns a tuple with the AuthorizationRequired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizationRequired

`func (o *PageAPIsReq) SetAuthorizationRequired(v bool)`

SetAuthorizationRequired sets AuthorizationRequired field to given value.

### HasAuthorizationRequired

`func (o *PageAPIsReq) HasAuthorizationRequired() bool`

HasAuthorizationRequired returns a boolean if a field has been set.

### GetActive

`func (o *PageAPIsReq) GetActive() bool`

GetActive returns the Active field if non-nil, zero value otherwise.

### GetActiveOk

`func (o *PageAPIsReq) GetActiveOk() (*bool, bool)`

GetActiveOk returns a tuple with the Active field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActive

`func (o *PageAPIsReq) SetActive(v bool)`

SetActive sets Active field to given value.

### HasActive

`func (o *PageAPIsReq) HasActive() bool`

HasActive returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


