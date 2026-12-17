# PageLarkWebhookNotificationRulesReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Page** | Pointer to [**PageReq**](PageReq.md) | 分页参数。 | [optional] 
**NotificationType** | Pointer to **string** | 通知类型筛选值。 | [optional] 
**Language** | Pointer to **string** | 通知语言筛选值。 | [optional] 
**Enabled** | Pointer to **bool** | 是否启用。 | [optional] 

## Methods

### NewPageLarkWebhookNotificationRulesReq

`func NewPageLarkWebhookNotificationRulesReq() *PageLarkWebhookNotificationRulesReq`

NewPageLarkWebhookNotificationRulesReq instantiates a new PageLarkWebhookNotificationRulesReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageLarkWebhookNotificationRulesReqWithDefaults

`func NewPageLarkWebhookNotificationRulesReqWithDefaults() *PageLarkWebhookNotificationRulesReq`

NewPageLarkWebhookNotificationRulesReqWithDefaults instantiates a new PageLarkWebhookNotificationRulesReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPage

`func (o *PageLarkWebhookNotificationRulesReq) GetPage() PageReq`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PageLarkWebhookNotificationRulesReq) GetPageOk() (*PageReq, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PageLarkWebhookNotificationRulesReq) SetPage(v PageReq)`

SetPage sets Page field to given value.

### HasPage

`func (o *PageLarkWebhookNotificationRulesReq) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetNotificationType

`func (o *PageLarkWebhookNotificationRulesReq) GetNotificationType() string`

GetNotificationType returns the NotificationType field if non-nil, zero value otherwise.

### GetNotificationTypeOk

`func (o *PageLarkWebhookNotificationRulesReq) GetNotificationTypeOk() (*string, bool)`

GetNotificationTypeOk returns a tuple with the NotificationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationType

`func (o *PageLarkWebhookNotificationRulesReq) SetNotificationType(v string)`

SetNotificationType sets NotificationType field to given value.

### HasNotificationType

`func (o *PageLarkWebhookNotificationRulesReq) HasNotificationType() bool`

HasNotificationType returns a boolean if a field has been set.

### GetLanguage

`func (o *PageLarkWebhookNotificationRulesReq) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *PageLarkWebhookNotificationRulesReq) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *PageLarkWebhookNotificationRulesReq) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *PageLarkWebhookNotificationRulesReq) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.

### GetEnabled

`func (o *PageLarkWebhookNotificationRulesReq) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *PageLarkWebhookNotificationRulesReq) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *PageLarkWebhookNotificationRulesReq) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *PageLarkWebhookNotificationRulesReq) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


