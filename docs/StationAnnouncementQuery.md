# StationAnnouncementQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | 标题包含的文字。 | [optional] 
**IsGlobal** | Pointer to **bool** | 是否面向所有正常账号。 | [optional] 
**ScheduledAtRange** | Pointer to [**TimeRange**](TimeRange.md) | 计划发送时间范围。 | [optional] 
**CreatedAtRange** | Pointer to [**TimeRange**](TimeRange.md) | 创建时间范围。 | [optional] 

## Methods

### NewStationAnnouncementQuery

`func NewStationAnnouncementQuery() *StationAnnouncementQuery`

NewStationAnnouncementQuery instantiates a new StationAnnouncementQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStationAnnouncementQueryWithDefaults

`func NewStationAnnouncementQueryWithDefaults() *StationAnnouncementQuery`

NewStationAnnouncementQueryWithDefaults instantiates a new StationAnnouncementQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *StationAnnouncementQuery) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *StationAnnouncementQuery) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *StationAnnouncementQuery) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *StationAnnouncementQuery) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetIsGlobal

`func (o *StationAnnouncementQuery) GetIsGlobal() bool`

GetIsGlobal returns the IsGlobal field if non-nil, zero value otherwise.

### GetIsGlobalOk

`func (o *StationAnnouncementQuery) GetIsGlobalOk() (*bool, bool)`

GetIsGlobalOk returns a tuple with the IsGlobal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsGlobal

`func (o *StationAnnouncementQuery) SetIsGlobal(v bool)`

SetIsGlobal sets IsGlobal field to given value.

### HasIsGlobal

`func (o *StationAnnouncementQuery) HasIsGlobal() bool`

HasIsGlobal returns a boolean if a field has been set.

### GetScheduledAtRange

`func (o *StationAnnouncementQuery) GetScheduledAtRange() TimeRange`

GetScheduledAtRange returns the ScheduledAtRange field if non-nil, zero value otherwise.

### GetScheduledAtRangeOk

`func (o *StationAnnouncementQuery) GetScheduledAtRangeOk() (*TimeRange, bool)`

GetScheduledAtRangeOk returns a tuple with the ScheduledAtRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledAtRange

`func (o *StationAnnouncementQuery) SetScheduledAtRange(v TimeRange)`

SetScheduledAtRange sets ScheduledAtRange field to given value.

### HasScheduledAtRange

`func (o *StationAnnouncementQuery) HasScheduledAtRange() bool`

HasScheduledAtRange returns a boolean if a field has been set.

### GetCreatedAtRange

`func (o *StationAnnouncementQuery) GetCreatedAtRange() TimeRange`

GetCreatedAtRange returns the CreatedAtRange field if non-nil, zero value otherwise.

### GetCreatedAtRangeOk

`func (o *StationAnnouncementQuery) GetCreatedAtRangeOk() (*TimeRange, bool)`

GetCreatedAtRangeOk returns a tuple with the CreatedAtRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAtRange

`func (o *StationAnnouncementQuery) SetCreatedAtRange(v TimeRange)`

SetCreatedAtRange sets CreatedAtRange field to given value.

### HasCreatedAtRange

`func (o *StationAnnouncementQuery) HasCreatedAtRange() bool`

HasCreatedAtRange returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


