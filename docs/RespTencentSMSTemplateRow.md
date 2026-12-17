# RespTencentSMSTemplateRow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RuleId** | Pointer to **string** | 规则 ID。 | [optional] 
**NotificationType** | Pointer to **string** | 通知类型。 | [optional] 
**Language** | Pointer to **string** | 模板语言。 | [optional] 
**SmsSdkAppId** | Pointer to **string** | 腾讯云短信应用 ID。 | [optional] 
**SignName** | Pointer to **string** | 短信签名。 | [optional] 
**ProviderTemplateId** | Pointer to **string** | 腾讯云模板 ID。 | [optional] 
**ParamTemplates** | Pointer to **[]string** | 有序模板参数模板。 | [optional] 
**CreatedById** | Pointer to **string** | 创建人用户 ID。 | [optional] 
**CreatedByName** | Pointer to **string** | 创建人用户名。 | [optional] 
**CreatedAt** | Pointer to **time.Time** | 创建时间。 | [optional] 
**UpdatedById** | Pointer to **string** | 更新人用户 ID。 | [optional] 
**UpdatedByName** | Pointer to **string** | 更新人用户名。 | [optional] 
**UpdatedAt** | Pointer to **time.Time** | 更新时间。 | [optional] 

## Methods

### NewRespTencentSMSTemplateRow

`func NewRespTencentSMSTemplateRow() *RespTencentSMSTemplateRow`

NewRespTencentSMSTemplateRow instantiates a new RespTencentSMSTemplateRow object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRespTencentSMSTemplateRowWithDefaults

`func NewRespTencentSMSTemplateRowWithDefaults() *RespTencentSMSTemplateRow`

NewRespTencentSMSTemplateRowWithDefaults instantiates a new RespTencentSMSTemplateRow object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRuleId

`func (o *RespTencentSMSTemplateRow) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *RespTencentSMSTemplateRow) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *RespTencentSMSTemplateRow) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.

### HasRuleId

`func (o *RespTencentSMSTemplateRow) HasRuleId() bool`

HasRuleId returns a boolean if a field has been set.

### GetNotificationType

`func (o *RespTencentSMSTemplateRow) GetNotificationType() string`

GetNotificationType returns the NotificationType field if non-nil, zero value otherwise.

### GetNotificationTypeOk

`func (o *RespTencentSMSTemplateRow) GetNotificationTypeOk() (*string, bool)`

GetNotificationTypeOk returns a tuple with the NotificationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationType

`func (o *RespTencentSMSTemplateRow) SetNotificationType(v string)`

SetNotificationType sets NotificationType field to given value.

### HasNotificationType

`func (o *RespTencentSMSTemplateRow) HasNotificationType() bool`

HasNotificationType returns a boolean if a field has been set.

### GetLanguage

`func (o *RespTencentSMSTemplateRow) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *RespTencentSMSTemplateRow) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *RespTencentSMSTemplateRow) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *RespTencentSMSTemplateRow) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.

### GetSmsSdkAppId

`func (o *RespTencentSMSTemplateRow) GetSmsSdkAppId() string`

GetSmsSdkAppId returns the SmsSdkAppId field if non-nil, zero value otherwise.

### GetSmsSdkAppIdOk

`func (o *RespTencentSMSTemplateRow) GetSmsSdkAppIdOk() (*string, bool)`

GetSmsSdkAppIdOk returns a tuple with the SmsSdkAppId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSmsSdkAppId

`func (o *RespTencentSMSTemplateRow) SetSmsSdkAppId(v string)`

SetSmsSdkAppId sets SmsSdkAppId field to given value.

### HasSmsSdkAppId

`func (o *RespTencentSMSTemplateRow) HasSmsSdkAppId() bool`

HasSmsSdkAppId returns a boolean if a field has been set.

### GetSignName

`func (o *RespTencentSMSTemplateRow) GetSignName() string`

GetSignName returns the SignName field if non-nil, zero value otherwise.

### GetSignNameOk

`func (o *RespTencentSMSTemplateRow) GetSignNameOk() (*string, bool)`

GetSignNameOk returns a tuple with the SignName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignName

`func (o *RespTencentSMSTemplateRow) SetSignName(v string)`

SetSignName sets SignName field to given value.

### HasSignName

`func (o *RespTencentSMSTemplateRow) HasSignName() bool`

HasSignName returns a boolean if a field has been set.

### GetProviderTemplateId

`func (o *RespTencentSMSTemplateRow) GetProviderTemplateId() string`

