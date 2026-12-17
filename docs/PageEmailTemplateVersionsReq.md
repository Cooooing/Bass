# PageEmailTemplateVersionsReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RuleId** | Pointer to **string** | 规则 ID。 | [optional] 
**Page** | Pointer to [**PageReq**](PageReq.md) | 分页参数。 | [optional] 

## Methods

### NewPageEmailTemplateVersionsReq

`func NewPageEmailTemplateVersionsReq() *PageEmailTemplateVersionsReq`

NewPageEmailTemplateVersionsReq instantiates a new PageEmailTemplateVersionsReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageEmailTemplateVersionsReqWithDefaults

`func NewPageEmailTemplateVersionsReqWithDefaults() *PageEmailTemplateVersionsReq`

NewPageEmailTemplateVersionsReqWithDefaults instantiates a new PageEmailTemplateVersionsReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRuleId

`func (o *PageEmailTemplateVersionsReq) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *PageEmailTemplateVersionsReq) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *PageEmailTemplateVersionsReq) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.

### HasRuleId

`func (o *PageEmailTemplateVersionsReq) HasRuleId() bool`

HasRuleId returns a boolean if a field has been set.

### GetPage

`func (o *PageEmailTemplateVersionsReq) GetPage() PageReq`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PageEmailTemplateVersionsReq) GetPageOk() (*PageReq, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PageEmailTemplateVersionsReq) SetPage(v PageReq)`

SetPage sets Page field to given value.

### HasPage

`func (o *PageEmailTemplateVersionsReq) HasPage() bool`

HasPage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


