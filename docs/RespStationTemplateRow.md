# RespStationTemplateRow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RuleId** | Pointer to **string** | 规则 ID。 | [optional] 
**NotificationType** | Pointer to **string** | 通知类型。 | [optional] 
**Language** | Pointer to **string** | 模板语言。 | [optional] 
**TitleTemplate** | Pointer to **string** | 站内信标题模板。 | [optional] 
**ContentTemplate** | Pointer to **string** | 站内信正文模板。 | [optional] 
**CreatedById** | Pointer to **string** | 创建人用户 ID。 | [optional] 
**CreatedByName** | Pointer to **string** | 创建人用户名。 | [optional] 
**CreatedAt** | Pointer to **time.Time** | 创建时间。 | [optional] 
**UpdatedById** | Pointer to **string** | 更新人用户 ID。 | [optional] 
**UpdatedByName** | Pointer to **string** | 更新人用户名。 | [optional] 
**UpdatedAt** | Pointer to **time.Time** | 更新时间。 | [optional] 

## Methods

### NewRespStationTemplateRow

`func NewRespStationTemplateRow() *RespStationTemplateRow`

NewRespStationTemplateRow instantiates a new RespStationTemplateRow object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRespStationTemplateRowWithDefaults

`func NewRespStationTemplateRowWithDefaults() *RespStationTemplateRow`

NewRespStationTemplateRowWithDefaults instantiates a new RespStationTemplateRow object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRuleId

`func (o *RespStationTemplateRow) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *RespStationTemplateRow) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *RespStationTemplateRow) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.

### HasRuleId

`func (o *RespStationTemplateRow) HasRuleId() bool`

HasRuleId returns a boolean if a field has been set.

### GetNotificationType

`func (o *RespStationTemplateRow) GetNotificationType() string`

GetNotificationType returns the NotificationType field if non-nil, zero value otherwise.

### GetNotificationTypeOk

`func (o *RespStationTemplateRow) GetNotificationTypeOk() (*string, bool)`

GetNotificationTypeOk returns a tuple with the NotificationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationType

`func (o *RespStationTemplateRow) SetNotificationType(v string)`

SetNotificationType sets NotificationType field to given value.

### HasNotificationType

`func (o *RespStationTemplateRow) HasNotificationType() bool`

HasNotificationType returns a boolean if a field has been set.

### GetLanguage

`func (o *RespStationTemplateRow) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *RespStationTemplateRow) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *RespStationTemplateRow) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *RespStationTemplateRow) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.

### GetTitleTemplate

`func (o *RespStationTemplateRow) GetTitleTemplate() string`

GetTitleTemplate returns the TitleTemplate field if non-nil, zero value otherwise.

### GetTitleTemplateOk

`func (o *RespStationTemplateRow) GetTitleTemplateOk() (*string, bool)`

GetTitleTemplateOk returns a tuple with the TitleTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitleTemplate

`func (o *RespStationTemplateRow) SetTitleTemplate(v string)`

SetTitleTemplate sets TitleTemplate field to given value.

### HasTitleTemplate

`func (o *RespStationTemplateRow) HasTitleTemplate() bool`

HasTitleTemplate returns a boolean if a field has been set.

### GetContentTemplate

`func (o *RespStationTemplateRow) GetContentTemplate() string`

GetContentTemplate returns the ContentTemplate field if non-nil, zero value otherwise.

### GetContentTemplateOk

`func (o *RespStationTemplateRow) GetContentTemplateOk() (*string, bool)`

GetContentTemplateOk returns a tuple with the ContentTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentTemplate

`func (o *RespStationTemplateRow) SetContentTemplate(v string)`

SetContentTemplate sets ContentTemplate field to given value.

### HasContentTemplate

`func (o *RespStationTemplateRow) HasContentTemplate() bool`

HasContentTemplate returns a boolean if a field has been set.

### GetCreatedById

`func (o *RespStationTemplateRow) GetCreatedById() string`

GetCreatedById returns the CreatedById field if non-nil, zero value otherwise.

### GetCreatedByIdOk

`func (o *RespStationTemplateRow) GetCreatedByIdOk() (*string, bool)`

GetCreatedByIdOk returns a tuple with the CreatedById field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedById

`func (o *RespStationTemplateRow) SetCreatedById(v string)`

SetCreatedById sets CreatedById field to given value.

### HasCreatedById

`func (o *RespStationTemplateRow) HasCreatedById() bool`

HasCreatedById returns a boolean if a field has been set.

### GetCreatedByName

`func (o *RespStationTemplateRow) GetCreatedByName() string`

GetCreatedByName returns the CreatedByName field if non-nil, zero value otherwise.

### GetCreatedByNameOk

`func (o *RespStationTemplateRow) GetCreatedByNameOk() (*string, bool)`

GetCreatedByNameOk returns a tuple with the CreatedByName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedByName

`func (o *RespStationTemplateRow) SetCreatedByName(v string)`

SetCreatedByName sets CreatedByName field to given value.

### HasCreatedByName

`func (o *RespStationTemplateRow) HasCreatedByName() bool`

HasCreatedByName returns a boolean if a field has been set.

### GetCreatedAt

`func (o *RespStationTemplateRow) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *RespStationTemplateRow) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *RespStationTemplateRow) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *RespStationTemplateRow) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetUpdatedById

`func (o *RespStationTemplateRow) GetUpdatedById() string`

GetUpdatedById returns the UpdatedById field if non-nil, zero value otherwise.

### GetUpdatedByIdOk

`func (o *RespStationTemplateRow) GetUpdatedByIdOk() (*string, bool)`

GetUpdatedByIdOk returns a tuple with the UpdatedById field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedById

`func (o *RespStationTemplateRow) SetUpdatedById(v string)`

SetUpdatedById sets UpdatedById field to given value.

### HasUpdatedById

`func (o *RespStationTemplateRow) HasUpdatedById() bool`

HasUpdatedById returns a boolean if a field has been set.

### GetUpdatedByName

`func (o *RespStationTemplateRow) GetUpdatedByName() string`

GetUpdatedByName returns the UpdatedByName field if non-nil, zero value otherwise.

### GetUpdatedByNameOk

`func (o *RespStationTemplateRow) GetUpdatedByNameOk() (*string, bool)`

GetUpdatedByNameOk returns a tuple with the UpdatedByName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedByName

`func (o *RespStationTemplateRow) SetUpdatedByName(v string)`

SetUpdatedByName sets UpdatedByName field to given value.

### HasUpdatedByName

`func (o *RespStationTemplateRow) HasUpdatedByName() bool`

HasUpdatedByName returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *RespStationTemplateRow) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *RespStationTemplateRow) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *RespStationTemplateRow) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *RespStationTemplateRow) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


