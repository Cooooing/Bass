# \SchedulerDelayedTaskAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CancelDelayedTaskExecution**](SchedulerDelayedTaskAdminService.md#CancelDelayedTaskExecution) | **Post** /v1/admin/scheduler/delayed-task-records/cancel | 
[**GetDelayedTask**](SchedulerDelayedTaskAdminService.md#GetDelayedTask) | **Post** /v1/admin/scheduler/delayed-tasks/get | 
[**ListAvailableDelayedTasks**](SchedulerDelayedTaskAdminService.md#ListAvailableDelayedTasks) | **Post** /v1/admin/scheduler/delayed-tasks/available | 
[**ListDelayedTaskVersions**](SchedulerDelayedTaskAdminService.md#ListDelayedTaskVersions) | **Post** /v1/admin/scheduler/delayed-tasks/versions | 
[**PageDelayedTaskExecutionRecords**](SchedulerDelayedTaskAdminService.md#PageDelayedTaskExecutionRecords) | **Post** /v1/admin/scheduler/delayed-task-records/page | 
[**PageDelayedTasks**](SchedulerDelayedTaskAdminService.md#PageDelayedTasks) | **Post** /v1/admin/scheduler/delayed-tasks/page | 
[**ScheduleDelayedTask**](SchedulerDelayedTaskAdminService.md#ScheduleDelayedTask) | **Post** /v1/admin/scheduler/delayed-tasks/schedule | 
[**TriggerDelayedTask**](SchedulerDelayedTaskAdminService.md#TriggerDelayedTask) | **Post** /v1/admin/scheduler/delayed-tasks/trigger | 
[**UpsertDelayedTask**](SchedulerDelayedTaskAdminService.md#UpsertDelayedTask) | **Post** /v1/admin/scheduler/delayed-tasks | 



## CancelDelayedTaskExecution

> CancelDelayedTaskExecutionResp CancelDelayedTaskExecution(ctx).CancelDelayedTaskExecutionReq(cancelDelayedTaskExecutionReq).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	cancelDelayedTaskExecutionReq := *openapiclient.NewCancelDelayedTaskExecutionReq() // CancelDelayedTaskExecutionReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SchedulerDelayedTaskAdminService.CancelDelayedTaskExecution(context.Background()).CancelDelayedTaskExecutionReq(cancelDelayedTaskExecutionReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SchedulerDelayedTaskAdminService.CancelDelayedTaskExecution``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CancelDelayedTaskExecution`: CancelDelayedTaskExecutionResp
	fmt.Fprintf(os.Stdout, "Response from `SchedulerDelayedTaskAdminService.CancelDelayedTaskExecution`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCancelDelayedTaskExecutionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **cancelDelayedTaskExecutionReq** | [**CancelDelayedTaskExecutionReq**](CancelDelayedTaskExecutionReq.md) |  | 

### Return type

[**CancelDelayedTaskExecutionResp**](CancelDelayedTaskExecutionResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDelayedTask

> GetDelayedTaskResp GetDelayedTask(ctx).GetDelayedTaskReq(getDelayedTaskReq).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	getDelayedTaskReq := *openapiclient.NewGetDelayedTaskReq() // GetDelayedTaskReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SchedulerDelayedTaskAdminService.GetDelayedTask(context.Background()).GetDelayedTaskReq(getDelayedTaskReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SchedulerDelayedTaskAdminService.GetDelayedTask``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDelayedTask`: GetDelayedTaskResp
	fmt.Fprintf(os.Stdout, "Response from `SchedulerDelayedTaskAdminService.GetDelayedTask`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetDelayedTaskRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **getDelayedTaskReq** | [**GetDelayedTaskReq**](GetDelayedTaskReq.md) |  | 

### Return type

[**GetDelayedTaskResp**](GetDelayedTaskResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAvailableDelayedTasks

> ListAvailableDelayedTasksResp ListAvailableDelayedTasks(ctx).ListAvailableDelayedTasksReq(listAvailableDelayedTasksReq).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	listAvailableDelayedTasksReq := *openapiclient.NewListAvailableDelayedTasksReq() // ListAvailableDelayedTasksReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SchedulerDelayedTaskAdminService.ListAvailableDelayedTasks(context.Background()).ListAvailableDelayedTasksReq(listAvailableDelayedTasksReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SchedulerDelayedTaskAdminService.ListAvailableDelayedTasks``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAvailableDelayedTasks`: ListAvailableDelayedTasksResp
	fmt.Fprintf(os.Stdout, "Response from `SchedulerDelayedTaskAdminService.ListAvailableDelayedTasks`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListAvailableDelayedTasksRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **listAvailableDelayedTasksReq** | [**ListAvailableDelayedTasksReq**](ListAvailableDelayedTasksReq.md) |  | 

### Return type

[**ListAvailableDelayedTasksResp**](ListAvailableDelayedTasksResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListDelayedTaskVersions

> ListDelayedTaskVersionsResp ListDelayedTaskVersions(ctx).ListDelayedTaskVersionsReq(listDelayedTaskVersionsReq).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	listDelayedTaskVersionsReq := *openapiclient.NewListDelayedTaskVersionsReq() // ListDelayedTaskVersionsReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SchedulerDelayedTaskAdminService.ListDelayedTaskVersions(context.Background()).ListDelayedTaskVersionsReq(listDelayedTaskVersionsReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SchedulerDelayedTaskAdminService.ListDelayedTaskVersions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListDelayedTaskVersions`: ListDelayedTaskVersionsResp
	fmt.Fprintf(os.Stdout, "Response from `SchedulerDelayedTaskAdminService.ListDelayedTaskVersions`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListDelayedTaskVersionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **listDelayedTaskVersionsReq** | [**ListDelayedTaskVersionsReq**](ListDelayedTaskVersionsReq.md) |  | 

### Return type

[**ListDelayedTaskVersionsResp**](ListDelayedTaskVersionsResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PageDelayedTaskExecutionRecords

> PageDelayedTaskExecutionRecordsResp PageDelayedTaskExecutionRecords(ctx).PageDelayedTaskExecutionRecordsReq(pageDelayedTaskExecutionRecordsReq).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	pageDelayedTaskExecutionRecordsReq := *openapiclient.NewPageDelayedTaskExecutionRecordsReq() // PageDelayedTaskExecutionRecordsReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SchedulerDelayedTaskAdminService.PageDelayedTaskExecutionRecords(context.Background()).PageDelayedTaskExecutionRecordsReq(pageDelayedTaskExecutionRecordsReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SchedulerDelayedTaskAdminService.PageDelayedTaskExecutionRecords``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageDelayedTaskExecutionRecords`: PageDelayedTaskExecutionRecordsResp
	fmt.Fprintf(os.Stdout, "Response from `SchedulerDelayedTaskAdminService.PageDelayedTaskExecutionRecords`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageDelayedTaskExecutionRecordsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageDelayedTaskExecutionRecordsReq** | [**PageDelayedTaskExecutionRecordsReq**](PageDelayedTaskExecutionRecordsReq.md) |  | 

### Return type

[**PageDelayedTaskExecutionRecordsResp**](PageDelayedTaskExecutionRecordsResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PageDelayedTasks

> PageDelayedTasksResp PageDelayedTasks(ctx).PageDelayedTasksReq(pageDelayedTasksReq).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	pageDelayedTasksReq := *openapiclient.NewPageDelayedTasksReq() // PageDelayedTasksReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SchedulerDelayedTaskAdminService.PageDelayedTasks(context.Background()).PageDelayedTasksReq(pageDelayedTasksReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SchedulerDelayedTaskAdminService.PageDelayedTasks``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageDelayedTasks`: PageDelayedTasksResp
	fmt.Fprintf(os.Stdout, "Response from `SchedulerDelayedTaskAdminService.PageDelayedTasks`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageDelayedTasksRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageDelayedTasksReq** | [**PageDelayedTasksReq**](PageDelayedTasksReq.md) |  | 

### Return type

[**PageDelayedTasksResp**](PageDelayedTasksResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ScheduleDelayedTask

> ScheduleDelayedTaskResp ScheduleDelayedTask(ctx).ScheduleDelayedTaskReq(scheduleDelayedTaskReq).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	scheduleDelayedTaskReq := *openapiclient.NewScheduleDelayedTaskReq() // ScheduleDelayedTaskReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SchedulerDelayedTaskAdminService.ScheduleDelayedTask(context.Background()).ScheduleDelayedTaskReq(scheduleDelayedTaskReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SchedulerDelayedTaskAdminService.ScheduleDelayedTask``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ScheduleDelayedTask`: ScheduleDelayedTaskResp
	fmt.Fprintf(os.Stdout, "Response from `SchedulerDelayedTaskAdminService.ScheduleDelayedTask`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiScheduleDelayedTaskRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **scheduleDelayedTaskReq** | [**ScheduleDelayedTaskReq**](ScheduleDelayedTaskReq.md) |  | 

### Return type

[**ScheduleDelayedTaskResp**](ScheduleDelayedTaskResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## TriggerDelayedTask

> TriggerDelayedTaskResp TriggerDelayedTask(ctx).TriggerDelayedTaskReq(triggerDelayedTaskReq).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	triggerDelayedTaskReq := *openapiclient.NewTriggerDelayedTaskReq() // TriggerDelayedTaskReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SchedulerDelayedTaskAdminService.TriggerDelayedTask(context.Background()).TriggerDelayedTaskReq(triggerDelayedTaskReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SchedulerDelayedTaskAdminService.TriggerDelayedTask``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TriggerDelayedTask`: TriggerDelayedTaskResp
	fmt.Fprintf(os.Stdout, "Response from `SchedulerDelayedTaskAdminService.TriggerDelayedTask`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiTriggerDelayedTaskRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **triggerDelayedTaskReq** | [**TriggerDelayedTaskReq**](TriggerDelayedTaskReq.md) |  | 

### Return type

[**TriggerDelayedTaskResp**](TriggerDelayedTaskResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpsertDelayedTask

> UpsertDelayedTaskResp UpsertDelayedTask(ctx).UpsertDelayedTaskReq(upsertDelayedTaskReq).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	upsertDelayedTaskReq := *openapiclient.NewUpsertDelayedTaskReq() // UpsertDelayedTaskReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SchedulerDelayedTaskAdminService.UpsertDelayedTask(context.Background()).UpsertDelayedTaskReq(upsertDelayedTaskReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SchedulerDelayedTaskAdminService.UpsertDelayedTask``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpsertDelayedTask`: UpsertDelayedTaskResp
	fmt.Fprintf(os.Stdout, "Response from `SchedulerDelayedTaskAdminService.UpsertDelayedTask`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUpsertDelayedTaskRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **upsertDelayedTaskReq** | [**UpsertDelayedTaskReq**](UpsertDelayedTaskReq.md) |  | 

### Return type

[**UpsertDelayedTaskResp**](UpsertDelayedTaskResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

