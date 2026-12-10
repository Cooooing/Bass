# CompletePasswordResetReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | Pointer to **string** | 已绑定邮箱 | [optional] 
**Phone** | Pointer to **string** | 已绑定手机号 | [optional] 
**Code** | **string** | 找回验证码 | 
**NewPassword** | **string** | 新密码 | 
**TotpCode** | Pointer to **string** | 已启用 TOTP 时必须提供的验证码 | [optional] 

## Methods

### NewCompletePasswordResetReq

`func NewCompletePasswordResetReq(code string, newPassword string, ) *CompletePasswordResetReq`

NewCompletePasswordResetReq instantiates a new CompletePasswordResetReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCompletePasswordResetReqWithDefaults

`func NewCompletePasswordResetReqWithDefaults() *CompletePasswordResetReq`

NewCompletePasswordResetReqWithDefaults instantiates a new CompletePasswordResetReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *CompletePasswordResetReq) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *CompletePasswordResetReq) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *CompletePasswordResetReq) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *CompletePasswordResetReq) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetPhone

`func (o *CompletePasswordResetReq) GetPhone() string`

GetPhone returns the Phone field if non-nil, zero value otherwise.

### GetPhoneOk

`func (o *CompletePasswordResetReq) GetPhoneOk() (*string, bool)`

GetPhoneOk returns a tuple with the Phone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhone

`func (o *CompletePasswordResetReq) SetPhone(v string)`

SetPhone sets Phone field to given value.

### HasPhone

`func (o *CompletePasswordResetReq) HasPhone() bool`

HasPhone returns a boolean if a field has been set.

### GetCode

`func (o *CompletePasswordResetReq) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *CompletePasswordResetReq) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *CompletePasswordResetReq) SetCode(v string)`

SetCode sets Code field to given value.


### GetNewPassword

`func (o *CompletePasswordResetReq) GetNewPassword() string`

GetNewPassword returns the NewPassword field if non-nil, zero value otherwise.

### GetNewPasswordOk

`func (o *CompletePasswordResetReq) GetNewPasswordOk() (*string, bool)`

GetNewPasswordOk returns a tuple with the NewPassword field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewPassword

`func (o *CompletePasswordResetReq) SetNewPassword(v string)`

SetNewPassword sets NewPassword field to given value.


### GetTotpCode

`func (o *CompletePasswordResetReq) GetTotpCode() string`

GetTotpCode returns the TotpCode field if non-nil, zero value otherwise.

### GetTotpCodeOk

`func (o *CompletePasswordResetReq) GetTotpCodeOk() (*string, bool)`

GetTotpCodeOk returns a tuple with the TotpCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotpCode

`func (o *CompletePasswordResetReq) SetTotpCode(v string)`

SetTotpCode sets TotpCode field to given value.

### HasTotpCode

`func (o *CompletePasswordResetReq) HasTotpCode() bool`

HasTotpCode returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


