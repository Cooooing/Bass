# PageTencentSMSTemplatesReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Page** | Pointer to [**PageReq**](PageReq.md) | 分页参数。 | [optional] 
**NotificationType** | Pointer to **string** | 通知类型筛选值。 | [optional] 
**Language** | Pointer to **string** | 模板语言筛选值。 | [optional] 

## Methods

### NewPageTencentSMSTemplatesReq

`func NewPageTencentSMSTemplatesReq() *PageTencentSMSTemplatesReq`

NewPageTencentSMSTemplatesReq instantiates a new PageTencentSMSTemplatesReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageTencentSMSTemplatesReqWithDefaults

`func NewPageTencentSMSTemplatesReqWithDefaults() *PageTencentSMSTemplatesReq`

NewPageTencentSMSTemplatesReqWithDefaults instantiates a new PageTencentSMSTemplatesReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPage

`func (o *PageTencentSMSTemplatesReq) GetPage() PageReq`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PageTencentSMSTemplatesReq) GetPageOk() (*PageReq, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PageTencentSMSTemplatesReq) SetPage(v PageReq)`

SetPage sets Page field to given value.

### HasPage

`func (o *PageTencentSMSTemplatesReq) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetNotificationType

`func (o *PageTencentSMSTemplatesReq) GetNotificationType() string`

GetNotificationType returns the NotificationType field if non-nil, zero value otherwise.

### GetNotificationTypeOk

`func (o *PageTencentSMSTemplatesReq) GetNotificationTypeOk() (*string, bool)`

GetNotificationTypeOk returns a tuple with the NotificationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationType

`func (o *PageTencentSMSTemplatesReq) SetNotificationType(v string)`

SetNotificationType sets NotificationType field to given value.

### HasNotificationType

`func (o *PageTencentSMSTemplatesReq) HasNotificationType() bool`

HasNotificationType returns a boolean if a field has been set.

### GetLanguage

`func (o *PageTencentSMSTemplatesReq) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *PageTencentSMSTemplatesReq) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *PageTencentSMSTemplatesReq) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *PageTencentSMSTemplatesReq) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


