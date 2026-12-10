# CompleteProfileImageUploadAccountResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Profile** | Pointer to [**AccountProfile**](AccountProfile.md) | 用户资料。 | [optional] 
**ImageUrl** | Pointer to **string** | image_url。 | [optional] 

## Methods

### NewCompleteProfileImageUploadAccountResp

`func NewCompleteProfileImageUploadAccountResp() *CompleteProfileImageUploadAccountResp`

NewCompleteProfileImageUploadAccountResp instantiates a new CompleteProfileImageUploadAccountResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCompleteProfileImageUploadAccountRespWithDefaults

`func NewCompleteProfileImageUploadAccountRespWithDefaults() *CompleteProfileImageUploadAccountResp`

NewCompleteProfileImageUploadAccountRespWithDefaults instantiates a new CompleteProfileImageUploadAccountResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProfile

`func (o *CompleteProfileImageUploadAccountResp) GetProfile() AccountProfile`

GetProfile returns the Profile field if non-nil, zero value otherwise.

### GetProfileOk

`func (o *CompleteProfileImageUploadAccountResp) GetProfileOk() (*AccountProfile, bool)`

GetProfileOk returns a tuple with the Profile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfile

`func (o *CompleteProfileImageUploadAccountResp) SetProfile(v AccountProfile)`

SetProfile sets Profile field to given value.

### HasProfile

`func (o *CompleteProfileImageUploadAccountResp) HasProfile() bool`

HasProfile returns a boolean if a field has been set.

### GetImageUrl

`func (o *CompleteProfileImageUploadAccountResp) GetImageUrl() string`

GetImageUrl returns the ImageUrl field if non-nil, zero value otherwise.

### GetImageUrlOk

`func (o *CompleteProfileImageUploadAccountResp) GetImageUrlOk() (*string, bool)`

GetImageUrlOk returns a tuple with the ImageUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImageUrl

`func (o *CompleteProfileImageUploadAccountResp) SetImageUrl(v string)`

SetImageUrl sets ImageUrl field to given value.

### HasImageUrl

`func (o *CompleteProfileImageUploadAccountResp) HasImageUrl() bool`

HasImageUrl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


