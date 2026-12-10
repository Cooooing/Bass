# PageRolesReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Page** | Pointer to [**PageReq**](PageReq.md) | 分页参数。 | [optional] 
**Realm** | Pointer to **string** | 登录域。 | [optional] 
**Name** | Pointer to **string** | 角色名称；未设置时不过滤。 | [optional] 
**Enabled** | Pointer to **bool** | 是否启用；未设置时不过滤。 | [optional] 

## Methods

### NewPageRolesReq

`func NewPageRolesReq() *PageRolesReq`

NewPageRolesReq instantiates a new PageRolesReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageRolesReqWithDefaults

`func NewPageRolesReqWithDefaults() *PageRolesReq`

NewPageRolesReqWithDefaults instantiates a new PageRolesReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPage

`func (o *PageRolesReq) GetPage() PageReq`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PageRolesReq) GetPageOk() (*PageReq, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PageRolesReq) SetPage(v PageReq)`

SetPage sets Page field to given value.

### HasPage

`func (o *PageRolesReq) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetRealm

`func (o *PageRolesReq) GetRealm() string`

GetRealm returns the Realm field if non-nil, zero value otherwise.

### GetRealmOk

`func (o *PageRolesReq) GetRealmOk() (*string, bool)`

GetRealmOk returns a tuple with the Realm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRealm

`func (o *PageRolesReq) SetRealm(v string)`

SetRealm sets Realm field to given value.

### HasRealm

`func (o *PageRolesReq) HasRealm() bool`

HasRealm returns a boolean if a field has been set.

### GetName

`func (o *PageRolesReq) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *PageRolesReq) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *PageRolesReq) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *PageRolesReq) HasName() bool`

HasName returns a boolean if a field has been set.

### GetEnabled

`func (o *PageRolesReq) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *PageRolesReq) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *PageRolesReq) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *PageRolesReq) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


