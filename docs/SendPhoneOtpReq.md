# SendPhoneOtpReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Phone** | **string** | 手机号 | 
**Purpose** | **string** | 验证码用途。 | 

## Methods

### NewSendPhoneOtpReq

`func NewSendPhoneOtpReq(phone string, purpose string, ) *SendPhoneOtpReq`

NewSendPhoneOtpReq instantiates a new SendPhoneOtpReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSendPhoneOtpReqWithDefaults

`func NewSendPhoneOtpReqWithDefaults() *SendPhoneOtpReq`

NewSendPhoneOtpReqWithDefaults instantiates a new SendPhoneOtpReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPhone

`func (o *SendPhoneOtpReq) GetPhone() string`

GetPhone returns the Phone field if non-nil, zero value otherwise.

### GetPhoneOk

`func (o *SendPhoneOtpReq) GetPhoneOk() (*string, bool)`

GetPhoneOk returns a tuple with the Phone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhone

`func (o *SendPhoneOtpReq) SetPhone(v string)`

SetPhone sets Phone field to given value.


### GetPurpose

`func (o *SendPhoneOtpReq) GetPurpose() string`

GetPurpose returns the Purpose field if non-nil, zero value otherwise.

### GetPurposeOk

`func (o *SendPhoneOtpReq) GetPurposeOk() (*string, bool)`

GetPurposeOk returns a tuple with the Purpose field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPurpose

`func (o *SendPhoneOtpReq) SetPurpose(v string)`

SetPurpose sets Purpose field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


