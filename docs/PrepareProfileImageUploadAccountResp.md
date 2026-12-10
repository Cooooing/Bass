# PrepareProfileImageUploadAccountResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AssetId** | Pointer to **string** | 已存在时直接返回 | [optional] 
**UploadUrl** | Pointer to **string** | 新资源的 MinIO multipart POST 地址 | [optional] 
**FormFields** | Pointer to **map[string]string** | form_fields。 | [optional] 

## Methods

### NewPrepareProfileImageUploadAccountResp

`func NewPrepareProfileImageUploadAccountResp() *PrepareProfileImageUploadAccountResp`

NewPrepareProfileImageUploadAccountResp instantiates a new PrepareProfileImageUploadAccountResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPrepareProfileImageUploadAccountRespWithDefaults

`func NewPrepareProfileImageUploadAccountRespWithDefaults() *PrepareProfileImageUploadAccountResp`

NewPrepareProfileImageUploadAccountRespWithDefaults instantiates a new PrepareProfileImageUploadAccountResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssetId

`func (o *PrepareProfileImageUploadAccountResp) GetAssetId() string`

GetAssetId returns the AssetId field if non-nil, zero value otherwise.

### GetAssetIdOk

`func (o *PrepareProfileImageUploadAccountResp) GetAssetIdOk() (*string, bool)`

GetAssetIdOk returns a tuple with the AssetId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssetId

`func (o *PrepareProfileImageUploadAccountResp) SetAssetId(v string)`

SetAssetId sets AssetId field to given value.

### HasAssetId

`func (o *PrepareProfileImageUploadAccountResp) HasAssetId() bool`

HasAssetId returns a boolean if a field has been set.

### GetUploadUrl

`func (o *PrepareProfileImageUploadAccountResp) GetUploadUrl() string`

GetUploadUrl returns the UploadUrl field if non-nil, zero value otherwise.

### GetUploadUrlOk

`func (o *PrepareProfileImageUploadAccountResp) GetUploadUrlOk() (*string, bool)`

GetUploadUrlOk returns a tuple with the UploadUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUploadUrl

`func (o *PrepareProfileImageUploadAccountResp) SetUploadUrl(v string)`

SetUploadUrl sets UploadUrl field to given value.

### HasUploadUrl

`func (o *PrepareProfileImageUploadAccountResp) HasUploadUrl() bool`

HasUploadUrl returns a boolean if a field has been set.

### GetFormFields

`func (o *PrepareProfileImageUploadAccountResp) GetFormFields() map[string]string`

GetFormFields returns the FormFields field if non-nil, zero value otherwise.

### GetFormFieldsOk

`func (o *PrepareProfileImageUploadAccountResp) GetFormFieldsOk() (*map[string]string, bool)`

GetFormFieldsOk returns a tuple with the FormFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormFields

`func (o *PrepareProfileImageUploadAccountResp) SetFormFields(v map[string]string)`

SetFormFields sets FormFields field to given value.

### HasFormFields

`func (o *PrepareProfileImageUploadAccountResp) HasFormFields() bool`

HasFormFields returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


