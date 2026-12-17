# SchedulerScheduledTaskAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**cancelScheduledTaskExecution**](SchedulerScheduledTaskAdminService.md#cancelscheduledtaskexecution) | **POST** /v1/admin/scheduler/scheduled-task-records/cancel |  |
| [**getScheduledTask**](SchedulerScheduledTaskAdminService.md#getscheduledtask) | **POST** /v1/admin/scheduler/scheduled-tasks/get |  |
| [**listAvailableScheduledTasks**](SchedulerScheduledTaskAdminService.md#listavailablescheduledtasks) | **POST** /v1/admin/scheduler/scheduled-tasks/available |  |
| [**listScheduledTaskVersions**](SchedulerScheduledTaskAdminService.md#listscheduledtaskversions) | **POST** /v1/admin/scheduler/scheduled-tasks/versions |  |
| [**pageScheduledTaskExecutionRecords**](SchedulerScheduledTaskAdminService.md#pagescheduledtaskexecutionrecords) | **POST** /v1/admin/scheduler/scheduled-task-records/page |  |
| [**pageScheduledTasks**](SchedulerScheduledTaskAdminService.md#pagescheduledtasks) | **POST** /v1/admin/scheduler/scheduled-tasks/page |  |
| [**triggerScheduledTask**](SchedulerScheduledTaskAdminService.md#triggerscheduledtask) | **POST** /v1/admin/scheduler/scheduled-tasks/trigger |  |
| [**upsertScheduledTask**](SchedulerScheduledTaskAdminService.md#upsertscheduledtask) | **POST** /v1/admin/scheduler/scheduled-tasks |  |



## cancelScheduledTaskExecution

> CancelScheduledTaskExecutionResp cancelScheduledTaskExecution(cancelScheduledTaskExecutionReq)



取消尚可取消的定时任务执行记录。

### Example

```ts
import {
  Configuration,
  SchedulerScheduledTaskAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { CancelScheduledTaskExecutionRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new SchedulerScheduledTaskAdminService();

  const body = {
    // CancelScheduledTaskExecutionReq
    cancelScheduledTaskExecutionReq: ...,
  } satisfies CancelScheduledTaskExecutionRequest;

  try {
    const data = await api.cancelScheduledTaskExecution(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **cancelScheduledTaskExecutionReq** | [CancelScheduledTaskExecutionReq](CancelScheduledTaskExecutionReq.md) |  | |

### Return type

[**CancelScheduledTaskExecutionResp**](CancelScheduledTaskExecutionResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## getScheduledTask

> GetScheduledTaskResp getScheduledTask(getScheduledTaskReq)



查询指定定时任务配置。

### Example

```ts
import {
  Configuration,
  SchedulerScheduledTaskAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { GetScheduledTaskRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new SchedulerScheduledTaskAdminService();

  const body = {
    // GetScheduledTaskReq
    getScheduledTaskReq: ...,
  } satisfies GetScheduledTaskRequest;

  try {
    const data = await api.getScheduledTask(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **getScheduledTaskReq** | [GetScheduledTaskReq](GetScheduledTaskReq.md) |  | |

### Return type

[**GetScheduledTaskResp**](GetScheduledTaskResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## listAvailableScheduledTasks

> ListAvailableScheduledTasksResp listAvailableScheduledTasks(listAvailableScheduledTasksReq)



查询代码中已注册的定时任务处理器。

### Example

```ts
import {
  Configuration,
  SchedulerScheduledTaskAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { ListAvailableScheduledTasksRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new SchedulerScheduledTaskAdminService();

  const body = {
    // ListAvailableScheduledTasksReq
    listAvailableScheduledTasksReq: ...,
  } satisfies ListAvailableScheduledTasksRequest;

  try {
    const data = await api.listAvailableScheduledTasks(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **listAvailableScheduledTasksReq** | [ListAvailableScheduledTasksReq](ListAvailableScheduledTasksReq.md) |  | |

### Return type

[**ListAvailableScheduledTasksResp**](ListAvailableScheduledTasksResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## listScheduledTaskVersions

> ListScheduledTaskVersionsResp listScheduledTaskVersions(listScheduledTaskVersionsReq)



分页查询定时任务历史版本。

### Example

```ts
import {
  Configuration,
  SchedulerScheduledTaskAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { ListScheduledTaskVersionsRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new SchedulerScheduledTaskAdminService();

  const body = {
    // ListScheduledTaskVersionsReq
    listScheduledTaskVersionsReq: ...,
  } satisfies ListScheduledTaskVersionsRequest;

  try {
    const data = await api.listScheduledTaskVersions(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **listScheduledTaskVersionsReq** | [ListScheduledTaskVersionsReq](ListScheduledTaskVersionsReq.md) |  | |

### Return type

[**ListScheduledTaskVersionsResp**](ListScheduledTaskVersionsResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## pageScheduledTaskExecutionRecords

> PageScheduledTaskExecutionRecordsResp pageScheduledTaskExecutionRecords(pageScheduledTaskExecutionRecordsReq)



分页查询定时任务执行记录。

### Example

```ts
import {
  Configuration,
  SchedulerScheduledTaskAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageScheduledTaskExecutionRecordsRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new SchedulerScheduledTaskAdminService();

  const body = {
    // PageScheduledTaskExecutionRecordsReq
    pageScheduledTaskExecutionRecordsReq: ...,
  } satisfies PageScheduledTaskExecutionRecordsRequest;

  try {
    const data = await api.pageScheduledTaskExecutionRecords(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **pageScheduledTaskExecutionRecordsReq** | [PageScheduledTaskExecutionRecordsReq](PageScheduledTaskExecutionRecordsReq.md) |  | |

### Return type

[**PageScheduledTaskExecutionRecordsResp**](PageScheduledTaskExecutionRecordsResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## pageScheduledTasks

> PageScheduledTasksResp pageScheduledTasks(pageScheduledTasksReq)



分页查询定时任务配置。

### Example

```ts
import {
  Configuration,
  SchedulerScheduledTaskAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageScheduledTasksRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new SchedulerScheduledTaskAdminService();

  const body = {
    // PageScheduledTasksReq
    pageScheduledTasksReq: ...,
  } satisfies PageScheduledTasksRequest;

  try {
    const data = await api.pageScheduledTasks(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **pageScheduledTasksReq** | [PageScheduledTasksReq](PageScheduledTasksReq.md) |  | |

### Return type

[**PageScheduledTasksResp**](PageScheduledTasksResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## triggerScheduledTask

> TriggerScheduledTaskResp triggerScheduledTask(triggerScheduledTaskReq)



按指定参数手动触发一次定时任务。

### Example

```ts
import {
  Configuration,
  SchedulerScheduledTaskAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { TriggerScheduledTaskRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new SchedulerScheduledTaskAdminService();

  const body = {
    // TriggerScheduledTaskReq
    triggerScheduledTaskReq: ...,
  } satisfies TriggerScheduledTaskRequest;

  try {
    const data = await api.triggerScheduledTask(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **triggerScheduledTaskReq** | [TriggerScheduledTaskReq](TriggerScheduledTaskReq.md) |  | |

### Return type

[**TriggerScheduledTaskResp**](TriggerScheduledTaskResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## upsertScheduledTask

> UpsertScheduledTaskResp upsertScheduledTask(upsertScheduledTaskReq)



创建或更新定时任务配置。

### Example

```ts
import {
  Configuration,
  SchedulerScheduledTaskAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { UpsertScheduledTaskRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new SchedulerScheduledTaskAdminService();

  const body = {
    // UpsertScheduledTaskReq
    upsertScheduledTaskReq: ...,
  } satisfies UpsertScheduledTaskRequest;

  try {
    const data = await api.upsertScheduledTask(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **upsertScheduledTaskReq** | [UpsertScheduledTaskReq](UpsertScheduledTaskReq.md) |  | |

### Return type

[**UpsertScheduledTaskResp**](UpsertScheduledTaskResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)

