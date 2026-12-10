# ArticleBusinessConfiguration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ThankPoints** | Pointer to **string** | 感谢文章时转赠的积分数量。 | [optional] 
**RewardSetupPoints** | Pointer to **string** | 发布含打赏区文章时扣除的积分数量。 | [optional] 
**PinPoints** | Pointer to **string** | 个人文章置顶的单个计费单位积分价格。 | [optional] 
**PinDuration** | Pointer to **string** | 个人文章置顶的单个计费单位时长。 | [optional] 
**AuthorPinDefaultRank** | Pointer to **int32** | 个人置顶默认排序值。 | [optional] 
**PinTotalLimit** | Pointer to **int32** | 全站有效置顶上限，非正数表示不限制。 | [optional] 
**PinDomainLimit** | Pointer to **int32** | 单个领域有效置顶上限，非正数表示不限制。 | [optional] 
**PinTagLimit** | Pointer to **int32** | 单个标签有效置顶上限，非正数表示不限制。 | [optional] 
**AuthorPinLimit** | Pointer to **int32** | 单个作者有效个人置顶上限，非正数表示不限制。 | [optional] 
**PinMaxDuration** | Pointer to **string** | 单次个人置顶允许的最大时长，非正数表示不限制。 | [optional] 

## Methods

### NewArticleBusinessConfiguration

`func NewArticleBusinessConfiguration() *ArticleBusinessConfiguration`

NewArticleBusinessConfiguration instantiates a new ArticleBusinessConfiguration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewArticleBusinessConfigurationWithDefaults

`func NewArticleBusinessConfigurationWithDefaults() *ArticleBusinessConfiguration`

NewArticleBusinessConfigurationWithDefaults instantiates a new ArticleBusinessConfiguration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetThankPoints

`func (o *ArticleBusinessConfiguration) GetThankPoints() string`

GetThankPoints returns the ThankPoints field if non-nil, zero value otherwise.

### GetThankPointsOk

`func (o *ArticleBusinessConfiguration) GetThankPointsOk() (*string, bool)`

GetThankPointsOk returns a tuple with the ThankPoints field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThankPoints

`func (o *ArticleBusinessConfiguration) SetThankPoints(v string)`

SetThankPoints sets ThankPoints field to given value.

### HasThankPoints

`func (o *ArticleBusinessConfiguration) HasThankPoints() bool`

HasThankPoints returns a boolean if a field has been set.

### GetRewardSetupPoints

`func (o *ArticleBusinessConfiguration) GetRewardSetupPoints() string`

GetRewardSetupPoints returns the RewardSetupPoints field if non-nil, zero value otherwise.

### GetRewardSetupPointsOk

`func (o *ArticleBusinessConfiguration) GetRewardSetupPointsOk() (*string, bool)`

GetRewardSetupPointsOk returns a tuple with the RewardSetupPoints field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRewardSetupPoints

`func (o *ArticleBusinessConfiguration) SetRewardSetupPoints(v string)`

SetRewardSetupPoints sets RewardSetupPoints field to given value.

### HasRewardSetupPoints

`func (o *ArticleBusinessConfiguration) HasRewardSetupPoints() bool`

HasRewardSetupPoints returns a boolean if a field has been set.

### GetPinPoints

`func (o *ArticleBusinessConfiguration) GetPinPoints() string`

GetPinPoints returns the PinPoints field if non-nil, zero value otherwise.

### GetPinPointsOk

`func (o *ArticleBusinessConfiguration) GetPinPointsOk() (*string, bool)`

GetPinPointsOk returns a tuple with the PinPoints field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPinPoints

`func (o *ArticleBusinessConfiguration) SetPinPoints(v string)`

SetPinPoints sets PinPoints field to given value.

### HasPinPoints

`func (o *ArticleBusinessConfiguration) HasPinPoints() bool`

HasPinPoints returns a boolean if a field has been set.

### GetPinDuration

`func (o *ArticleBusinessConfiguration) GetPinDuration() string`

GetPinDuration returns the PinDuration field if non-nil, zero value otherwise.

### GetPinDurationOk

`func (o *ArticleBusinessConfiguration) GetPinDurationOk() (*string, bool)`

GetPinDurationOk returns a tuple with the PinDuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPinDuration

`func (o *ArticleBusinessConfiguration) SetPinDuration(v string)`

SetPinDuration sets PinDuration field to given value.

### HasPinDuration

`func (o *ArticleBusinessConfiguration) HasPinDuration() bool`

HasPinDuration returns a boolean if a field has been set.

### GetAuthorPinDefaultRank

`func (o *ArticleBusinessConfiguration) GetAuthorPinDefaultRank() int32`

