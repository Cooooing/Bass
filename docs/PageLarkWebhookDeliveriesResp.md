# PageLarkWebhookDeliveriesResp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Rows** | Pointer to [**[]RespLarkWebhookDeliveryRow**](RespLarkWebhookDeliveryRow.md) | Page rows. | [optional] 
**Page** | Pointer to [**PageResp**](PageResp.md) | Pagination metadata. | [optional] 

## Methods

### NewPageLarkWebhookDeliveriesResp

`func NewPageLarkWebhookDeliveriesResp() *PageLarkWebhookDeliveriesResp`

NewPageLarkWebhookDeliveriesResp instantiates a new PageLarkWebhookDeliveriesResp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageLarkWebhookDeliveriesRespWithDefaults

`func NewPageLarkWebhookDeliveriesRespWithDefaults() *PageLarkWebhookDeliveriesResp`

NewPageLarkWebhookDeliveriesRespWithDefaults instantiates a new PageLarkWebhookDeliveriesResp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRows

`func (o *PageLarkWebhookDeliveriesResp) GetRows() []RespLarkWebhookDeliveryRow`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *PageLarkWebhookDeliveriesResp) GetRowsOk() (*[]RespLarkWebhookDeliveryRow, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *PageLarkWebhookDeliveriesResp) SetRows(v []RespLarkWebhookDeliveryRow)`

SetRows sets Rows field to given value.

### HasRows

`func (o *PageLarkWebhookDeliveriesResp) HasRows() bool`

HasRows returns a boolean if a field has been set.

### GetPage

`func (o *PageLarkWebhookDeliveriesResp) GetPage() PageResp`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PageLarkWebhookDeliveriesResp) GetPageOk() (*PageResp, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PageLarkWebhookDeliveriesResp) SetPage(v PageResp)`

SetPage sets Page field to given value.

### HasPage

`func (o *PageLarkWebhookDeliveriesResp) HasPage() bool`

HasPage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


