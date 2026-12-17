# RespLarkWebhookTemplateRow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RuleId** | Pointer to **string** | 规则 ID。 | [optional] 
**NotificationType** | Pointer to **string** | 通知类型。 | [optional] 
**Language** | Pointer to **string** | 模板语言。 | [optional] 
**WebhookId** | Pointer to **string** | Lark webhook 配置标识。 | [optional] 
**Token** | Pointer to **string** | 飞书机器人访问令牌。 | [optional] 
**Secret** | Pointer to **string** | Lark webhook 签名密钥。 | [optional] 
**MsgType** | Pointer to **string** | Lark 消息类型。 | [optional] 
**ContentTemplate** | Pointer to **string** | Lark content 对象模板。 | [optional] 
**CreatedById** | Pointer to **string** | 创建人用户 ID。 | [optional] 
**CreatedByName** | Pointer to **string** | 创建人用户名。 | [optional] 
**CreatedAt** | Pointer to **time.Time** | 创建时间。 | [optional] 
**UpdatedById** | Pointer to **string** | 更新人用户 ID。 | [optional] 
**UpdatedByName** | Pointer to **string** | 更新人用户名。 | [optional] 
**UpdatedAt** | Pointer to **time.Time** | 更新时间。 | [optional] 

## Methods

### NewRespLarkWebhookTemplateRow

`func NewRespLarkWebhookTemplateRow() *RespLarkWebhookTemplateRow`

NewRespLarkWebhookTemplateRow instantiates a new RespLarkWebhookTemplateRow object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRespLarkWebhookTemplateRowWithDefaults

`func NewRespLarkWebhookTemplateRowWithDefaults() *RespLarkWebhookTemplateRow`

NewRespLarkWebhookTemplateRowWithDefaults instantiates a new RespLarkWebhookTemplateRow object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRuleId

`func (o *RespLarkWebhookTemplateRow) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *RespLarkWebhookTemplateRow) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *RespLarkWebhookTemplateRow) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.

### HasRuleId

`func (o *RespLarkWebhookTemplateRow) HasRuleId() bool`

HasRuleId returns a boolean if a field has been set.

### GetNotificationType

`func (o *RespLarkWebhookTemplateRow) GetNotificationType() string`

GetNotificationType returns the NotificationType field if non-nil, zero value otherwise.

### GetNotificationTypeOk

`func (o *RespLarkWebhookTemplateRow) GetNotificationTypeOk() (*string, bool)`

GetNotificationTypeOk returns a tuple with the NotificationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationType

`func (o *RespLarkWebhookTemplateRow) SetNotificationType(v string)`

SetNotificationType sets NotificationType field to given value.

### HasNotificationType

`func (o *RespLarkWebhookTemplateRow) HasNotificationType() bool`

HasNotificationType returns a boolean if a field has been set.

### GetLanguage

`func (o *RespLarkWebhookTemplateRow) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *RespLarkWebhookTemplateRow) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *RespLarkWebhookTemplateRow) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *RespLarkWebhookTemplateRow) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.

### GetWebhookId

`func (o *RespLarkWebhookTemplateRow) GetWebhookId() string`

GetWebhookId returns the WebhookId field if non-nil, zero value otherwise.

### GetWebhookIdOk

`func (o *RespLarkWebhookTemplateRow) GetWebhookIdOk() (*string, bool)`

GetWebhookIdOk returns a tuple with the WebhookId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookId

`func (o *RespLarkWebhookTemplateRow) SetWebhookId(v string)`

SetWebhookId sets WebhookId field to given value.

### HasWebhookId

`func (o *RespLarkWebhookTemplateRow) HasWebhookId() bool`

HasWebhookId returns a boolean if a field has been set.

### GetToken

`func (o *RespLarkWebhookTemplateRow) GetToken() string`

GetToken returns the Token field if non-nil, zero value otherwise.

### GetTokenOk

`func (o *RespLarkWebhookTemplateRow) GetTokenOk() (*string, bool)`

GetTokenOk returns a tuple with the Token field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToken

`func (o *RespLarkWebhookTemplateRow) SetToken(v string)`

SetToken sets Token field to given value.

### HasToken

`func (o *RespLarkWebhookTemplateRow) HasToken() bool`

HasToken returns a boolean if a field has been set.

### GetSecret

`func (o *RespLarkWebhookTemplateRow) GetSecret() string`

GetSecret returns the Secret field if non-nil, zero value otherwise.

### GetSecretOk

`func (o *RespLarkWebhookTemplateRow) GetSecretOk() (*string, bool)`

GetSecretOk returns a tuple with the Secret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecret

`func (o *RespLarkWebhookTemplateRow) SetSecret(v string)`

SetSecret sets Secret field to given value.

