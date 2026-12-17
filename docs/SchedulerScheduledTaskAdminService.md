# \SchedulerScheduledTaskAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CancelScheduledTaskExecution**](SchedulerScheduledTaskAdminService.md#CancelScheduledTaskExecution) | **Post** /v1/admin/scheduler/scheduled-task-records/cancel | 
[**GetScheduledTask**](SchedulerScheduledTaskAdminService.md#GetScheduledTask) | **Post** /v1/admin/scheduler/scheduled-tasks/get | 
[**ListAvailableScheduledTasks**](SchedulerScheduledTaskAdminService.md#ListAvailableScheduledTasks) | **Post** /v1/admin/scheduler/scheduled-tasks/available | 
[**ListScheduledTaskVersions**](SchedulerScheduledTaskAdminService.md#ListScheduledTaskVersions) | **Post** /v1/admin/scheduler/scheduled-tasks/versions | 
[**PageScheduledTaskExecutionRecords**](SchedulerScheduledTaskAdminService.md#PageScheduledTaskExecutionRecords) | **Post** /v1/admin/scheduler/scheduled-task-records/page | 
[**PageScheduledTasks**](SchedulerScheduledTaskAdminService.md#PageScheduledTasks) | **Post** /v1/admin/scheduler/scheduled-tasks/page | 
[**TriggerScheduledTask**](SchedulerScheduledTaskAdminService.md#TriggerScheduledTask) | **Post** /v1/admin/scheduler/scheduled-tasks/trigger | 
[**UpsertScheduledTask**](SchedulerScheduledTaskAdminService.md#UpsertScheduledTask) | **Post** /v1/admin/scheduler/scheduled-tasks | 



## CancelScheduledTaskExecution

> CancelScheduledTaskExecutionResp CancelScheduledTaskExecution(ctx).CancelScheduledTaskExecutionReq(cancelScheduledTaskExecutionReq).Execute()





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
	cancelScheduledTaskExecutionReq := *openapiclient.NewCancelScheduledTaskExecutionReq() // CancelScheduledTaskExecutionReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SchedulerScheduledTaskAdminService.CancelScheduledTaskExecution(context.Background()).CancelScheduledTaskExecutionReq(cancelScheduledTaskExecutionReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SchedulerScheduledTaskAdminService.CancelScheduledTaskExecution``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CancelScheduledTaskExecution`: CancelScheduledTaskExecutionResp
	fmt.Fprintf(os.Stdout, "Response from `SchedulerScheduledTaskAdminService.CancelScheduledTaskExecution`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCancelScheduledTaskExecutionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **cancelScheduledTaskExecutionReq** | [**CancelScheduledTaskExecutionReq**](CancelScheduledTaskExecutionReq.md) |  | 

### Return type

[**CancelScheduledTaskExecutionResp**](CancelScheduledTaskExecutionResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetScheduledTask

> GetScheduledTaskResp GetScheduledTask(ctx).GetScheduledTaskReq(getScheduledTaskReq).Execute()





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
	getScheduledTaskReq := *openapiclient.NewGetScheduledTaskReq() // GetScheduledTaskReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SchedulerScheduledTaskAdminService.GetScheduledTask(context.Background()).GetScheduledTaskReq(getScheduledTaskReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SchedulerScheduledTaskAdminService.GetScheduledTask``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetScheduledTask`: GetScheduledTaskResp
	fmt.Fprintf(os.Stdout, "Response from `SchedulerScheduledTaskAdminService.GetScheduledTask`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetScheduledTaskRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **getScheduledTaskReq** | [**GetScheduledTaskReq**](GetScheduledTaskReq.md) |  | 

### Return type

[**GetScheduledTaskResp**](GetScheduledTaskResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAvailableScheduledTasks

> ListAvailableScheduledTasksResp ListAvailableScheduledTasks(ctx).ListAvailableScheduledTasksReq(listAvailableScheduledTasksReq).Execute()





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
	listAvailableScheduledTasksReq := *openapiclient.NewListAvailableScheduledTasksReq() // ListAvailableScheduledTasksReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SchedulerScheduledTaskAdminService.ListAvailableScheduledTasks(context.Background()).ListAvailableScheduledTasksReq(listAvailableScheduledTasksReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SchedulerScheduledTaskAdminService.ListAvailableScheduledTasks``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAvailableScheduledTasks`: ListAvailableScheduledTasksResp
	fmt.Fprintf(os.Stdout, "Response from `SchedulerScheduledTaskAdminService.ListAvailableScheduledTasks`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListAvailableScheduledTasksRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **listAvailableScheduledTasksReq** | [**ListAvailableScheduledTasksReq**](ListAvailableScheduledTasksReq.md) |  | 

### Return type

[**ListAvailableScheduledTasksResp**](ListAvailableScheduledTasksResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListScheduledTaskVersions

> ListScheduledTaskVersionsResp ListScheduledTaskVersions(ctx).ListScheduledTaskVersionsReq(listScheduledTaskVersionsReq).Execute()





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
	listScheduledTaskVersionsReq := *openapiclient.NewListScheduledTaskVersionsReq() // ListScheduledTaskVersionsReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SchedulerScheduledTaskAdminService.ListScheduledTaskVersions(context.Background()).ListScheduledTaskVersionsReq(listScheduledTaskVersionsReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SchedulerScheduledTaskAdminService.ListScheduledTaskVersions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListScheduledTaskVersions`: ListScheduledTaskVersionsResp
	fmt.Fprintf(os.Stdout, "Response from `SchedulerScheduledTaskAdminService.ListScheduledTaskVersions`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListScheduledTaskVersionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **listScheduledTaskVersionsReq** | [**ListScheduledTaskVersionsReq**](ListScheduledTaskVersionsReq.md) |  | 

### Return type

[**ListScheduledTaskVersionsResp**](ListScheduledTaskVersionsResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PageScheduledTaskExecutionRecords

> PageScheduledTaskExecutionRecordsResp PageScheduledTaskExecutionRecords(ctx).PageScheduledTaskExecutionRecordsReq(pageScheduledTaskExecutionRecordsReq).Execute()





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
	pageScheduledTaskExecutionRecordsReq := *openapiclient.NewPageScheduledTaskExecutionRecordsReq() // PageScheduledTaskExecutionRecordsReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SchedulerScheduledTaskAdminService.PageScheduledTaskExecutionRecords(context.Background()).PageScheduledTaskExecutionRecordsReq(pageScheduledTaskExecutionRecordsReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SchedulerScheduledTaskAdminService.PageScheduledTaskExecutionRecords``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageScheduledTaskExecutionRecords`: PageScheduledTaskExecutionRecordsResp
	fmt.Fprintf(os.Stdout, "Response from `SchedulerScheduledTaskAdminService.PageScheduledTaskExecutionRecords`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageScheduledTaskExecutionRecordsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageScheduledTaskExecutionRecordsReq** | [**PageScheduledTaskExecutionRecordsReq**](PageScheduledTaskExecutionRecordsReq.md) |  | 

### Return type

[**PageScheduledTaskExecutionRecordsResp**](PageScheduledTaskExecutionRecordsResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PageScheduledTasks

> PageScheduledTasksResp PageScheduledTasks(ctx).PageScheduledTasksReq(pageScheduledTasksReq).Execute()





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
	pageScheduledTasksReq := *openapiclient.NewPageScheduledTasksReq() // PageScheduledTasksReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SchedulerScheduledTaskAdminService.PageScheduledTasks(context.Background()).PageScheduledTasksReq(pageScheduledTasksReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SchedulerScheduledTaskAdminService.PageScheduledTasks``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageScheduledTasks`: PageScheduledTasksResp
	fmt.Fprintf(os.Stdout, "Response from `SchedulerScheduledTaskAdminService.PageScheduledTasks`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageScheduledTasksRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageScheduledTasksReq** | [**PageScheduledTasksReq**](PageScheduledTasksReq.md) |  | 

### Return type

[**PageScheduledTasksResp**](PageScheduledTasksResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## TriggerScheduledTask

> TriggerScheduledTaskResp TriggerScheduledTask(ctx).TriggerScheduledTaskReq(triggerScheduledTaskReq).Execute()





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
	triggerScheduledTaskReq := *openapiclient.NewTriggerScheduledTaskReq() // TriggerScheduledTaskReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SchedulerScheduledTaskAdminService.TriggerScheduledTask(context.Background()).TriggerScheduledTaskReq(triggerScheduledTaskReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SchedulerScheduledTaskAdminService.TriggerScheduledTask``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TriggerScheduledTask`: TriggerScheduledTaskResp
	fmt.Fprintf(os.Stdout, "Response from `SchedulerScheduledTaskAdminService.TriggerScheduledTask`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiTriggerScheduledTaskRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **triggerScheduledTaskReq** | [**TriggerScheduledTaskReq**](TriggerScheduledTaskReq.md) |  | 

### Return type

[**TriggerScheduledTaskResp**](TriggerScheduledTaskResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpsertScheduledTask

> UpsertScheduledTaskResp UpsertScheduledTask(ctx).UpsertScheduledTaskReq(upsertScheduledTaskReq).Execute()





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
	upsertScheduledTaskReq := *openapiclient.NewUpsertScheduledTaskReq() // UpsertScheduledTaskReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SchedulerScheduledTaskAdminService.UpsertScheduledTask(context.Background()).UpsertScheduledTaskReq(upsertScheduledTaskReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SchedulerScheduledTaskAdminService.UpsertScheduledTask``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpsertScheduledTask`: UpsertScheduledTaskResp
	fmt.Fprintf(os.Stdout, "Response from `SchedulerScheduledTaskAdminService.UpsertScheduledTask`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUpsertScheduledTaskRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **upsertScheduledTaskReq** | [**UpsertScheduledTaskReq**](UpsertScheduledTaskReq.md) |  | 

### Return type

[**UpsertScheduledTaskResp**](UpsertScheduledTaskResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

