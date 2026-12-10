# ContentBusinessConfiguration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Article** | Pointer to [**ArticleBusinessConfiguration**](ArticleBusinessConfiguration.md) | 文章业务配置。 | [optional] 
**Comment** | Pointer to [**CommentBusinessConfiguration**](CommentBusinessConfiguration.md) | 评论业务配置。 | [optional] 

## Methods

### NewContentBusinessConfiguration

`func NewContentBusinessConfiguration() *ContentBusinessConfiguration`

NewContentBusinessConfiguration instantiates a new ContentBusinessConfiguration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContentBusinessConfigurationWithDefaults

`func NewContentBusinessConfigurationWithDefaults() *ContentBusinessConfiguration`

NewContentBusinessConfigurationWithDefaults instantiates a new ContentBusinessConfiguration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetArticle

`func (o *ContentBusinessConfiguration) GetArticle() ArticleBusinessConfiguration`

GetArticle returns the Article field if non-nil, zero value otherwise.

### GetArticleOk

`func (o *ContentBusinessConfiguration) GetArticleOk() (*ArticleBusinessConfiguration, bool)`

GetArticleOk returns a tuple with the Article field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArticle

`func (o *ContentBusinessConfiguration) SetArticle(v ArticleBusinessConfiguration)`

SetArticle sets Article field to given value.

### HasArticle

`func (o *ContentBusinessConfiguration) HasArticle() bool`

HasArticle returns a boolean if a field has been set.

### GetComment

`func (o *ContentBusinessConfiguration) GetComment() CommentBusinessConfiguration`

GetComment returns the Comment field if non-nil, zero value otherwise.

### GetCommentOk

`func (o *ContentBusinessConfiguration) GetCommentOk() (*CommentBusinessConfiguration, bool)`

GetCommentOk returns a tuple with the Comment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComment

`func (o *ContentBusinessConfiguration) SetComment(v CommentBusinessConfiguration)`

SetComment sets Comment field to given value.

### HasComment

`func (o *ContentBusinessConfiguration) HasComment() bool`

HasComment returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


