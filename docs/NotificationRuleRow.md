# NotificationRuleRow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | 规则 ID。 | [optional] 
**NotificationType** | Pointer to **string** | 通知类型。 | [optional] 
**Channel** | Pointer to **string** | 通知通道。 | [optional] 
**Language** | Pointer to **string** | 通知语言。 | [optional] 
**Enabled** | Pointer to **bool** | 是否启用。 | [optional] 
**CreatedById** | Pointer to **string** | 创建人用户 ID。 | [optional] 
**CreatedByName** | Pointer to **string** | 创建人用户名。 | [optional] 
**CreatedAt** | Pointer to **time.Time** | 创建时间。 | [optional] 
**UpdatedById** | Pointer to **string** | 更新人用户 ID。 | [optional] 
**UpdatedByName** | Pointer to **string** | 更新人用户名。 | [optional] 
**UpdatedAt** | Pointer to **time.Time** | 更新时间。 | [optional] 

## Methods

### NewNotificationRuleRow

`func NewNotificationRuleRow() *NotificationRuleRow`

NewNotificationRuleRow instantiates a new NotificationRuleRow object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNotificationRuleRowWithDefaults

`func NewNotificationRuleRowWithDefaults() *NotificationRuleRow`

NewNotificationRuleRowWithDefaults instantiates a new NotificationRuleRow object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *NotificationRuleRow) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *NotificationRuleRow) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *NotificationRuleRow) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *NotificationRuleRow) HasId() bool`

HasId returns a boolean if a field has been set.

### GetNotificationType

`func (o *NotificationRuleRow) GetNotificationType() string`

GetNotificationType returns the NotificationType field if non-nil, zero value otherwise.

### GetNotificationTypeOk

`func (o *NotificationRuleRow) GetNotificationTypeOk() (*string, bool)`

GetNotificationTypeOk returns a tuple with the NotificationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationType

`func (o *NotificationRuleRow) SetNotificationType(v string)`

SetNotificationType sets NotificationType field to given value.

### HasNotificationType

`func (o *NotificationRuleRow) HasNotificationType() bool`

HasNotificationType returns a boolean if a field has been set.

### GetChannel

`func (o *NotificationRuleRow) GetChannel() string`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *NotificationRuleRow) GetChannelOk() (*string, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *NotificationRuleRow) SetChannel(v string)`

SetChannel sets Channel field to given value.

### HasChannel

`func (o *NotificationRuleRow) HasChannel() bool`

HasChannel returns a boolean if a field has been set.

### GetLanguage

`func (o *NotificationRuleRow) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *NotificationRuleRow) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *NotificationRuleRow) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *NotificationRuleRow) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.

### GetEnabled

`func (o *NotificationRuleRow) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *NotificationRuleRow) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *NotificationRuleRow) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *NotificationRuleRow) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetCreatedById

`func (o *NotificationRuleRow) GetCreatedById() string`

GetCreatedById returns the CreatedById field if non-nil, zero value otherwise.

### GetCreatedByIdOk

`func (o *NotificationRuleRow) GetCreatedByIdOk() (*string, bool)`

GetCreatedByIdOk returns a tuple with the CreatedById field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedById

`func (o *NotificationRuleRow) SetCreatedById(v string)`

SetCreatedById sets CreatedById field to given value.

### HasCreatedById

`func (o *NotificationRuleRow) HasCreatedById() bool`

HasCreatedById returns a boolean if a field has been set.

### GetCreatedByName

`func (o *NotificationRuleRow) GetCreatedByName() string`

GetCreatedByName returns the CreatedByName field if non-nil, zero value otherwise.

### GetCreatedByNameOk

`func (o *NotificationRuleRow) GetCreatedByNameOk() (*string, bool)`

GetCreatedByNameOk returns a tuple with the CreatedByName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedByName

`func (o *NotificationRuleRow) SetCreatedByName(v string)`

SetCreatedByName sets CreatedByName field to given value.

### HasCreatedByName

`func (o *NotificationRuleRow) HasCreatedByName() bool`

HasCreatedByName returns a boolean if a field has been set.

### GetCreatedAt

`func (o *NotificationRuleRow) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *NotificationRuleRow) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *NotificationRuleRow) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *NotificationRuleRow) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetUpdatedById

`func (o *NotificationRuleRow) GetUpdatedById() string`

GetUpdatedById returns the UpdatedById field if non-nil, zero value otherwise.

### GetUpdatedByIdOk

`func (o *NotificationRuleRow) GetUpdatedByIdOk() (*string, bool)`

GetUpdatedByIdOk returns a tuple with the UpdatedById field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedById

`func (o *NotificationRuleRow) SetUpdatedById(v string)`

SetUpdatedById sets UpdatedById field to given value.

### HasUpdatedById

`func (o *NotificationRuleRow) HasUpdatedById() bool`

HasUpdatedById returns a boolean if a field has been set.

### GetUpdatedByName

`func (o *NotificationRuleRow) GetUpdatedByName() string`

GetUpdatedByName returns the UpdatedByName field if non-nil, zero value otherwise.

### GetUpdatedByNameOk

`func (o *NotificationRuleRow) GetUpdatedByNameOk() (*string, bool)`

GetUpdatedByNameOk returns a tuple with the UpdatedByName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedByName

`func (o *NotificationRuleRow) SetUpdatedByName(v string)`

SetUpdatedByName sets UpdatedByName field to given value.

### HasUpdatedByName

`func (o *NotificationRuleRow) HasUpdatedByName() bool`

HasUpdatedByName returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *NotificationRuleRow) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *NotificationRuleRow) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *NotificationRuleRow) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *NotificationRuleRow) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


