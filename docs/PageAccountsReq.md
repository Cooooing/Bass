# PageAccountsReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | 账号 ID；未设置时不过滤。 | [optional] 
**Name** | Pointer to **string** | 账号名；未设置时不过滤。 | [optional] 
**Nickname** | Pointer to **string** | 昵称；未设置时不过滤。 | [optional] 
**Email** | Pointer to **string** | 邮箱地址；未设置时不过滤。 | [optional] 
**Phone** | Pointer to **string** | 手机号；未设置时不过滤。 | [optional] 
**Status** | Pointer to **string** | 账号状态；未设置时不过滤。 | [optional] 
**Page** | Pointer to [**PageReq**](PageReq.md) | 分页参数。 | [optional] 

## Methods

### NewPageAccountsReq

`func NewPageAccountsReq() *PageAccountsReq`

NewPageAccountsReq instantiates a new PageAccountsReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageAccountsReqWithDefaults

`func NewPageAccountsReqWithDefaults() *PageAccountsReq`

NewPageAccountsReqWithDefaults instantiates a new PageAccountsReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *PageAccountsReq) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *PageAccountsReq) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *PageAccountsReq) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *PageAccountsReq) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *PageAccountsReq) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *PageAccountsReq) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *PageAccountsReq) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *PageAccountsReq) HasName() bool`

HasName returns a boolean if a field has been set.

### GetNickname

`func (o *PageAccountsReq) GetNickname() string`

GetNickname returns the Nickname field if non-nil, zero value otherwise.

### GetNicknameOk

`func (o *PageAccountsReq) GetNicknameOk() (*string, bool)`

GetNicknameOk returns a tuple with the Nickname field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNickname

`func (o *PageAccountsReq) SetNickname(v string)`

SetNickname sets Nickname field to given value.

### HasNickname

`func (o *PageAccountsReq) HasNickname() bool`

HasNickname returns a boolean if a field has been set.

### GetEmail

`func (o *PageAccountsReq) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *PageAccountsReq) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *PageAccountsReq) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *PageAccountsReq) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetPhone

`func (o *PageAccountsReq) GetPhone() string`

GetPhone returns the Phone field if non-nil, zero value otherwise.

### GetPhoneOk

`func (o *PageAccountsReq) GetPhoneOk() (*string, bool)`

GetPhoneOk returns a tuple with the Phone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhone

`func (o *PageAccountsReq) SetPhone(v string)`

SetPhone sets Phone field to given value.

### HasPhone

`func (o *PageAccountsReq) HasPhone() bool`

HasPhone returns a boolean if a field has been set.

### GetStatus

`func (o *PageAccountsReq) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *PageAccountsReq) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *PageAccountsReq) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *PageAccountsReq) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetPage

`func (o *PageAccountsReq) GetPage() PageReq`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PageAccountsReq) GetPageOk() (*PageReq, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PageAccountsReq) SetPage(v PageReq)`

SetPage sets Page field to given value.

### HasPage

`func (o *PageAccountsReq) HasPage() bool`

HasPage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


