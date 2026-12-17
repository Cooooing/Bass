# RespTencentSMSTemplateVersionRow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Version** | Pointer to **string** | 版本号。 | [optional] 
**SmsSdkAppId** | Pointer to **string** | 腾讯云短信应用 ID 快照。 | [optional] 
**SignName** | Pointer to **string** | 短信签名快照。 | [optional] 
**ProviderTemplateId** | Pointer to **string** | 腾讯云模板 ID 快照。 | [optional] 
**ParamTemplates** | Pointer to **[]string** | 有序模板参数模板快照。 | [optional] 
**CreatedById** | Pointer to **string** | 操作人用户 ID。 | [optional] 
**CreatedByName** | Pointer to **string** | 操作人用户名。 | [optional] 
**CreatedAt** | Pointer to **time.Time** | 变更时间。 | [optional] 

## Methods

### NewRespTencentSMSTemplateVersionRow

`func NewRespTencentSMSTemplateVersionRow() *RespTencentSMSTemplateVersionRow`

NewRespTencentSMSTemplateVersionRow instantiates a new RespTencentSMSTemplateVersionRow object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRespTencentSMSTemplateVersionRowWithDefaults

`func NewRespTencentSMSTemplateVersionRowWithDefaults() *RespTencentSMSTemplateVersionRow`

NewRespTencentSMSTemplateVersionRowWithDefaults instantiates a new RespTencentSMSTemplateVersionRow object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetVersion

`func (o *RespTencentSMSTemplateVersionRow) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *RespTencentSMSTemplateVersionRow) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *RespTencentSMSTemplateVersionRow) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *RespTencentSMSTemplateVersionRow) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetSmsSdkAppId

`func (o *RespTencentSMSTemplateVersionRow) GetSmsSdkAppId() string`

GetSmsSdkAppId returns the SmsSdkAppId field if non-nil, zero value otherwise.

### GetSmsSdkAppIdOk

`func (o *RespTencentSMSTemplateVersionRow) GetSmsSdkAppIdOk() (*string, bool)`

GetSmsSdkAppIdOk returns a tuple with the SmsSdkAppId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSmsSdkAppId

`func (o *RespTencentSMSTemplateVersionRow) SetSmsSdkAppId(v string)`

SetSmsSdkAppId sets SmsSdkAppId field to given value.

### HasSmsSdkAppId

`func (o *RespTencentSMSTemplateVersionRow) HasSmsSdkAppId() bool`

HasSmsSdkAppId returns a boolean if a field has been set.

### GetSignName

`func (o *RespTencentSMSTemplateVersionRow) GetSignName() string`

GetSignName returns the SignName field if non-nil, zero value otherwise.

### GetSignNameOk

`func (o *RespTencentSMSTemplateVersionRow) GetSignNameOk() (*string, bool)`

GetSignNameOk returns a tuple with the SignName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignName

`func (o *RespTencentSMSTemplateVersionRow) SetSignName(v string)`

SetSignName sets SignName field to given value.

### HasSignName

`func (o *RespTencentSMSTemplateVersionRow) HasSignName() bool`

HasSignName returns a boolean if a field has been set.

### GetProviderTemplateId

`func (o *RespTencentSMSTemplateVersionRow) GetProviderTemplateId() string`

GetProviderTemplateId returns the ProviderTemplateId field if non-nil, zero value otherwise.

### GetProviderTemplateIdOk

`func (o *RespTencentSMSTemplateVersionRow) GetProviderTemplateIdOk() (*string, bool)`

GetProviderTemplateIdOk returns a tuple with the ProviderTemplateId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderTemplateId

`func (o *RespTencentSMSTemplateVersionRow) SetProviderTemplateId(v string)`

SetProviderTemplateId sets ProviderTemplateId field to given value.

### HasProviderTemplateId

`func (o *RespTencentSMSTemplateVersionRow) HasProviderTemplateId() bool`

HasProviderTemplateId returns a boolean if a field has been set.

### GetParamTemplates

`func (o *RespTencentSMSTemplateVersionRow) GetParamTemplates() []string`

GetParamTemplates returns the ParamTemplates field if non-nil, zero value otherwise.

### GetParamTemplatesOk

`func (o *RespTencentSMSTemplateVersionRow) GetParamTemplatesOk() (*[]string, bool)`

GetParamTemplatesOk returns a tuple with the ParamTemplates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParamTemplates

`func (o *RespTencentSMSTemplateVersionRow) SetParamTemplates(v []string)`

SetParamTemplates sets ParamTemplates field to given value.

### HasParamTemplates

`func (o *RespTencentSMSTemplateVersionRow) HasParamTemplates() bool`

HasParamTemplates returns a boolean if a field has been set.

### GetCreatedById

`func (o *RespTencentSMSTemplateVersionRow) GetCreatedById() string`

GetCreatedById returns the CreatedById field if non-nil, zero value otherwise.

### GetCreatedByIdOk

`func (o *RespTencentSMSTemplateVersionRow) GetCreatedByIdOk() (*string, bool)`

GetCreatedByIdOk returns a tuple with the CreatedById field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedById

`func (o *RespTencentSMSTemplateVersionRow) SetCreatedById(v string)`

SetCreatedById sets CreatedById field to given value.

### HasCreatedById

`func (o *RespTencentSMSTemplateVersionRow) HasCreatedById() bool`

HasCreatedById returns a boolean if a field has been set.

### GetCreatedByName

`func (o *RespTencentSMSTemplateVersionRow) GetCreatedByName() string`

GetCreatedByName returns the CreatedByName field if non-nil, zero value otherwise.

### GetCreatedByNameOk

`func (o *RespTencentSMSTemplateVersionRow) GetCreatedByNameOk() (*string, bool)`

GetCreatedByNameOk returns a tuple with the CreatedByName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedByName

`func (o *RespTencentSMSTemplateVersionRow) SetCreatedByName(v string)`

SetCreatedByName sets CreatedByName field to given value.

### HasCreatedByName

`func (o *RespTencentSMSTemplateVersionRow) HasCreatedByName() bool`

HasCreatedByName returns a boolean if a field has been set.

### GetCreatedAt

`func (o *RespTencentSMSTemplateVersionRow) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *RespTencentSMSTemplateVersionRow) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *RespTencentSMSTemplateVersionRow) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *RespTencentSMSTemplateVersionRow) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


