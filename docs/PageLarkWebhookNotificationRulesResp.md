# PageLarkWebhookNotificationRulesResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Rows** | Pointer to [**[]NotificationRuleRow**](NotificationRuleRow.md) | 规则列表。 | [optional] 
**Page** | Pointer to [**PageResp**](PageResp.md) | 分页信息。 | [optional] 

## Methods

### NewPageLarkWebhookNotificationRulesResp

`func NewPageLarkWebhookNotificationRulesResp() *PageLarkWebhookNotificationRulesResp`

NewPageLarkWebhookNotificationRulesResp instantiates a new PageLarkWebhookNotificationRulesResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageLarkWebhookNotificationRulesRespWithDefaults

`func NewPageLarkWebhookNotificationRulesRespWithDefaults() *PageLarkWebhookNotificationRulesResp`

NewPageLarkWebhookNotificationRulesRespWithDefaults instantiates a new PageLarkWebhookNotificationRulesResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRows

`func (o *PageLarkWebhookNotificationRulesResp) GetRows() []NotificationRuleRow`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *PageLarkWebhookNotificationRulesResp) GetRowsOk() (*[]NotificationRuleRow, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *PageLarkWebhookNotificationRulesResp) SetRows(v []NotificationRuleRow)`

SetRows sets Rows field to given value.

### HasRows

`func (o *PageLarkWebhookNotificationRulesResp) HasRows() bool`

HasRows returns a boolean if a field has been set.

### GetPage

`func (o *PageLarkWebhookNotificationRulesResp) GetPage() PageResp`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PageLarkWebhookNotificationRulesResp) GetPageOk() (*PageResp, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PageLarkWebhookNotificationRulesResp) SetPage(v PageResp)`

SetPage sets Page field to given value.

### HasPage

`func (o *PageLarkWebhookNotificationRulesResp) HasPage() bool`

HasPage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


