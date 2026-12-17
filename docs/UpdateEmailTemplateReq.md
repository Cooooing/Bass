# UpdateEmailTemplateReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RuleId** | Pointer to **string** | 规则 ID。 | [optional] 
**SubjectTemplate** | Pointer to **string** | 邮件主题模板。 | [optional] 
**BodyTemplate** | Pointer to **string** | 邮件正文模板。 | [optional] 
**ContentType** | Pointer to **string** | 邮件正文类型。 | [optional] 

## Methods

### NewUpdateEmailTemplateReq

`func NewUpdateEmailTemplateReq() *UpdateEmailTemplateReq`

NewUpdateEmailTemplateReq instantiates a new UpdateEmailTemplateReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateEmailTemplateReqWithDefaults

`func NewUpdateEmailTemplateReqWithDefaults() *UpdateEmailTemplateReq`

NewUpdateEmailTemplateReqWithDefaults instantiates a new UpdateEmailTemplateReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRuleId

`func (o *UpdateEmailTemplateReq) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *UpdateEmailTemplateReq) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *UpdateEmailTemplateReq) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.

### HasRuleId

`func (o *UpdateEmailTemplateReq) HasRuleId() bool`

HasRuleId returns a boolean if a field has been set.

### GetSubjectTemplate

`func (o *UpdateEmailTemplateReq) GetSubjectTemplate() string`

GetSubjectTemplate returns the SubjectTemplate field if non-nil, zero value otherwise.

### GetSubjectTemplateOk

`func (o *UpdateEmailTemplateReq) GetSubjectTemplateOk() (*string, bool)`

GetSubjectTemplateOk returns a tuple with the SubjectTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectTemplate

`func (o *UpdateEmailTemplateReq) SetSubjectTemplate(v string)`

SetSubjectTemplate sets SubjectTemplate field to given value.

### HasSubjectTemplate

`func (o *UpdateEmailTemplateReq) HasSubjectTemplate() bool`

HasSubjectTemplate returns a boolean if a field has been set.

### GetBodyTemplate

`func (o *UpdateEmailTemplateReq) GetBodyTemplate() string`

GetBodyTemplate returns the BodyTemplate field if non-nil, zero value otherwise.

### GetBodyTemplateOk

`func (o *UpdateEmailTemplateReq) GetBodyTemplateOk() (*string, bool)`

GetBodyTemplateOk returns a tuple with the BodyTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBodyTemplate

`func (o *UpdateEmailTemplateReq) SetBodyTemplate(v string)`

SetBodyTemplate sets BodyTemplate field to given value.

### HasBodyTemplate

`func (o *UpdateEmailTemplateReq) HasBodyTemplate() bool`

HasBodyTemplate returns a boolean if a field has been set.

### GetContentType

`func (o *UpdateEmailTemplateReq) GetContentType() string`

GetContentType returns the ContentType field if non-nil, zero value otherwise.

### GetContentTypeOk

`func (o *UpdateEmailTemplateReq) GetContentTypeOk() (*string, bool)`

GetContentTypeOk returns a tuple with the ContentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentType

`func (o *UpdateEmailTemplateReq) SetContentType(v string)`

SetContentType sets ContentType field to given value.

### HasContentType

`func (o *UpdateEmailTemplateReq) HasContentType() bool`

HasContentType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


