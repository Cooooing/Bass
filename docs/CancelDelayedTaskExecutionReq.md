# CancelDelayedTaskExecutionReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | 执行记录 ID。 | [optional] 
**IdempotencyKey** | Pointer to **string** | 本次延迟执行幂等键。 | [optional] 
**BusinessKey** | Pointer to **string** | 业务对象关联键，取消其未完成执行。 | [optional] 

## Methods

### NewCancelDelayedTaskExecutionReq

`func NewCancelDelayedTaskExecutionReq() *CancelDelayedTaskExecutionReq`

NewCancelDelayedTaskExecutionReq instantiates a new CancelDelayedTaskExecutionReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCancelDelayedTaskExecutionReqWithDefaults

`func NewCancelDelayedTaskExecutionReqWithDefaults() *CancelDelayedTaskExecutionReq`

NewCancelDelayedTaskExecutionReqWithDefaults instantiates a new CancelDelayedTaskExecutionReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *CancelDelayedTaskExecutionReq) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CancelDelayedTaskExecutionReq) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CancelDelayedTaskExecutionReq) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CancelDelayedTaskExecutionReq) HasId() bool`

HasId returns a boolean if a field has been set.

### GetIdempotencyKey

`func (o *CancelDelayedTaskExecutionReq) GetIdempotencyKey() string`

GetIdempotencyKey returns the IdempotencyKey field if non-nil, zero value otherwise.

### GetIdempotencyKeyOk

`func (o *CancelDelayedTaskExecutionReq) GetIdempotencyKeyOk() (*string, bool)`

GetIdempotencyKeyOk returns a tuple with the IdempotencyKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdempotencyKey

`func (o *CancelDelayedTaskExecutionReq) SetIdempotencyKey(v string)`

SetIdempotencyKey sets IdempotencyKey field to given value.

### HasIdempotencyKey

`func (o *CancelDelayedTaskExecutionReq) HasIdempotencyKey() bool`

HasIdempotencyKey returns a boolean if a field has been set.

### GetBusinessKey

`func (o *CancelDelayedTaskExecutionReq) GetBusinessKey() string`

GetBusinessKey returns the BusinessKey field if non-nil, zero value otherwise.

### GetBusinessKeyOk

`func (o *CancelDelayedTaskExecutionReq) GetBusinessKeyOk() (*string, bool)`

GetBusinessKeyOk returns a tuple with the BusinessKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBusinessKey

`func (o *CancelDelayedTaskExecutionReq) SetBusinessKey(v string)`

SetBusinessKey sets BusinessKey field to given value.

### HasBusinessKey

`func (o *CancelDelayedTaskExecutionReq) HasBusinessKey() bool`

HasBusinessKey returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


