# RespLarkWebhookTemplateVersionRow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Version** | Pointer to **string** | 版本号。 | [optional] 
**WebhookId** | Pointer to **string** | Lark webhook 配置标识快照。 | [optional] 
**Token** | Pointer to **string** | 飞书机器人访问令牌快照。 | [optional] 
**Secret** | Pointer to **string** | Lark webhook 签名密钥快照。 | [optional] 
**MsgType** | Pointer to **string** | Lark 消息类型快照。 | [optional] 
**ContentTemplate** | Pointer to **string** | Lark content 对象模板快照。 | [optional] 
**CreatedById** | Pointer to **string** | 操作人用户 ID。 | [optional] 
**CreatedByName** | Pointer to **string** | 操作人用户名。 | [optional] 
**CreatedAt** | Pointer to **time.Time** | 变更时间。 | [optional] 

## Methods

### NewRespLarkWebhookTemplateVersionRow

`func NewRespLarkWebhookTemplateVersionRow() *RespLarkWebhookTemplateVersionRow`

NewRespLarkWebhookTemplateVersionRow instantiates a new RespLarkWebhookTemplateVersionRow object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRespLarkWebhookTemplateVersionRowWithDefaults

`func NewRespLarkWebhookTemplateVersionRowWithDefaults() *RespLarkWebhookTemplateVersionRow`

NewRespLarkWebhookTemplateVersionRowWithDefaults instantiates a new RespLarkWebhookTemplateVersionRow object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetVersion

`func (o *RespLarkWebhookTemplateVersionRow) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *RespLarkWebhookTemplateVersionRow) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *RespLarkWebhookTemplateVersionRow) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *RespLarkWebhookTemplateVersionRow) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetWebhookId

`func (o *RespLarkWebhookTemplateVersionRow) GetWebhookId() string`

GetWebhookId returns the WebhookId field if non-nil, zero value otherwise.

### GetWebhookIdOk

`func (o *RespLarkWebhookTemplateVersionRow) GetWebhookIdOk() (*string, bool)`

GetWebhookIdOk returns a tuple with the WebhookId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookId

`func (o *RespLarkWebhookTemplateVersionRow) SetWebhookId(v string)`

SetWebhookId sets WebhookId field to given value.

### HasWebhookId

`func (o *RespLarkWebhookTemplateVersionRow) HasWebhookId() bool`

HasWebhookId returns a boolean if a field has been set.

### GetToken

`func (o *RespLarkWebhookTemplateVersionRow) GetToken() string`

GetToken returns the Token field if non-nil, zero value otherwise.

### GetTokenOk

`func (o *RespLarkWebhookTemplateVersionRow) GetTokenOk() (*string, bool)`

GetTokenOk returns a tuple with the Token field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToken

`func (o *RespLarkWebhookTemplateVersionRow) SetToken(v string)`

SetToken sets Token field to given value.

### HasToken

`func (o *RespLarkWebhookTemplateVersionRow) HasToken() bool`

HasToken returns a boolean if a field has been set.

### GetSecret

`func (o *RespLarkWebhookTemplateVersionRow) GetSecret() string`

GetSecret returns the Secret field if non-nil, zero value otherwise.

### GetSecretOk

`func (o *RespLarkWebhookTemplateVersionRow) GetSecretOk() (*string, bool)`

GetSecretOk returns a tuple with the Secret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecret

`func (o *RespLarkWebhookTemplateVersionRow) SetSecret(v string)`

SetSecret sets Secret field to given value.

### HasSecret

`func (o *RespLarkWebhookTemplateVersionRow) HasSecret() bool`

HasSecret returns a boolean if a field has been set.

### GetMsgType

`func (o *RespLarkWebhookTemplateVersionRow) GetMsgType() string`

GetMsgType returns the MsgType field if non-nil, zero value otherwise.

### GetMsgTypeOk

`func (o *RespLarkWebhookTemplateVersionRow) GetMsgTypeOk() (*string, bool)`

GetMsgTypeOk returns a tuple with the MsgType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMsgType

`func (o *RespLarkWebhookTemplateVersionRow) SetMsgType(v string)`

SetMsgType sets MsgType field to given value.

### HasMsgType

`func (o *RespLarkWebhookTemplateVersionRow) HasMsgType() bool`

HasMsgType returns a boolean if a field has been set.

### GetContentTemplate

`func (o *RespLarkWebhookTemplateVersionRow) GetContentTemplate() string`

GetContentTemplate returns the ContentTemplate field if non-nil, zero value otherwise.

### GetContentTemplateOk

`func (o *RespLarkWebhookTemplateVersionRow) GetContentTemplateOk() (*string, bool)`

GetContentTemplateOk returns a tuple with the ContentTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentTemplate

`func (o *RespLarkWebhookTemplateVersionRow) SetContentTemplate(v string)`

SetContentTemplate sets ContentTemplate field to given value.

### HasContentTemplate

`func (o *RespLarkWebhookTemplateVersionRow) HasContentTemplate() bool`

HasContentTemplate returns a boolean if a field has been set.

### GetCreatedById

`func (o *RespLarkWebhookTemplateVersionRow) GetCreatedById() string`

GetCreatedById returns the CreatedById field if non-nil, zero value otherwise.

### GetCreatedByIdOk

`func (o *RespLarkWebhookTemplateVersionRow) GetCreatedByIdOk() (*string, bool)`

GetCreatedByIdOk returns a tuple with the CreatedById field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedById

`func (o *RespLarkWebhookTemplateVersionRow) SetCreatedById(v string)`

SetCreatedById sets CreatedById field to given value.

### HasCreatedById

`func (o *RespLarkWebhookTemplateVersionRow) HasCreatedById() bool`

HasCreatedById returns a boolean if a field has been set.

### GetCreatedByName

`func (o *RespLarkWebhookTemplateVersionRow) GetCreatedByName() string`

GetCreatedByName returns the CreatedByName field if non-nil, zero value otherwise.

### GetCreatedByNameOk

`func (o *RespLarkWebhookTemplateVersionRow) GetCreatedByNameOk() (*string, bool)`

GetCreatedByNameOk returns a tuple with the CreatedByName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedByName

`func (o *RespLarkWebhookTemplateVersionRow) SetCreatedByName(v string)`

SetCreatedByName sets CreatedByName field to given value.

### HasCreatedByName

`func (o *RespLarkWebhookTemplateVersionRow) HasCreatedByName() bool`

HasCreatedByName returns a boolean if a field has been set.

### GetCreatedAt

`func (o *RespLarkWebhookTemplateVersionRow) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *RespLarkWebhookTemplateVersionRow) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *RespLarkWebhookTemplateVersionRow) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *RespLarkWebhookTemplateVersionRow) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


