# NotificationEmailAnnouncementQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Subject** | Pointer to **string** | 主题包含的文字。 | [optional] 
**IsGlobal** | Pointer to **bool** | 是否面向所有正常账号。 | [optional] 
**ScheduledAtRange** | Pointer to [**TimeRange**](TimeRange.md) | 计划发送时间范围。 | [optional] 
**CreatedAtRange** | Pointer to [**TimeRange**](TimeRange.md) | 创建时间范围。 | [optional] 

## Methods

### NewNotificationEmailAnnouncementQuery

`func NewNotificationEmailAnnouncementQuery() *NotificationEmailAnnouncementQuery`

NewNotificationEmailAnnouncementQuery instantiates a new NotificationEmailAnnouncementQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNotificationEmailAnnouncementQueryWithDefaults

`func NewNotificationEmailAnnouncementQueryWithDefaults() *NotificationEmailAnnouncementQuery`

NewNotificationEmailAnnouncementQueryWithDefaults instantiates a new NotificationEmailAnnouncementQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSubject

`func (o *NotificationEmailAnnouncementQuery) GetSubject() string`

GetSubject returns the Subject field if non-nil, zero value otherwise.

### GetSubjectOk

`func (o *NotificationEmailAnnouncementQuery) GetSubjectOk() (*string, bool)`

GetSubjectOk returns a tuple with the Subject field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubject

`func (o *NotificationEmailAnnouncementQuery) SetSubject(v string)`

SetSubject sets Subject field to given value.

### HasSubject

`func (o *NotificationEmailAnnouncementQuery) HasSubject() bool`

HasSubject returns a boolean if a field has been set.

### GetIsGlobal

`func (o *NotificationEmailAnnouncementQuery) GetIsGlobal() bool`

GetIsGlobal returns the IsGlobal field if non-nil, zero value otherwise.

### GetIsGlobalOk

`func (o *NotificationEmailAnnouncementQuery) GetIsGlobalOk() (*bool, bool)`

GetIsGlobalOk returns a tuple with the IsGlobal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsGlobal

`func (o *NotificationEmailAnnouncementQuery) SetIsGlobal(v bool)`

SetIsGlobal sets IsGlobal field to given value.

### HasIsGlobal

`func (o *NotificationEmailAnnouncementQuery) HasIsGlobal() bool`

HasIsGlobal returns a boolean if a field has been set.

### GetScheduledAtRange

`func (o *NotificationEmailAnnouncementQuery) GetScheduledAtRange() TimeRange`

GetScheduledAtRange returns the ScheduledAtRange field if non-nil, zero value otherwise.

### GetScheduledAtRangeOk

`func (o *NotificationEmailAnnouncementQuery) GetScheduledAtRangeOk() (*TimeRange, bool)`

GetScheduledAtRangeOk returns a tuple with the ScheduledAtRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledAtRange

`func (o *NotificationEmailAnnouncementQuery) SetScheduledAtRange(v TimeRange)`

SetScheduledAtRange sets ScheduledAtRange field to given value.

### HasScheduledAtRange

`func (o *NotificationEmailAnnouncementQuery) HasScheduledAtRange() bool`

HasScheduledAtRange returns a boolean if a field has been set.

### GetCreatedAtRange

`func (o *NotificationEmailAnnouncementQuery) GetCreatedAtRange() TimeRange`

GetCreatedAtRange returns the CreatedAtRange field if non-nil, zero value otherwise.

### GetCreatedAtRangeOk

`func (o *NotificationEmailAnnouncementQuery) GetCreatedAtRangeOk() (*TimeRange, bool)`

GetCreatedAtRangeOk returns a tuple with the CreatedAtRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAtRange

`func (o *NotificationEmailAnnouncementQuery) SetCreatedAtRange(v TimeRange)`

SetCreatedAtRange sets CreatedAtRange field to given value.

### HasCreatedAtRange

`func (o *NotificationEmailAnnouncementQuery) HasCreatedAtRange() bool`

HasCreatedAtRange returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


