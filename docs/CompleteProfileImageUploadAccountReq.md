# CompleteProfileImageUploadAccountReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Purpose** | **string** | purpose。 | 
**Hash** | **string** | 文件 SHA-256；回调尚未入库时返回可重试错误 | 

## Methods

### NewCompleteProfileImageUploadAccountReq

`func NewCompleteProfileImageUploadAccountReq(purpose string, hash string, ) *CompleteProfileImageUploadAccountReq`

NewCompleteProfileImageUploadAccountReq instantiates a new CompleteProfileImageUploadAccountReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCompleteProfileImageUploadAccountReqWithDefaults

`func NewCompleteProfileImageUploadAccountReqWithDefaults() *CompleteProfileImageUploadAccountReq`

NewCompleteProfileImageUploadAccountReqWithDefaults instantiates a new CompleteProfileImageUploadAccountReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPurpose

`func (o *CompleteProfileImageUploadAccountReq) GetPurpose() string`

GetPurpose returns the Purpose field if non-nil, zero value otherwise.

### GetPurposeOk

`func (o *CompleteProfileImageUploadAccountReq) GetPurposeOk() (*string, bool)`

GetPurposeOk returns a tuple with the Purpose field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPurpose

`func (o *CompleteProfileImageUploadAccountReq) SetPurpose(v string)`

SetPurpose sets Purpose field to given value.


### GetHash

`func (o *CompleteProfileImageUploadAccountReq) GetHash() string`

GetHash returns the Hash field if non-nil, zero value otherwise.

### GetHashOk

`func (o *CompleteProfileImageUploadAccountReq) GetHashOk() (*string, bool)`

GetHashOk returns a tuple with the Hash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHash

`func (o *CompleteProfileImageUploadAccountReq) SetHash(v string)`

SetHash sets Hash field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


