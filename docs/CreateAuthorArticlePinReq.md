# CreateAuthorArticlePinReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ArticleId** | **string** | 必填，文章 ID。 | 
**Duration** | **string** | 必填，正整数分钟的置顶时长。 | 

## Methods

### NewCreateAuthorArticlePinReq

`func NewCreateAuthorArticlePinReq(articleId string, duration string, ) *CreateAuthorArticlePinReq`

NewCreateAuthorArticlePinReq instantiates a new CreateAuthorArticlePinReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateAuthorArticlePinReqWithDefaults

`func NewCreateAuthorArticlePinReqWithDefaults() *CreateAuthorArticlePinReq`

NewCreateAuthorArticlePinReqWithDefaults instantiates a new CreateAuthorArticlePinReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetArticleId

`func (o *CreateAuthorArticlePinReq) GetArticleId() string`

GetArticleId returns the ArticleId field if non-nil, zero value otherwise.

### GetArticleIdOk

`func (o *CreateAuthorArticlePinReq) GetArticleIdOk() (*string, bool)`

GetArticleIdOk returns a tuple with the ArticleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArticleId

`func (o *CreateAuthorArticlePinReq) SetArticleId(v string)`

SetArticleId sets ArticleId field to given value.


### GetDuration

`func (o *CreateAuthorArticlePinReq) GetDuration() string`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *CreateAuthorArticlePinReq) GetDurationOk() (*string, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *CreateAuthorArticlePinReq) SetDuration(v string)`

SetDuration sets Duration field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


