# NotificationEmailAnnouncementRow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | 公告 ID。 | [optional] 
**IsGlobal** | Pointer to **bool** | 是否面向所有正常账号。 | [optional] 
**UserIds** | Pointer to **[]string** | 定向收件人用户 ID。 | [optional] 
**Subject** | Pointer to **string** | 邮件主题。 | [optional] 
**HtmlBody** | Pointer to **string** | HTML 正文。 | [optional] 
**ScheduledAt** | Pointer to **time.Time** | 计划发送时间。 | [optional] 
**CreatedById** | Pointer to **string** | 创建人用户 ID。 | [optional] 
**CreatedByName** | Pointer to **string** | 创建人用户名。 | [optional] 
**CreatedAt** | Pointer to **time.Time** | 创建时间。 | [optional] 
**Recipients** | Pointer to [**[]NotificationEmailAnnouncementRecipient**](NotificationEmailAnnouncementRecipient.md) | 定向收件人详情。 | [optional] 

## Methods

### NewNotificationEmailAnnouncementRow

`func NewNotificationEmailAnnouncementRow() *NotificationEmailAnnouncementRow`

NewNotificationEmailAnnouncementRow instantiates a new NotificationEmailAnnouncementRow object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNotificationEmailAnnouncementRowWithDefaults

`func NewNotificationEmailAnnouncementRowWithDefaults() *NotificationEmailAnnouncementRow`

NewNotificationEmailAnnouncementRowWithDefaults instantiates a new NotificationEmailAnnouncementRow object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *NotificationEmailAnnouncementRow) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *NotificationEmailAnnouncementRow) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *NotificationEmailAnnouncementRow) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *NotificationEmailAnnouncementRow) HasId() bool`

HasId returns a boolean if a field has been set.

### GetIsGlobal

`func (o *NotificationEmailAnnouncementRow) GetIsGlobal() bool`

GetIsGlobal returns the IsGlobal field if non-nil, zero value otherwise.

### GetIsGlobalOk

`func (o *NotificationEmailAnnouncementRow) GetIsGlobalOk() (*bool, bool)`

GetIsGlobalOk returns a tuple with the IsGlobal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsGlobal

`func (o *NotificationEmailAnnouncementRow) SetIsGlobal(v bool)`

SetIsGlobal sets IsGlobal field to given value.

### HasIsGlobal

`func (o *NotificationEmailAnnouncementRow) HasIsGlobal() bool`

HasIsGlobal returns a boolean if a field has been set.

### GetUserIds

`func (o *NotificationEmailAnnouncementRow) GetUserIds() []string`

GetUserIds returns the UserIds field if non-nil, zero value otherwise.

### GetUserIdsOk

`func (o *NotificationEmailAnnouncementRow) GetUserIdsOk() (*[]string, bool)`

GetUserIdsOk returns a tuple with the UserIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserIds

`func (o *NotificationEmailAnnouncementRow) SetUserIds(v []string)`

SetUserIds sets UserIds field to given value.

### HasUserIds

`func (o *NotificationEmailAnnouncementRow) HasUserIds() bool`

HasUserIds returns a boolean if a field has been set.

### GetSubject

`func (o *NotificationEmailAnnouncementRow) GetSubject() string`

GetSubject returns the Subject field if non-nil, zero value otherwise.

### GetSubjectOk

`func (o *NotificationEmailAnnouncementRow) GetSubjectOk() (*string, bool)`

GetSubjectOk returns a tuple with the Subject field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubject

`func (o *NotificationEmailAnnouncementRow) SetSubject(v string)`

SetSubject sets Subject field to given value.

### HasSubject

`func (o *NotificationEmailAnnouncementRow) HasSubject() bool`

HasSubject returns a boolean if a field has been set.

### GetHtmlBody

`func (o *NotificationEmailAnnouncementRow) GetHtmlBody() string`

GetHtmlBody returns the HtmlBody field if non-nil, zero value otherwise.

### GetHtmlBodyOk

`func (o *NotificationEmailAnnouncementRow) GetHtmlBodyOk() (*string, bool)`

GetHtmlBodyOk returns a tuple with the HtmlBody field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHtmlBody

`func (o *NotificationEmailAnnouncementRow) SetHtmlBody(v string)`

SetHtmlBody sets HtmlBody field to given value.

### HasHtmlBody

`func (o *NotificationEmailAnnouncementRow) HasHtmlBody() bool`

HasHtmlBody returns a boolean if a field has been set.

### GetScheduledAt

`func (o *NotificationEmailAnnouncementRow) GetScheduledAt() time.Time`

GetScheduledAt returns the ScheduledAt field if non-nil, zero value otherwise.

### GetScheduledAtOk

`func (o *NotificationEmailAnnouncementRow) GetScheduledAtOk() (*time.Time, bool)`

GetScheduledAtOk returns a tuple with the ScheduledAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledAt

`func (o *NotificationEmailAnnouncementRow) SetScheduledAt(v time.Time)`

SetScheduledAt sets ScheduledAt field to given value.

### HasScheduledAt

`func (o *NotificationEmailAnnouncementRow) HasScheduledAt() bool`

HasScheduledAt returns a boolean if a field has been set.

### GetCreatedById

`func (o *NotificationEmailAnnouncementRow) GetCreatedById() string`

GetCreatedById returns the CreatedById field if non-nil, zero value otherwise.

### GetCreatedByIdOk

`func (o *NotificationEmailAnnouncementRow) GetCreatedByIdOk() (*string, bool)`

GetCreatedByIdOk returns a tuple with the CreatedById field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedById

`func (o *NotificationEmailAnnouncementRow) SetCreatedById(v string)`

SetCreatedById sets CreatedById field to given value.

### HasCreatedById

`func (o *NotificationEmailAnnouncementRow) HasCreatedById() bool`

HasCreatedById returns a boolean if a field has been set.

### GetCreatedByName

`func (o *NotificationEmailAnnouncementRow) GetCreatedByName() string`

GetCreatedByName returns the CreatedByName field if non-nil, zero value otherwise.

### GetCreatedByNameOk

`func (o *NotificationEmailAnnouncementRow) GetCreatedByNameOk() (*string, bool)`

GetCreatedByNameOk returns a tuple with the CreatedByName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedByName

`func (o *NotificationEmailAnnouncementRow) SetCreatedByName(v string)`

SetCreatedByName sets CreatedByName field to given value.

### HasCreatedByName

`func (o *NotificationEmailAnnouncementRow) HasCreatedByName() bool`

HasCreatedByName returns a boolean if a field has been set.

### GetCreatedAt

`func (o *NotificationEmailAnnouncementRow) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *NotificationEmailAnnouncementRow) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *NotificationEmailAnnouncementRow) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *NotificationEmailAnnouncementRow) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetRecipients

`func (o *NotificationEmailAnnouncementRow) GetRecipients() []NotificationEmailAnnouncementRecipient`

GetRecipients returns the Recipients field if non-nil, zero value otherwise.

### GetRecipientsOk

`func (o *NotificationEmailAnnouncementRow) GetRecipientsOk() (*[]NotificationEmailAnnouncementRecipient, bool)`

GetRecipientsOk returns a tuple with the Recipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecipients

`func (o *NotificationEmailAnnouncementRow) SetRecipients(v []NotificationEmailAnnouncementRecipient)`

SetRecipients sets Recipients field to given value.

### HasRecipients

`func (o *NotificationEmailAnnouncementRow) HasRecipients() bool`

HasRecipients returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


