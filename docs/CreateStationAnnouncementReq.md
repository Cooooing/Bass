# CreateStationAnnouncementReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IsGlobal** | Pointer to **bool** | 是否发送给所有正常账号。 | [optional] 
**UserIds** | Pointer to **[]string** | 定向收件人用户 ID。 | [optional] 
**Title** | Pointer to **string** | 公告标题。 | [optional] 
**Content** | Pointer to **string** | 公告 Markdown 正文。 | [optional] 
**ScheduledAt** | Pointer to **time.Time** | 计划发送时间；未设置时立即发送。 | [optional] 

## Methods

### NewCreateStationAnnouncementReq

`func NewCreateStationAnnouncementReq() *CreateStationAnnouncementReq`

NewCreateStationAnnouncementReq instantiates a new CreateStationAnnouncementReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateStationAnnouncementReqWithDefaults

`func NewCreateStationAnnouncementReqWithDefaults() *CreateStationAnnouncementReq`

NewCreateStationAnnouncementReqWithDefaults instantiates a new CreateStationAnnouncementReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIsGlobal

`func (o *CreateStationAnnouncementReq) GetIsGlobal() bool`

GetIsGlobal returns the IsGlobal field if non-nil, zero value otherwise.

### GetIsGlobalOk

`func (o *CreateStationAnnouncementReq) GetIsGlobalOk() (*bool, bool)`

GetIsGlobalOk returns a tuple with the IsGlobal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsGlobal

`func (o *CreateStationAnnouncementReq) SetIsGlobal(v bool)`

SetIsGlobal sets IsGlobal field to given value.

### HasIsGlobal

`func (o *CreateStationAnnouncementReq) HasIsGlobal() bool`

HasIsGlobal returns a boolean if a field has been set.

### GetUserIds

`func (o *CreateStationAnnouncementReq) GetUserIds() []string`

GetUserIds returns the UserIds field if non-nil, zero value otherwise.

### GetUserIdsOk

`func (o *CreateStationAnnouncementReq) GetUserIdsOk() (*[]string, bool)`

GetUserIdsOk returns a tuple with the UserIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserIds

`func (o *CreateStationAnnouncementReq) SetUserIds(v []string)`

SetUserIds sets UserIds field to given value.

### HasUserIds

`func (o *CreateStationAnnouncementReq) HasUserIds() bool`

HasUserIds returns a boolean if a field has been set.

### GetTitle

`func (o *CreateStationAnnouncementReq) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *CreateStationAnnouncementReq) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *CreateStationAnnouncementReq) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *CreateStationAnnouncementReq) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetContent

`func (o *CreateStationAnnouncementReq) GetContent() string`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *CreateStationAnnouncementReq) GetContentOk() (*string, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *CreateStationAnnouncementReq) SetContent(v string)`

SetContent sets Content field to given value.

### HasContent

`func (o *CreateStationAnnouncementReq) HasContent() bool`

HasContent returns a boolean if a field has been set.

### GetScheduledAt

`func (o *CreateStationAnnouncementReq) GetScheduledAt() time.Time`

GetScheduledAt returns the ScheduledAt field if non-nil, zero value otherwise.

### GetScheduledAtOk

`func (o *CreateStationAnnouncementReq) GetScheduledAtOk() (*time.Time, bool)`

GetScheduledAtOk returns a tuple with the ScheduledAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledAt

`func (o *CreateStationAnnouncementReq) SetScheduledAt(v time.Time)`

SetScheduledAt sets ScheduledAt field to given value.

### HasScheduledAt

`func (o *CreateStationAnnouncementReq) HasScheduledAt() bool`

HasScheduledAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


