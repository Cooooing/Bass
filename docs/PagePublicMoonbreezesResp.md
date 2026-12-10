# PagePublicMoonbreezesResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Rows** | Pointer to [**[]Moonbreeze**](Moonbreeze.md) | 结果列表。 | [optional] 
**NextCursor** | Pointer to **string** | 下一页游标。 | [optional] 

## Methods

### NewPagePublicMoonbreezesResp

`func NewPagePublicMoonbreezesResp() *PagePublicMoonbreezesResp`

NewPagePublicMoonbreezesResp instantiates a new PagePublicMoonbreezesResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPagePublicMoonbreezesRespWithDefaults

`func NewPagePublicMoonbreezesRespWithDefaults() *PagePublicMoonbreezesResp`

NewPagePublicMoonbreezesRespWithDefaults instantiates a new PagePublicMoonbreezesResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRows

`func (o *PagePublicMoonbreezesResp) GetRows() []Moonbreeze`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *PagePublicMoonbreezesResp) GetRowsOk() (*[]Moonbreeze, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *PagePublicMoonbreezesResp) SetRows(v []Moonbreeze)`

SetRows sets Rows field to given value.

### HasRows

`func (o *PagePublicMoonbreezesResp) HasRows() bool`

HasRows returns a boolean if a field has been set.

### GetNextCursor

`func (o *PagePublicMoonbreezesResp) GetNextCursor() string`

GetNextCursor returns the NextCursor field if non-nil, zero value otherwise.

### GetNextCursorOk

`func (o *PagePublicMoonbreezesResp) GetNextCursorOk() (*string, bool)`

GetNextCursorOk returns a tuple with the NextCursor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextCursor

`func (o *PagePublicMoonbreezesResp) SetNextCursor(v string)`

SetNextCursor sets NextCursor field to given value.

### HasNextCursor

`func (o *PagePublicMoonbreezesResp) HasNextCursor() bool`

HasNextCursor returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


