# UpdateLarkWebhookTemplateReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RuleId** | Pointer to **string** | 规则 ID。 | [optional] 
**WebhookId** | Pointer to **string** | Lark webhook 配置标识。 | [optional] 
**Token** | Pointer to **string** | 飞书机器人访问令牌。 | [optional] 
**Secret** | Pointer to **string** | Lark webhook 签名密钥。 | [optional] 
**MsgType** | Pointer to **string** | Lark 消息类型。 | [optional] 
**ContentTemplate** | Pointer to **string** | Lark content 对象模板。 | [optional] 

## Methods

### NewUpdateLarkWebhookTemplateReq

`func NewUpdateLarkWebhookTemplateReq() *UpdateLarkWebhookTemplateReq`

NewUpdateLarkWebhookTemplateReq instantiates a new UpdateLarkWebhookTemplateReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateLarkWebhookTemplateReqWithDefaults

`func NewUpdateLarkWebhookTemplateReqWithDefaults() *UpdateLarkWebhookTemplateReq`

NewUpdateLarkWebhookTemplateReqWithDefaults instantiates a new UpdateLarkWebhookTemplateReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRuleId

`func (o *UpdateLarkWebhookTemplateReq) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *UpdateLarkWebhookTemplateReq) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *UpdateLarkWebhookTemplateReq) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.

### HasRuleId

`func (o *UpdateLarkWebhookTemplateReq) HasRuleId() bool`

HasRuleId returns a boolean if a field has been set.

### GetWebhookId

`func (o *UpdateLarkWebhookTemplateReq) GetWebhookId() string`

GetWebhookId returns the WebhookId field if non-nil, zero value otherwise.

### GetWebhookIdOk

`func (o *UpdateLarkWebhookTemplateReq) GetWebhookIdOk() (*string, bool)`

GetWebhookIdOk returns a tuple with the WebhookId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookId

`func (o *UpdateLarkWebhookTemplateReq) SetWebhookId(v string)`

SetWebhookId sets WebhookId field to given value.

### HasWebhookId

`func (o *UpdateLarkWebhookTemplateReq) HasWebhookId() bool`

HasWebhookId returns a boolean if a field has been set.

### GetToken

`func (o *UpdateLarkWebhookTemplateReq) GetToken() string`

GetToken returns the Token field if non-nil, zero value otherwise.

### GetTokenOk

`func (o *UpdateLarkWebhookTemplateReq) GetTokenOk() (*string, bool)`

GetTokenOk returns a tuple with the Token field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToken

`func (o *UpdateLarkWebhookTemplateReq) SetToken(v string)`

SetToken sets Token field to given value.

### HasToken

`func (o *UpdateLarkWebhookTemplateReq) HasToken() bool`

HasToken returns a boolean if a field has been set.

### GetSecret

`func (o *UpdateLarkWebhookTemplateReq) GetSecret() string`

GetSecret returns the Secret field if non-nil, zero value otherwise.

### GetSecretOk

`func (o *UpdateLarkWebhookTemplateReq) GetSecretOk() (*string, bool)`

GetSecretOk returns a tuple with the Secret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecret

`func (o *UpdateLarkWebhookTemplateReq) SetSecret(v string)`

SetSecret sets Secret field to given value.

### HasSecret

`func (o *UpdateLarkWebhookTemplateReq) HasSecret() bool`

HasSecret returns a boolean if a field has been set.

### GetMsgType

`func (o *UpdateLarkWebhookTemplateReq) GetMsgType() string`

GetMsgType returns the MsgType field if non-nil, zero value otherwise.

### GetMsgTypeOk

`func (o *UpdateLarkWebhookTemplateReq) GetMsgTypeOk() (*string, bool)`

GetMsgTypeOk returns a tuple with the MsgType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMsgType

`func (o *UpdateLarkWebhookTemplateReq) SetMsgType(v string)`

SetMsgType sets MsgType field to given value.

### HasMsgType

`func (o *UpdateLarkWebhookTemplateReq) HasMsgType() bool`

HasMsgType returns a boolean if a field has been set.

### GetContentTemplate

`func (o *UpdateLarkWebhookTemplateReq) GetContentTemplate() string`

GetContentTemplate returns the ContentTemplate field if non-nil, zero value otherwise.

### GetContentTemplateOk

`func (o *UpdateLarkWebhookTemplateReq) GetContentTemplateOk() (*string, bool)`

GetContentTemplateOk returns a tuple with the ContentTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentTemplate

`func (o *UpdateLarkWebhookTemplateReq) SetContentTemplate(v string)`

SetContentTemplate sets ContentTemplate field to given value.

### HasContentTemplate

`func (o *UpdateLarkWebhookTemplateReq) HasContentTemplate() bool`

HasContentTemplate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