### HasSecret

`func (o *RespLarkWebhookTemplateRow) HasSecret() bool`

HasSecret returns a boolean if a field has been set.

### GetMsgType

`func (o *RespLarkWebhookTemplateRow) GetMsgType() string`

GetMsgType returns the MsgType field if non-nil, zero value otherwise.

### GetMsgTypeOk

`func (o *RespLarkWebhookTemplateRow) GetMsgTypeOk() (*string, bool)`

GetMsgTypeOk returns a tuple with the MsgType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMsgType

`func (o *RespLarkWebhookTemplateRow) SetMsgType(v string)`

SetMsgType sets MsgType field to given value.

### HasMsgType

`func (o *RespLarkWebhookTemplateRow) HasMsgType() bool`

HasMsgType returns a boolean if a field has been set.

### GetContentTemplate

`func (o *RespLarkWebhookTemplateRow) GetContentTemplate() string`

GetContentTemplate returns the ContentTemplate field if non-nil, zero value otherwise.

### GetContentTemplateOk

`func (o *RespLarkWebhookTemplateRow) GetContentTemplateOk() (*string, bool)`

GetContentTemplateOk returns a tuple with the ContentTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentTemplate

`func (o *RespLarkWebhookTemplateRow) SetContentTemplate(v string)`

SetContentTemplate sets ContentTemplate field to given value.

### HasContentTemplate

`func (o *RespLarkWebhookTemplateRow) HasContentTemplate() bool`

HasContentTemplate returns a boolean if a field has been set.

### GetCreatedById

`func (o *RespLarkWebhookTemplateRow) GetCreatedById() string`

GetCreatedById returns the CreatedById field if non-nil, zero value otherwise.

### GetCreatedByIdOk

`func (o *RespLarkWebhookTemplateRow) GetCreatedByIdOk() (*string, bool)`

GetCreatedByIdOk returns a tuple with the CreatedById field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedById

`func (o *RespLarkWebhookTemplateRow) SetCreatedById(v string)`

SetCreatedById sets CreatedById field to given value.

### HasCreatedById

`func (o *RespLarkWebhookTemplateRow) HasCreatedById() bool`

HasCreatedById returns a boolean if a field has been set.

### GetCreatedByName

`func (o *RespLarkWebhookTemplateRow) GetCreatedByName() string`

GetCreatedByName returns the CreatedByName field if non-nil, zero value otherwise.

### GetCreatedByNameOk

`func (o *RespLarkWebhookTemplateRow) GetCreatedByNameOk() (*string, bool)`

GetCreatedByNameOk returns a tuple with the CreatedByName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedByName

`func (o *RespLarkWebhookTemplateRow) SetCreatedByName(v string)`

SetCreatedByName sets CreatedByName field to given value.

### HasCreatedByName

`func (o *RespLarkWebhookTemplateRow) HasCreatedByName() bool`

HasCreatedByName returns a boolean if a field has been set.

### GetCreatedAt

`func (o *RespLarkWebhookTemplateRow) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *RespLarkWebhookTemplateRow) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *RespLarkWebhookTemplateRow) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *RespLarkWebhookTemplateRow) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetUpdatedById

`func (o *RespLarkWebhookTemplateRow) GetUpdatedById() string`

GetUpdatedById returns the UpdatedById field if non-nil, zero value otherwise.

### GetUpdatedByIdOk

`func (o *RespLarkWebhookTemplateRow) GetUpdatedByIdOk() (*string, bool)`

GetUpdatedByIdOk returns a tuple with the UpdatedById field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedById

`func (o *RespLarkWebhookTemplateRow) SetUpdatedById(v string)`

SetUpdatedById sets UpdatedById field to given value.

### HasUpdatedById

`func (o *RespLarkWebhookTemplateRow) HasUpdatedById() bool`

HasUpdatedById returns a boolean if a field has been set.

### GetUpdatedByName

`func (o *RespLarkWebhookTemplateRow) GetUpdatedByName() string`

GetUpdatedByName returns the UpdatedByName field if non-nil, zero value otherwise.

### GetUpdatedByNameOk

`func (o *RespLarkWebhookTemplateRow) GetUpdatedByNameOk() (*string, bool)`

GetUpdatedByNameOk returns a tuple with the UpdatedByName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedByName

`func (o *RespLarkWebhookTemplateRow) SetUpdatedByName(v string)`

SetUpdatedByName sets UpdatedByName field to given value.

### HasUpdatedByName

`func (o *RespLarkWebhookTemplateRow) HasUpdatedByName() bool`

HasUpdatedByName returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *RespLarkWebhookTemplateRow) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *RespLarkWebhookTemplateRow) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *RespLarkWebhookTemplateRow) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *RespLarkWebhookTemplateRow) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


