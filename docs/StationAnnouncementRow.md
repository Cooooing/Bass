# StationAnnouncementRow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | 公告 ID。 | [optional] 
**IsGlobal** | Pointer to **bool** | 是否面向所有正常账号。 | [optional] 
**UserIds** | Pointer to **[]string** | 定向公告用户 ID。 | [optional] 
**Title** | Pointer to **string** | 公告标题。 | [optional] 
**Content** | Pointer to **string** | 公告 Markdown 正文。 | [optional] 
**ScheduledAt** | Pointer to **time.Time** | 计划发送时间。 | [optional] 
**CreatedById** | Pointer to **string** | 创建人用户 ID。 | [optional] 
**CreatedByName** | Pointer to **string** | 创建人用户名。 | [optional] 
**CreatedAt** | Pointer to **time.Time** | 创建时间。 | [optional] 
**Recipients** | Pointer to [**[]StationAnnouncementRecipient**](StationAnnouncementRecipient.md) | 定向公告收件人详情。 | [optional] 

## Methods

### NewStationAnnouncementRow

`func NewStationAnnouncementRow() *StationAnnouncementRow`

NewStationAnnouncementRow instantiates a new StationAnnouncementRow object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStationAnnouncementRowWithDefaults

`func NewStationAnnouncementRowWithDefaults() *StationAnnouncementRow`

NewStationAnnouncementRowWithDefaults instantiates a new StationAnnouncementRow object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *StationAnnouncementRow) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *StationAnnouncementRow) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *StationAnnouncementRow) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *StationAnnouncementRow) HasId() bool`

HasId returns a boolean if a field has been set.

### GetIsGlobal

`func (o *StationAnnouncementRow) GetIsGlobal() bool`

GetIsGlobal returns the IsGlobal field if non-nil, zero value otherwise.

### GetIsGlobalOk

`func (o *StationAnnouncementRow) GetIsGlobalOk() (*bool, bool)`

GetIsGlobalOk returns a tuple with the IsGlobal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsGlobal

`func (o *StationAnnouncementRow) SetIsGlobal(v bool)`

SetIsGlobal sets IsGlobal field to given value.

### HasIsGlobal

`func (o *StationAnnouncementRow) HasIsGlobal() bool`

HasIsGlobal returns a boolean if a field has been set.

### GetUserIds

`func (o *StationAnnouncementRow) GetUserIds() []string`

GetUserIds returns the UserIds field if non-nil, zero value otherwise.

### GetUserIdsOk

`func (o *StationAnnouncementRow) GetUserIdsOk() (*[]string, bool)`

GetUserIdsOk returns a tuple with the UserIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserIds

`func (o *StationAnnouncementRow) SetUserIds(v []string)`

SetUserIds sets UserIds field to given value.

### HasUserIds

`func (o *StationAnnouncementRow) HasUserIds() bool`

HasUserIds returns a boolean if a field has been set.

### GetTitle

`func (o *StationAnnouncementRow) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *StationAnnouncementRow) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *StationAnnouncementRow) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *StationAnnouncementRow) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetContent

`func (o *StationAnnouncementRow) GetContent() string`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *StationAnnouncementRow) GetContentOk() (*string, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *StationAnnouncementRow) SetContent(v string)`

SetContent sets Content field to given value.

### HasContent

`func (o *StationAnnouncementRow) HasContent() bool`

HasContent returns a boolean if a field has been set.

### GetScheduledAt

`func (o *StationAnnouncementRow) GetScheduledAt() time.Time`

GetScheduledAt returns the ScheduledAt field if non-nil, zero value otherwise.

### GetScheduledAtOk

`func (o *StationAnnouncementRow) GetScheduledAtOk() (*time.Time, bool)`

GetScheduledAtOk returns a tuple with the ScheduledAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledAt

`func (o *StationAnnouncementRow) SetScheduledAt(v time.Time)`

SetScheduledAt sets ScheduledAt field to given value.

### HasScheduledAt

`func (o *StationAnnouncementRow) HasScheduledAt() bool`

HasScheduledAt returns a boolean if a field has been set.

### GetCreatedById

`func (o *StationAnnouncementRow) GetCreatedById() string`

GetCreatedById returns the CreatedById field if non-nil, zero value otherwise.

### GetCreatedByIdOk

`func (o *StationAnnouncementRow) GetCreatedByIdOk() (*string, bool)`

GetCreatedByIdOk returns a tuple with the CreatedById field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedById

`func (o *StationAnnouncementRow) SetCreatedById(v string)`

SetCreatedById sets CreatedById field to given value.

### HasCreatedById

`func (o *StationAnnouncementRow) HasCreatedById() bool`

HasCreatedById returns a boolean if a field has been set.

### GetCreatedByName

`func (o *StationAnnouncementRow) GetCreatedByName() string`

GetCreatedByName returns the CreatedByName field if non-nil, zero value otherwise.

### GetCreatedByNameOk

`func (o *StationAnnouncementRow) GetCreatedByNameOk() (*string, bool)`

GetCreatedByNameOk returns a tuple with the CreatedByName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedByName

`func (o *StationAnnouncementRow) SetCreatedByName(v string)`

SetCreatedByName sets CreatedByName field to given value.

### HasCreatedByName

`func (o *StationAnnouncementRow) HasCreatedByName() bool`

HasCreatedByName returns a boolean if a field has been set.

### GetCreatedAt

`func (o *StationAnnouncementRow) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *StationAnnouncementRow) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *StationAnnouncementRow) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *StationAnnouncementRow) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetRecipients

`func (o *StationAnnouncementRow) GetRecipients() []StationAnnouncementRecipient`

GetRecipients returns the Recipients field if non-nil, zero value otherwise.

### GetRecipientsOk

`func (o *StationAnnouncementRow) GetRecipientsOk() (*[]StationAnnouncementRecipient, bool)`

GetRecipientsOk returns a tuple with the Recipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecipients

`func (o *StationAnnouncementRow) SetRecipients(v []StationAnnouncementRecipient)`

SetRecipients sets Recipients field to given value.

### HasRecipients

`func (o *StationAnnouncementRow) HasRecipients() bool`

HasRecipients returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


