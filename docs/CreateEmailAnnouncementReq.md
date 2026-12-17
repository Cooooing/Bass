# CreateEmailAnnouncementReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IsGlobal** | Pointer to **bool** | 是否发送给所有正常账号。 | [optional] 
**UserIds** | Pointer to **[]string** | 定向收件人用户 ID。 | [optional] 
**Subject** | Pointer to **string** | 邮件主题。 | [optional] 
**HtmlBody** | Pointer to **string** | HTML 正文。 | [optional] 
**ScheduledAt** | Pointer to **time.Time** | 计划发送时间；未设置时立即发送。 | [optional] 

## Methods

### NewCreateEmailAnnouncementReq

`func NewCreateEmailAnnouncementReq() *CreateEmailAnnouncementReq`

NewCreateEmailAnnouncementReq instantiates a new CreateEmailAnnouncementReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateEmailAnnouncementReqWithDefaults

`func NewCreateEmailAnnouncementReqWithDefaults() *CreateEmailAnnouncementReq`

NewCreateEmailAnnouncementReqWithDefaults instantiates a new CreateEmailAnnouncementReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIsGlobal

`func (o *CreateEmailAnnouncementReq) GetIsGlobal() bool`

GetIsGlobal returns the IsGlobal field if non-nil, zero value otherwise.

### GetIsGlobalOk

`func (o *CreateEmailAnnouncementReq) GetIsGlobalOk() (*bool, bool)`

GetIsGlobalOk returns a tuple with the IsGlobal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsGlobal

`func (o *CreateEmailAnnouncementReq) SetIsGlobal(v bool)`

SetIsGlobal sets IsGlobal field to given value.

### HasIsGlobal

`func (o *CreateEmailAnnouncementReq) HasIsGlobal() bool`

HasIsGlobal returns a boolean if a field has been set.

### GetUserIds

`func (o *CreateEmailAnnouncementReq) GetUserIds() []string`

GetUserIds returns the UserIds field if non-nil, zero value otherwise.

### GetUserIdsOk

`func (o *CreateEmailAnnouncementReq) GetUserIdsOk() (*[]string, bool)`

GetUserIdsOk returns a tuple with the UserIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserIds

`func (o *CreateEmailAnnouncementReq) SetUserIds(v []string)`

SetUserIds sets UserIds field to given value.

### HasUserIds

`func (o *CreateEmailAnnouncementReq) HasUserIds() bool`

HasUserIds returns a boolean if a field has been set.

### GetSubject

`func (o *CreateEmailAnnouncementReq) GetSubject() string`

GetSubject returns the Subject field if non-nil, zero value otherwise.

### GetSubjectOk

`func (o *CreateEmailAnnouncementReq) GetSubjectOk() (*string, bool)`

GetSubjectOk returns a tuple with the Subject field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubject

`func (o *CreateEmailAnnouncementReq) SetSubject(v string)`

SetSubject sets Subject field to given value.

### HasSubject

`func (o *CreateEmailAnnouncementReq) HasSubject() bool`

HasSubject returns a boolean if a field has been set.

### GetHtmlBody

`func (o *CreateEmailAnnouncementReq) GetHtmlBody() string`

GetHtmlBody returns the HtmlBody field if non-nil, zero value otherwise.

### GetHtmlBodyOk

`func (o *CreateEmailAnnouncementReq) GetHtmlBodyOk() (*string, bool)`

GetHtmlBodyOk returns a tuple with the HtmlBody field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHtmlBody

`func (o *CreateEmailAnnouncementReq) SetHtmlBody(v string)`

SetHtmlBody sets HtmlBody field to given value.

### HasHtmlBody

`func (o *CreateEmailAnnouncementReq) HasHtmlBody() bool`

HasHtmlBody returns a boolean if a field has been set.

### GetScheduledAt

`func (o *CreateEmailAnnouncementReq) GetScheduledAt() time.Time`

GetScheduledAt returns the ScheduledAt field if non-nil, zero value otherwise.

### GetScheduledAtOk

`func (o *CreateEmailAnnouncementReq) GetScheduledAtOk() (*time.Time, bool)`

GetScheduledAtOk returns a tuple with the ScheduledAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledAt

`func (o *CreateEmailAnnouncementReq) SetScheduledAt(v time.Time)`

SetScheduledAt sets ScheduledAt field to given value.

### HasScheduledAt

`func (o *CreateEmailAnnouncementReq) HasScheduledAt() bool`

HasScheduledAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


