# RespEmailTemplateVersionRow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Version** | Pointer to **string** | 版本号。 | [optional] 
**SubjectTemplate** | Pointer to **string** | 邮件主题模板快照。 | [optional] 
**BodyTemplate** | Pointer to **string** | 邮件正文模板快照。 | [optional] 
**ContentType** | Pointer to **string** | 邮件正文类型快照。 | [optional] 
**CreatedById** | Pointer to **string** | 操作人用户 ID。 | [optional] 
**CreatedByName** | Pointer to **string** | 操作人用户名。 | [optional] 
**CreatedAt** | Pointer to **time.Time** | 变更时间。 | [optional] 

## Methods

### NewRespEmailTemplateVersionRow

`func NewRespEmailTemplateVersionRow() *RespEmailTemplateVersionRow`

NewRespEmailTemplateVersionRow instantiates a new RespEmailTemplateVersionRow object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRespEmailTemplateVersionRowWithDefaults

`func NewRespEmailTemplateVersionRowWithDefaults() *RespEmailTemplateVersionRow`

NewRespEmailTemplateVersionRowWithDefaults instantiates a new RespEmailTemplateVersionRow object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetVersion

`func (o *RespEmailTemplateVersionRow) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *RespEmailTemplateVersionRow) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *RespEmailTemplateVersionRow) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *RespEmailTemplateVersionRow) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetSubjectTemplate

`func (o *RespEmailTemplateVersionRow) GetSubjectTemplate() string`

GetSubjectTemplate returns the SubjectTemplate field if non-nil, zero value otherwise.

### GetSubjectTemplateOk

`func (o *RespEmailTemplateVersionRow) GetSubjectTemplateOk() (*string, bool)`

GetSubjectTemplateOk returns a tuple with the SubjectTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectTemplate

`func (o *RespEmailTemplateVersionRow) SetSubjectTemplate(v string)`

SetSubjectTemplate sets SubjectTemplate field to given value.

### HasSubjectTemplate

`func (o *RespEmailTemplateVersionRow) HasSubjectTemplate() bool`

HasSubjectTemplate returns a boolean if a field has been set.

### GetBodyTemplate

`func (o *RespEmailTemplateVersionRow) GetBodyTemplate() string`

GetBodyTemplate returns the BodyTemplate field if non-nil, zero value otherwise.

### GetBodyTemplateOk

`func (o *RespEmailTemplateVersionRow) GetBodyTemplateOk() (*string, bool)`

GetBodyTemplateOk returns a tuple with the BodyTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBodyTemplate

`func (o *RespEmailTemplateVersionRow) SetBodyTemplate(v string)`

SetBodyTemplate sets BodyTemplate field to given value.

### HasBodyTemplate

`func (o *RespEmailTemplateVersionRow) HasBodyTemplate() bool`

HasBodyTemplate returns a boolean if a field has been set.

### GetContentType

`func (o *RespEmailTemplateVersionRow) GetContentType() string`

GetContentType returns the ContentType field if non-nil, zero value otherwise.

### GetContentTypeOk

`func (o *RespEmailTemplateVersionRow) GetContentTypeOk() (*string, bool)`

GetContentTypeOk returns a tuple with the ContentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentType

`func (o *RespEmailTemplateVersionRow) SetContentType(v string)`

SetContentType sets ContentType field to given value.

### HasContentType

`func (o *RespEmailTemplateVersionRow) HasContentType() bool`

HasContentType returns a boolean if a field has been set.

### GetCreatedById

`func (o *RespEmailTemplateVersionRow) GetCreatedById() string`

GetCreatedById returns the CreatedById field if non-nil, zero value otherwise.

### GetCreatedByIdOk

`func (o *RespEmailTemplateVersionRow) GetCreatedByIdOk() (*string, bool)`

GetCreatedByIdOk returns a tuple with the CreatedById field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedById

`func (o *RespEmailTemplateVersionRow) SetCreatedById(v string)`

SetCreatedById sets CreatedById field to given value.

### HasCreatedById

`func (o *RespEmailTemplateVersionRow) HasCreatedById() bool`

HasCreatedById returns a boolean if a field has been set.

### GetCreatedByName

`func (o *RespEmailTemplateVersionRow) GetCreatedByName() string`

GetCreatedByName returns the CreatedByName field if non-nil, zero value otherwise.

### GetCreatedByNameOk

`func (o *RespEmailTemplateVersionRow) GetCreatedByNameOk() (*string, bool)`

GetCreatedByNameOk returns a tuple with the CreatedByName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedByName

`func (o *RespEmailTemplateVersionRow) SetCreatedByName(v string)`

SetCreatedByName sets CreatedByName field to given value.

### HasCreatedByName

`func (o *RespEmailTemplateVersionRow) HasCreatedByName() bool`

HasCreatedByName returns a boolean if a field has been set.

### GetCreatedAt

`func (o *RespEmailTemplateVersionRow) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *RespEmailTemplateVersionRow) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *RespEmailTemplateVersionRow) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *RespEmailTemplateVersionRow) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


