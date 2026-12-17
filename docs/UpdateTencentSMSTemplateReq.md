# UpdateTencentSMSTemplateReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RuleId** | Pointer to **string** | 规则 ID。 | [optional] 
**SmsSdkAppId** | Pointer to **string** | 腾讯云短信应用 ID。 | [optional] 
**SignName** | Pointer to **string** | 短信签名。 | [optional] 
**ProviderTemplateId** | Pointer to **string** | 腾讯云模板 ID。 | [optional] 
**ParamTemplates** | Pointer to **[]string** | 有序模板参数模板。 | [optional] 

## Methods

### NewUpdateTencentSMSTemplateReq

`func NewUpdateTencentSMSTemplateReq() *UpdateTencentSMSTemplateReq`

NewUpdateTencentSMSTemplateReq instantiates a new UpdateTencentSMSTemplateReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateTencentSMSTemplateReqWithDefaults

`func NewUpdateTencentSMSTemplateReqWithDefaults() *UpdateTencentSMSTemplateReq`

NewUpdateTencentSMSTemplateReqWithDefaults instantiates a new UpdateTencentSMSTemplateReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRuleId

`func (o *UpdateTencentSMSTemplateReq) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *UpdateTencentSMSTemplateReq) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *UpdateTencentSMSTemplateReq) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.

### HasRuleId

`func (o *UpdateTencentSMSTemplateReq) HasRuleId() bool`

HasRuleId returns a boolean if a field has been set.

### GetSmsSdkAppId

`func (o *UpdateTencentSMSTemplateReq) GetSmsSdkAppId() string`

GetSmsSdkAppId returns the SmsSdkAppId field if non-nil, zero value otherwise.

### GetSmsSdkAppIdOk

`func (o *UpdateTencentSMSTemplateReq) GetSmsSdkAppIdOk() (*string, bool)`

GetSmsSdkAppIdOk returns a tuple with the SmsSdkAppId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSmsSdkAppId

`func (o *UpdateTencentSMSTemplateReq) SetSmsSdkAppId(v string)`

SetSmsSdkAppId sets SmsSdkAppId field to given value.

### HasSmsSdkAppId

`func (o *UpdateTencentSMSTemplateReq) HasSmsSdkAppId() bool`

HasSmsSdkAppId returns a boolean if a field has been set.

### GetSignName

`func (o *UpdateTencentSMSTemplateReq) GetSignName() string`

GetSignName returns the SignName field if non-nil, zero value otherwise.

### GetSignNameOk

`func (o *UpdateTencentSMSTemplateReq) GetSignNameOk() (*string, bool)`

GetSignNameOk returns a tuple with the SignName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignName

`func (o *UpdateTencentSMSTemplateReq) SetSignName(v string)`

SetSignName sets SignName field to given value.

### HasSignName

`func (o *UpdateTencentSMSTemplateReq) HasSignName() bool`

HasSignName returns a boolean if a field has been set.

### GetProviderTemplateId

`func (o *UpdateTencentSMSTemplateReq) GetProviderTemplateId() string`

GetProviderTemplateId returns the ProviderTemplateId field if non-nil, zero value otherwise.

### GetProviderTemplateIdOk

`func (o *UpdateTencentSMSTemplateReq) GetProviderTemplateIdOk() (*string, bool)`

GetProviderTemplateIdOk returns a tuple with the ProviderTemplateId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderTemplateId

`func (o *UpdateTencentSMSTemplateReq) SetProviderTemplateId(v string)`

SetProviderTemplateId sets ProviderTemplateId field to given value.

### HasProviderTemplateId

`func (o *UpdateTencentSMSTemplateReq) HasProviderTemplateId() bool`

HasProviderTemplateId returns a boolean if a field has been set.

### GetParamTemplates

`func (o *UpdateTencentSMSTemplateReq) GetParamTemplates() []string`

GetParamTemplates returns the ParamTemplates field if non-nil, zero value otherwise.

### GetParamTemplatesOk

`func (o *UpdateTencentSMSTemplateReq) GetParamTemplatesOk() (*[]string, bool)`

GetParamTemplatesOk returns a tuple with the ParamTemplates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParamTemplates

`func (o *UpdateTencentSMSTemplateReq) SetParamTemplates(v []string)`

SetParamTemplates sets ParamTemplates field to given value.

### HasParamTemplates

`func (o *UpdateTencentSMSTemplateReq) HasParamTemplates() bool`

HasParamTemplates returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


