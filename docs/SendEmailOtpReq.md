# SendEmailOtpReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | **string** | 邮箱地址 | 
**Purpose** | **string** | 验证码用途。 | 

## Methods

### NewSendEmailOtpReq

`func NewSendEmailOtpReq(email string, purpose string, ) *SendEmailOtpReq`

NewSendEmailOtpReq instantiates a new SendEmailOtpReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSendEmailOtpReqWithDefaults

`func NewSendEmailOtpReqWithDefaults() *SendEmailOtpReq`

NewSendEmailOtpReqWithDefaults instantiates a new SendEmailOtpReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *SendEmailOtpReq) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *SendEmailOtpReq) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *SendEmailOtpReq) SetEmail(v string)`

SetEmail sets Email field to given value.


### GetPurpose

`func (o *SendEmailOtpReq) GetPurpose() string`

GetPurpose returns the Purpose field if non-nil, zero value otherwise.

### GetPurposeOk

`func (o *SendEmailOtpReq) GetPurposeOk() (*string, bool)`

GetPurposeOk returns a tuple with the Purpose field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPurpose

`func (o *SendEmailOtpReq) SetPurpose(v string)`

SetPurpose sets Purpose field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


