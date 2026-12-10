# PagePermissionsReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Page** | Pointer to [**PageReq**](PageReq.md) | 分页参数。 | [optional] 
**Realm** | Pointer to **string** | 登录域。 | [optional] 
**Route** | Pointer to **string** | 路由模糊查询文本；按忽略大小写的包含关系匹配，命中子节点时保留其祖先。 | [optional] 
**Type** | Pointer to **string** | 节点类型；未设置时不过滤。 | [optional] 
**Enabled** | Pointer to **bool** | 是否启用；未设置时不过滤。 | [optional] 

## Methods

### NewPagePermissionsReq

`func NewPagePermissionsReq() *PagePermissionsReq`

NewPagePermissionsReq instantiates a new PagePermissionsReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagePermissionsReqWithDefaults

`func NewPagePermissionsReqWithDefaults() *PagePermissionsReq`

NewPagePermissionsReqWithDefaults instantiates a new PagePermissionsReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPage

`func (o *PagePermissionsReq) GetPage() PageReq`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PagePermissionsReq) GetPageOk() (*PageReq, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PagePermissionsReq) SetPage(v PageReq)`

SetPage sets Page field to given value.

### HasPage

`func (o *PagePermissionsReq) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetRealm

`func (o *PagePermissionsReq) GetRealm() string`

GetRealm returns the Realm field if non-nil, zero value otherwise.

### GetRealmOk

`func (o *PagePermissionsReq) GetRealmOk() (*string, bool)`

GetRealmOk returns a tuple with the Realm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRealm

`func (o *PagePermissionsReq) SetRealm(v string)`

SetRealm sets Realm field to given value.

### HasRealm

`func (o *PagePermissionsReq) HasRealm() bool`

HasRealm returns a boolean if a field has been set.

### GetRoute

`func (o *PagePermissionsReq) GetRoute() string`

GetRoute returns the Route field if non-nil, zero value otherwise.

### GetRouteOk

`func (o *PagePermissionsReq) GetRouteOk() (*string, bool)`

GetRouteOk returns a tuple with the Route field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoute

`func (o *PagePermissionsReq) SetRoute(v string)`

SetRoute sets Route field to given value.

### HasRoute

`func (o *PagePermissionsReq) HasRoute() bool`

HasRoute returns a boolean if a field has been set.

### GetType

`func (o *PagePermissionsReq) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *PagePermissionsReq) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *PagePermissionsReq) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *PagePermissionsReq) HasType() bool`

HasType returns a boolean if a field has been set.

### GetEnabled

`func (o *PagePermissionsReq) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *PagePermissionsReq) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *PagePermissionsReq) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *PagePermissionsReq) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


