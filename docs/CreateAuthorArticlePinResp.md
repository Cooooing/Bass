# CreateAuthorArticlePinResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Pin** | Pointer to [**ArticlePin**](ArticlePin.md) | 确认后的当前置顶状态。 | [optional] 
**PointsCost** | Pointer to **string** | 本次确认的积分成本。 | [optional] 

## Methods

### NewCreateAuthorArticlePinResp

`func NewCreateAuthorArticlePinResp() *CreateAuthorArticlePinResp`

NewCreateAuthorArticlePinResp instantiates a new CreateAuthorArticlePinResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateAuthorArticlePinRespWithDefaults

`func NewCreateAuthorArticlePinRespWithDefaults() *CreateAuthorArticlePinResp`

NewCreateAuthorArticlePinRespWithDefaults instantiates a new CreateAuthorArticlePinResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPin

`func (o *CreateAuthorArticlePinResp) GetPin() ArticlePin`

GetPin returns the Pin field if non-nil, zero value otherwise.

### GetPinOk

`func (o *CreateAuthorArticlePinResp) GetPinOk() (*ArticlePin, bool)`

GetPinOk returns a tuple with the Pin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPin

`func (o *CreateAuthorArticlePinResp) SetPin(v ArticlePin)`

SetPin sets Pin field to given value.

### HasPin

`func (o *CreateAuthorArticlePinResp) HasPin() bool`

HasPin returns a boolean if a field has been set.

### GetPointsCost

`func (o *CreateAuthorArticlePinResp) GetPointsCost() string`

GetPointsCost returns the PointsCost field if non-nil, zero value otherwise.

### GetPointsCostOk

`func (o *CreateAuthorArticlePinResp) GetPointsCostOk() (*string, bool)`

GetPointsCostOk returns a tuple with the PointsCost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPointsCost

`func (o *CreateAuthorArticlePinResp) SetPointsCost(v string)`

SetPointsCost sets PointsCost field to given value.

### HasPointsCost

`func (o *CreateAuthorArticlePinResp) HasPointsCost() bool`

HasPointsCost returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


