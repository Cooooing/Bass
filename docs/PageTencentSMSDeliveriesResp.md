# PageTencentSMSDeliveriesResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Rows** | Pointer to [**[]RespTencentSMSDeliveryRow**](RespTencentSMSDeliveryRow.md) | Page rows. | [optional] 
**Page** | Pointer to [**PageResp**](PageResp.md) | Pagination metadata. | [optional] 

## Methods

### NewPageTencentSMSDeliveriesResp

`func NewPageTencentSMSDeliveriesResp() *PageTencentSMSDeliveriesResp`

NewPageTencentSMSDeliveriesResp instantiates a new PageTencentSMSDeliveriesResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageTencentSMSDeliveriesRespWithDefaults

`func NewPageTencentSMSDeliveriesRespWithDefaults() *PageTencentSMSDeliveriesResp`

NewPageTencentSMSDeliveriesRespWithDefaults instantiates a new PageTencentSMSDeliveriesResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRows

`func (o *PageTencentSMSDeliveriesResp) GetRows() []RespTencentSMSDeliveryRow`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *PageTencentSMSDeliveriesResp) GetRowsOk() (*[]RespTencentSMSDeliveryRow, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *PageTencentSMSDeliveriesResp) SetRows(v []RespTencentSMSDeliveryRow)`

SetRows sets Rows field to given value.

### HasRows

`func (o *PageTencentSMSDeliveriesResp) HasRows() bool`

HasRows returns a boolean if a field has been set.

### GetPage

`func (o *PageTencentSMSDeliveriesResp) GetPage() PageResp`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PageTencentSMSDeliveriesResp) GetPageOk() (*PageResp, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PageTencentSMSDeliveriesResp) SetPage(v PageResp)`

SetPage sets Page field to given value.

### HasPage

`func (o *PageTencentSMSDeliveriesResp) HasPage() bool`

HasPage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


