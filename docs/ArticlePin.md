# ArticlePin

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IsPinned** | Pointer to **bool** | 是否处于有效置顶状态。 | [optional] 
**Rank** | Pointer to **int32** | 统一排序值。 | [optional] 
**PinnedAt** | Pointer to **time.Time** | 置顶开始时间。 | [optional] 
**Duration** | Pointer to **string** | 个人置顶时长。 | [optional] 

## Methods

### NewArticlePin

`func NewArticlePin() *ArticlePin`

NewArticlePin instantiates a new ArticlePin object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewArticlePinWithDefaults

`func NewArticlePinWithDefaults() *ArticlePin`

NewArticlePinWithDefaults instantiates a new ArticlePin object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIsPinned

`func (o *ArticlePin) GetIsPinned() bool`

GetIsPinned returns the IsPinned field if non-nil, zero value otherwise.

### GetIsPinnedOk

`func (o *ArticlePin) GetIsPinnedOk() (*bool, bool)`

GetIsPinnedOk returns a tuple with the IsPinned field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPinned

`func (o *ArticlePin) SetIsPinned(v bool)`

SetIsPinned sets IsPinned field to given value.

### HasIsPinned

`func (o *ArticlePin) HasIsPinned() bool`

HasIsPinned returns a boolean if a field has been set.

### GetRank

`func (o *ArticlePin) GetRank() int32`

GetRank returns the Rank field if non-nil, zero value otherwise.

### GetRankOk

`func (o *ArticlePin) GetRankOk() (*int32, bool)`

GetRankOk returns a tuple with the Rank field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRank

`func (o *ArticlePin) SetRank(v int32)`

SetRank sets Rank field to given value.

### HasRank

`func (o *ArticlePin) HasRank() bool`

HasRank returns a boolean if a field has been set.

### GetPinnedAt

`func (o *ArticlePin) GetPinnedAt() time.Time`

GetPinnedAt returns the PinnedAt field if non-nil, zero value otherwise.

### GetPinnedAtOk

`func (o *ArticlePin) GetPinnedAtOk() (*time.Time, bool)`

GetPinnedAtOk returns a tuple with the PinnedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPinnedAt

`func (o *ArticlePin) SetPinnedAt(v time.Time)`

SetPinnedAt sets PinnedAt field to given value.

### HasPinnedAt

`func (o *ArticlePin) HasPinnedAt() bool`

HasPinnedAt returns a boolean if a field has been set.

### GetDuration

`func (o *ArticlePin) GetDuration() string`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *ArticlePin) GetDurationOk() (*string, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *ArticlePin) SetDuration(v string)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *ArticlePin) HasDuration() bool`

HasDuration returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


