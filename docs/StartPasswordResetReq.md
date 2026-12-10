# StartPasswordResetReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | Pointer to **string** | 已绑定邮箱 | [optional] 
**Phone** | Pointer to **string** | 已绑定手机号 | [optional] 

## Methods

### NewStartPasswordResetReq

`func NewStartPasswordResetReq() *StartPasswordResetReq`

NewStartPasswordResetReq instantiates a new StartPasswordResetReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStartPasswordResetReqWithDefaults

`func NewStartPasswordResetReqWithDefaults() *StartPasswordResetReq`

NewStartPasswordResetReqWithDefaults instantiates a new StartPasswordResetReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *StartPasswordResetReq) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *StartPasswordResetReq) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *StartPasswordResetReq) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *StartPasswordResetReq) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetPhone

`func (o *StartPasswordResetReq) GetPhone() string`

GetPhone returns the Phone field if non-nil, zero value otherwise.

### GetPhoneOk

`func (o *StartPasswordResetReq) GetPhoneOk() (*string, bool)`

GetPhoneOk returns a tuple with the Phone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhone

`func (o *StartPasswordResetReq) SetPhone(v string)`

SetPhone sets Phone field to given value.

### HasPhone

`func (o *StartPasswordResetReq) HasPhone() bool`

HasPhone returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


