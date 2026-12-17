# UpdateNotificationRuleReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | 通知规则 ID。 | [optional] 
**Enabled** | Pointer to **bool** | 是否启用。 | [optional] 

## Methods

### NewUpdateNotificationRuleReq

`func NewUpdateNotificationRuleReq() *UpdateNotificationRuleReq`

NewUpdateNotificationRuleReq instantiates a new UpdateNotificationRuleReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateNotificationRuleReqWithDefaults

`func NewUpdateNotificationRuleReqWithDefaults() *UpdateNotificationRuleReq`

NewUpdateNotificationRuleReqWithDefaults instantiates a new UpdateNotificationRuleReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *UpdateNotificationRuleReq) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UpdateNotificationRuleReq) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UpdateNotificationRuleReq) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *UpdateNotificationRuleReq) HasId() bool`

HasId returns a boolean if a field has been set.

### GetEnabled

`func (o *UpdateNotificationRuleReq) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *UpdateNotificationRuleReq) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *UpdateNotificationRuleReq) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *UpdateNotificationRuleReq) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


