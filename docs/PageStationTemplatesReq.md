# PageStationTemplatesReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Page** | Pointer to [**PageReq**](PageReq.md) | 分页参数。 | [optional] 
**NotificationType** | Pointer to **string** | 通知类型筛选值。 | [optional] 
**Language** | Pointer to **string** | 模板语言筛选值。 | [optional] 

## Methods

### NewPageStationTemplatesReq

`func NewPageStationTemplatesReq() *PageStationTemplatesReq`

NewPageStationTemplatesReq instantiates a new PageStationTemplatesReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageStationTemplatesReqWithDefaults

`func NewPageStationTemplatesReqWithDefaults() *PageStationTemplatesReq`

NewPageStationTemplatesReqWithDefaults instantiates a new PageStationTemplatesReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPage

`func (o *PageStationTemplatesReq) GetPage() PageReq`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PageStationTemplatesReq) GetPageOk() (*PageReq, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PageStationTemplatesReq) SetPage(v PageReq)`

SetPage sets Page field to given value.

### HasPage

`func (o *PageStationTemplatesReq) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetNotificationType

`func (o *PageStationTemplatesReq) GetNotificationType() string`

GetNotificationType returns the NotificationType field if non-nil, zero value otherwise.

### GetNotificationTypeOk

`func (o *PageStationTemplatesReq) GetNotificationTypeOk() (*string, bool)`

GetNotificationTypeOk returns a tuple with the NotificationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationType

`func (o *PageStationTemplatesReq) SetNotificationType(v string)`

SetNotificationType sets NotificationType field to given value.

### HasNotificationType

`func (o *PageStationTemplatesReq) HasNotificationType() bool`

HasNotificationType returns a boolean if a field has been set.

### GetLanguage

`func (o *PageStationTemplatesReq) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *PageStationTemplatesReq) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *PageStationTemplatesReq) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *PageStationTemplatesReq) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


