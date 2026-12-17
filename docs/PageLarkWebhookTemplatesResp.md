# PageLarkWebhookTemplatesResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Rows** | Pointer to [**[]RespLarkWebhookTemplateRow**](RespLarkWebhookTemplateRow.md) | 模板列表。 | [optional] 
**Page** | Pointer to [**PageResp**](PageResp.md) | 分页信息。 | [optional] 

## Methods

### NewPageLarkWebhookTemplatesResp

`func NewPageLarkWebhookTemplatesResp() *PageLarkWebhookTemplatesResp`

NewPageLarkWebhookTemplatesResp instantiates a new PageLarkWebhookTemplatesResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageLarkWebhookTemplatesRespWithDefaults

`func NewPageLarkWebhookTemplatesRespWithDefaults() *PageLarkWebhookTemplatesResp`

NewPageLarkWebhookTemplatesRespWithDefaults instantiates a new PageLarkWebhookTemplatesResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRows

`func (o *PageLarkWebhookTemplatesResp) GetRows() []RespLarkWebhookTemplateRow`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *PageLarkWebhookTemplatesResp) GetRowsOk() (*[]RespLarkWebhookTemplateRow, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *PageLarkWebhookTemplatesResp) SetRows(v []RespLarkWebhookTemplateRow)`

SetRows sets Rows field to given value.

### HasRows

`func (o *PageLarkWebhookTemplatesResp) HasRows() bool`

HasRows returns a boolean if a field has been set.

### GetPage

`func (o *PageLarkWebhookTemplatesResp) GetPage() PageResp`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PageLarkWebhookTemplatesResp) GetPageOk() (*PageResp, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PageLarkWebhookTemplatesResp) SetPage(v PageResp)`

SetPage sets Page field to given value.

### HasPage

`func (o *PageLarkWebhookTemplatesResp) HasPage() bool`

HasPage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