GetProviderTemplateId returns the ProviderTemplateId field if non-nil, zero value otherwise.

### GetProviderTemplateIdOk

`func (o *RespTencentSMSTemplateRow) GetProviderTemplateIdOk() (*string, bool)`

GetProviderTemplateIdOk returns a tuple with the ProviderTemplateId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderTemplateId

`func (o *RespTencentSMSTemplateRow) SetProviderTemplateId(v string)`

SetProviderTemplateId sets ProviderTemplateId field to given value.

### HasProviderTemplateId

`func (o *RespTencentSMSTemplateRow) HasProviderTemplateId() bool`

HasProviderTemplateId returns a boolean if a field has been set.

### GetParamTemplates

`func (o *RespTencentSMSTemplateRow) GetParamTemplates() []string`

GetParamTemplates returns the ParamTemplates field if non-nil, zero value otherwise.

### GetParamTemplatesOk

`func (o *RespTencentSMSTemplateRow) GetParamTemplatesOk() (*[]string, bool)`

GetParamTemplatesOk returns a tuple with the ParamTemplates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParamTemplates

`func (o *RespTencentSMSTemplateRow) SetParamTemplates(v []string)`

SetParamTemplates sets ParamTemplates field to given value.

### HasParamTemplates

`func (o *RespTencentSMSTemplateRow) HasParamTemplates() bool`

HasParamTemplates returns a boolean if a field has been set.

### GetCreatedById

`func (o *RespTencentSMSTemplateRow) GetCreatedById() string`

GetCreatedById returns the CreatedById field if non-nil, zero value otherwise.

### GetCreatedByIdOk

`func (o *RespTencentSMSTemplateRow) GetCreatedByIdOk() (*string, bool)`

GetCreatedByIdOk returns a tuple with the CreatedById field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedById

`func (o *RespTencentSMSTemplateRow) SetCreatedById(v string)`

SetCreatedById sets CreatedById field to given value.

### HasCreatedById

`func (o *RespTencentSMSTemplateRow) HasCreatedById() bool`

HasCreatedById returns a boolean if a field has been set.

### GetCreatedByName

`func (o *RespTencentSMSTemplateRow) GetCreatedByName() string`

GetCreatedByName returns the CreatedByName field if non-nil, zero value otherwise.

### GetCreatedByNameOk

`func (o *RespTencentSMSTemplateRow) GetCreatedByNameOk() (*string, bool)`

GetCreatedByNameOk returns a tuple with the CreatedByName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedByName

`func (o *RespTencentSMSTemplateRow) SetCreatedByName(v string)`

SetCreatedByName sets CreatedByName field to given value.

### HasCreatedByName

`func (o *RespTencentSMSTemplateRow) HasCreatedByName() bool`

HasCreatedByName returns a boolean if a field has been set.

### GetCreatedAt

`func (o *RespTencentSMSTemplateRow) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *RespTencentSMSTemplateRow) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *RespTencentSMSTemplateRow) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *RespTencentSMSTemplateRow) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetUpdatedById

`func (o *RespTencentSMSTemplateRow) GetUpdatedById() string`

GetUpdatedById returns the UpdatedById field if non-nil, zero value otherwise.

### GetUpdatedByIdOk

`func (o *RespTencentSMSTemplateRow) GetUpdatedByIdOk() (*string, bool)`

GetUpdatedByIdOk returns a tuple with the UpdatedById field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedById

`func (o *RespTencentSMSTemplateRow) SetUpdatedById(v string)`

SetUpdatedById sets UpdatedById field to given value.

### HasUpdatedById

`func (o *RespTencentSMSTemplateRow) HasUpdatedById() bool`

HasUpdatedById returns a boolean if a field has been set.

### GetUpdatedByName

`func (o *RespTencentSMSTemplateRow) GetUpdatedByName() string`

GetUpdatedByName returns the UpdatedByName field if non-nil, zero value otherwise.

### GetUpdatedByNameOk

`func (o *RespTencentSMSTemplateRow) GetUpdatedByNameOk() (*string, bool)`

GetUpdatedByNameOk returns a tuple with the UpdatedByName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedByName

`func (o *RespTencentSMSTemplateRow) SetUpdatedByName(v string)`

SetUpdatedByName sets UpdatedByName field to given value.

### HasUpdatedByName

`func (o *RespTencentSMSTemplateRow) HasUpdatedByName() bool`

HasUpdatedByName returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *RespTencentSMSTemplateRow) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *RespTencentSMSTemplateRow) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *RespTencentSMSTemplateRow) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *RespTencentSMSTemplateRow) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


