# PageStationAnnouncementsResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Rows** | Pointer to [**[]StationAnnouncementRow**](StationAnnouncementRow.md) | 公告批次列表。 | [optional] 
**Page** | Pointer to [**PageResp**](PageResp.md) | 分页信息。 | [optional] 

## Methods

### NewPageStationAnnouncementsResp

`func NewPageStationAnnouncementsResp() *PageStationAnnouncementsResp`

NewPageStationAnnouncementsResp instantiates a new PageStationAnnouncementsResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageStationAnnouncementsRespWithDefaults

`func NewPageStationAnnouncementsRespWithDefaults() *PageStationAnnouncementsResp`

NewPageStationAnnouncementsRespWithDefaults instantiates a new PageStationAnnouncementsResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRows

`func (o *PageStationAnnouncementsResp) GetRows() []StationAnnouncementRow`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *PageStationAnnouncementsResp) GetRowsOk() (*[]StationAnnouncementRow, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *PageStationAnnouncementsResp) SetRows(v []StationAnnouncementRow)`

SetRows sets Rows field to given value.

### HasRows

`func (o *PageStationAnnouncementsResp) HasRows() bool`

HasRows returns a boolean if a field has been set.

### GetPage

`func (o *PageStationAnnouncementsResp) GetPage() PageResp`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PageStationAnnouncementsResp) GetPageOk() (*PageResp, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PageStationAnnouncementsResp) SetPage(v PageResp)`

SetPage sets Page field to given value.

### HasPage

`func (o *PageStationAnnouncementsResp) HasPage() bool`

HasPage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