GetAuthorPinDefaultRank returns the AuthorPinDefaultRank field if non-nil, zero value otherwise.

### GetAuthorPinDefaultRankOk

`func (o *ArticleBusinessConfiguration) GetAuthorPinDefaultRankOk() (*int32, bool)`

GetAuthorPinDefaultRankOk returns a tuple with the AuthorPinDefaultRank field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorPinDefaultRank

`func (o *ArticleBusinessConfiguration) SetAuthorPinDefaultRank(v int32)`

SetAuthorPinDefaultRank sets AuthorPinDefaultRank field to given value.

### HasAuthorPinDefaultRank

`func (o *ArticleBusinessConfiguration) HasAuthorPinDefaultRank() bool`

HasAuthorPinDefaultRank returns a boolean if a field has been set.

### GetPinTotalLimit

`func (o *ArticleBusinessConfiguration) GetPinTotalLimit() int32`

GetPinTotalLimit returns the PinTotalLimit field if non-nil, zero value otherwise.

### GetPinTotalLimitOk

`func (o *ArticleBusinessConfiguration) GetPinTotalLimitOk() (*int32, bool)`

GetPinTotalLimitOk returns a tuple with the PinTotalLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPinTotalLimit

`func (o *ArticleBusinessConfiguration) SetPinTotalLimit(v int32)`

SetPinTotalLimit sets PinTotalLimit field to given value.

### HasPinTotalLimit

`func (o *ArticleBusinessConfiguration) HasPinTotalLimit() bool`

HasPinTotalLimit returns a boolean if a field has been set.

### GetPinDomainLimit

`func (o *ArticleBusinessConfiguration) GetPinDomainLimit() int32`

GetPinDomainLimit returns the PinDomainLimit field if non-nil, zero value otherwise.

### GetPinDomainLimitOk

`func (o *ArticleBusinessConfiguration) GetPinDomainLimitOk() (*int32, bool)`

GetPinDomainLimitOk returns a tuple with the PinDomainLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPinDomainLimit

`func (o *ArticleBusinessConfiguration) SetPinDomainLimit(v int32)`

SetPinDomainLimit sets PinDomainLimit field to given value.

### HasPinDomainLimit

`func (o *ArticleBusinessConfiguration) HasPinDomainLimit() bool`

HasPinDomainLimit returns a boolean if a field has been set.

### GetPinTagLimit

`func (o *ArticleBusinessConfiguration) GetPinTagLimit() int32`

GetPinTagLimit returns the PinTagLimit field if non-nil, zero value otherwise.

### GetPinTagLimitOk

`func (o *ArticleBusinessConfiguration) GetPinTagLimitOk() (*int32, bool)`

GetPinTagLimitOk returns a tuple with the PinTagLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPinTagLimit

`func (o *ArticleBusinessConfiguration) SetPinTagLimit(v int32)`

SetPinTagLimit sets PinTagLimit field to given value.

### HasPinTagLimit

`func (o *ArticleBusinessConfiguration) HasPinTagLimit() bool`

HasPinTagLimit returns a boolean if a field has been set.

### GetAuthorPinLimit

`func (o *ArticleBusinessConfiguration) GetAuthorPinLimit() int32`

GetAuthorPinLimit returns the AuthorPinLimit field if non-nil, zero value otherwise.

### GetAuthorPinLimitOk

`func (o *ArticleBusinessConfiguration) GetAuthorPinLimitOk() (*int32, bool)`

GetAuthorPinLimitOk returns a tuple with the AuthorPinLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorPinLimit

`func (o *ArticleBusinessConfiguration) SetAuthorPinLimit(v int32)`

SetAuthorPinLimit sets AuthorPinLimit field to given value.

### HasAuthorPinLimit

`func (o *ArticleBusinessConfiguration) HasAuthorPinLimit() bool`

HasAuthorPinLimit returns a boolean if a field has been set.

### GetPinMaxDuration

`func (o *ArticleBusinessConfiguration) GetPinMaxDuration() string`

GetPinMaxDuration returns the PinMaxDuration field if non-nil, zero value otherwise.

### GetPinMaxDurationOk

`func (o *ArticleBusinessConfiguration) GetPinMaxDurationOk() (*string, bool)`

GetPinMaxDurationOk returns a tuple with the PinMaxDuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPinMaxDuration

`func (o *ArticleBusinessConfiguration) SetPinMaxDuration(v string)`

SetPinMaxDuration sets PinMaxDuration field to given value.

### HasPinMaxDuration

`func (o *ArticleBusinessConfiguration) HasPinMaxDuration() bool`

HasPinMaxDuration returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


