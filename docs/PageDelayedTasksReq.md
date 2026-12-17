# PageDelayedTasksReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Page** | Pointer to [**PageReq**](PageReq.md) | 分页参数。 | [optional] 
**Query** | Pointer to [**ReqDelayedTasksQuery**](ReqDelayedTasksQuery.md) | 查询条件。 | [optional] 

## Methods

### NewPageDelayedTasksReq

`func NewPageDelayedTasksReq() *PageDelayedTasksReq`

NewPageDelayedTasksReq instantiates a new PageDelayedTasksReq object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageDelayedTasksReqWithDefaults

`func NewPageDelayedTasksReqWithDefaults() *PageDelayedTasksReq`

NewPageDelayedTasksReqWithDefaults instantiates a new PageDelayedTasksReq object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPage

`func (o *PageDelayedTasksReq) GetPage() PageReq`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *PageDelayedTasksReq) GetPageOk() (*PageReq, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *PageDelayedTasksReq) SetPage(v PageReq)`

SetPage sets Page field to given value.

### HasPage

`func (o *PageDelayedTasksReq) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetQuery

`func (o *PageDelayedTasksReq) GetQuery() ReqDelayedTasksQuery`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *PageDelayedTasksReq) GetQueryOk() (*ReqDelayedTasksQuery, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *PageDelayedTasksReq) SetQuery(v ReqDelayedTasksQuery)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *PageDelayedTasksReq) HasQuery() bool`

HasQuery returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


