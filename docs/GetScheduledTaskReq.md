# GetScheduledTaskReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | 定时任务 ID。 | [optional] 
**HandlerName** | Pointer to **string** | 代码内任务处理器，未传 ID 时使用。 | [optional] 

## Methods

### NewGetScheduledTaskReq

`func NewGetScheduledTaskReq() *GetScheduledTaskReq`

NewGetScheduledTaskReq instantiates a new GetScheduledTaskReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetScheduledTaskReqWithDefaults

`func NewGetScheduledTaskReqWithDefaults() *GetScheduledTaskReq`

NewGetScheduledTaskReqWithDefaults instantiates a new GetScheduledTaskReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *GetScheduledTaskReq) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *GetScheduledTaskReq) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *GetScheduledTaskReq) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *GetScheduledTaskReq) HasId() bool`

HasId returns a boolean if a field has been set.

### GetHandlerName

`func (o *GetScheduledTaskReq) GetHandlerName() string`

GetHandlerName returns the HandlerName field if non-nil, zero value otherwise.

### GetHandlerNameOk

`func (o *GetScheduledTaskReq) GetHandlerNameOk() (*string, bool)`

GetHandlerNameOk returns a tuple with the HandlerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandlerName

`func (o *GetScheduledTaskReq) SetHandlerName(v string)`

SetHandlerName sets HandlerName field to given value.

### HasHandlerName

`func (o *GetScheduledTaskReq) HasHandlerName() bool`

HasHandlerName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


