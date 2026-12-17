# SchedulerDelayedTaskAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**cancelDelayedTaskExecution**](SchedulerDelayedTaskAdminService.md#canceldelayedtaskexecution) | **POST** /v1/admin/scheduler/delayed-task-records/cancel |  |
| [**getDelayedTask**](SchedulerDelayedTaskAdminService.md#getdelayedtask) | **POST** /v1/admin/scheduler/delayed-tasks/get |  |
| [**listAvailableDelayedTasks**](SchedulerDelayedTaskAdminService.md#listavailabledelayedtasks) | **POST** /v1/admin/scheduler/delayed-tasks/available |  |
| [**listDelayedTaskVersions**](SchedulerDelayedTaskAdminService.md#listdelayedtaskversions) | **POST** /v1/admin/scheduler/delayed-tasks/versions |  |
| [**pageDelayedTaskExecutionRecords**](SchedulerDelayedTaskAdminService.md#pagedelayedtaskexecutionrecords) | **POST** /v1/admin/scheduler/delayed-task-records/page |  |
| [**pageDelayedTasks**](SchedulerDelayedTaskAdminService.md#pagedelayedtasks) | **POST** /v1/admin/scheduler/delayed-tasks/page |  |
| [**scheduleDelayedTask**](SchedulerDelayedTaskAdminService.md#scheduledelayedtask) | **POST** /v1/admin/scheduler/delayed-tasks/schedule |  |
| [**triggerDelayedTask**](SchedulerDelayedTaskAdminService.md#triggerdelayedtask) | **POST** /v1/admin/scheduler/delayed-tasks/trigger |  |
| [**upsertDelayedTask**](SchedulerDelayedTaskAdminService.md#upsertdelayedtask) | **POST** /v1/admin/scheduler/delayed-tasks |  |



## cancelDelayedTaskExecution

> CancelDelayedTaskExecutionResp cancelDelayedTaskExecution(cancelDelayedTaskExecutionReq)



取消尚可取消的延迟任务执行记录。

### Example

```ts
import {
  Configuration,
  SchedulerDelayedTaskAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { CancelDelayedTaskExecutionRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new SchedulerDelayedTaskAdminService();

  const body = {
    // CancelDelayedTaskExecutionReq
    cancelDelayedTaskExecutionReq: ...,
  } satisfies CancelDelayedTaskExecutionRequest;

  try {
    const data = await api.cancelDelayedTaskExecution(body);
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
| **cancelDelayedTaskExecutionReq** | [CancelDelayedTaskExecutionReq](CancelDelayedTaskExecutionReq.md) |  | |

### Return type

[**CancelDelayedTaskExecutionResp**](CancelDelayedTaskExecutionResp.md)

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


## getDelayedTask

> GetDelayedTaskResp getDelayedTask(getDelayedTaskReq)



查询指定延迟任务配置。

### Example

```ts
import {
  Configuration,
  SchedulerDelayedTaskAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { GetDelayedTaskRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new SchedulerDelayedTaskAdminService();

  const body = {
    // GetDelayedTaskReq
    getDelayedTaskReq: ...,
  } satisfies GetDelayedTaskRequest;

  try {
    const data = await api.getDelayedTask(body);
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
| **getDelayedTaskReq** | [GetDelayedTaskReq](GetDelayedTaskReq.md) |  | |

### Return type

[**GetDelayedTaskResp**](GetDelayedTaskResp.md)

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


## listAvailableDelayedTasks

> ListAvailableDelayedTasksResp listAvailableDelayedTasks(listAvailableDelayedTasksReq)



查询代码中已注册的延迟任务处理器。

### Example

```ts
import {
  Configuration,
  SchedulerDelayedTaskAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { ListAvailableDelayedTasksRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new SchedulerDelayedTaskAdminService();

  const body = {
    // ListAvailableDelayedTasksReq
    listAvailableDelayedTasksReq: ...,
  } satisfies ListAvailableDelayedTasksRequest;

  try {
    const data = await api.listAvailableDelayedTasks(body);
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
| **listAvailableDelayedTasksReq** | [ListAvailableDelayedTasksReq](ListAvailableDelayedTasksReq.md) |  | |

### Return type

[**ListAvailableDelayedTasksResp**](ListAvailableDelayedTasksResp.md)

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


## listDelayedTaskVersions

> ListDelayedTaskVersionsResp listDelayedTaskVersions(listDelayedTaskVersionsReq)



分页查询延迟任务历史版本。

### Example

```ts
import {
  Configuration,
  SchedulerDelayedTaskAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { ListDelayedTaskVersionsRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new SchedulerDelayedTaskAdminService();

  const body = {
    // ListDelayedTaskVersionsReq
    listDelayedTaskVersionsReq: ...,
  } satisfies ListDelayedTaskVersionsRequest;

  try {
    const data = await api.listDelayedTaskVersions(body);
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
| **listDelayedTaskVersionsReq** | [ListDelayedTaskVersionsReq](ListDelayedTaskVersionsReq.md) |  | |

### Return type

[**ListDelayedTaskVersionsResp**](ListDelayedTaskVersionsResp.md)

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


## pageDelayedTaskExecutionRecords

> PageDelayedTaskExecutionRecordsResp pageDelayedTaskExecutionRecords(pageDelayedTaskExecutionRecordsReq)



分页查询延迟任务执行记录。

### Example

```ts
import {
  Configuration,
  SchedulerDelayedTaskAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageDelayedTaskExecutionRecordsRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new SchedulerDelayedTaskAdminService();

  const body = {
    // PageDelayedTaskExecutionRecordsReq
    pageDelayedTaskExecutionRecordsReq: ...,
  } satisfies PageDelayedTaskExecutionRecordsRequest;

  try {
    const data = await api.pageDelayedTaskExecutionRecords(body);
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
| **pageDelayedTaskExecutionRecordsReq** | [PageDelayedTaskExecutionRecordsReq](PageDelayedTaskExecutionRecordsReq.md) |  | |

### Return type

[**PageDelayedTaskExecutionRecordsResp**](PageDelayedTaskExecutionRecordsResp.md)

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


## pageDelayedTasks

> PageDelayedTasksResp pageDelayedTasks(pageDelayedTasksReq)



分页查询延迟任务配置。

### Example

```ts
import {
  Configuration,
  SchedulerDelayedTaskAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageDelayedTasksRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new SchedulerDelayedTaskAdminService();

  const body = {
    // PageDelayedTasksReq
    pageDelayedTasksReq: ...,
  } satisfies PageDelayedTasksRequest;

  try {
    const data = await api.pageDelayedTasks(body);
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
| **pageDelayedTasksReq** | [PageDelayedTasksReq](PageDelayedTasksReq.md) |  | |

### Return type

[**PageDelayedTasksResp**](PageDelayedTasksResp.md)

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


## scheduleDelayedTask

> ScheduleDelayedTaskResp scheduleDelayedTask(scheduleDelayedTaskReq)



注册一次延迟任务执行。

### Example

```ts
import {
  Configuration,
  SchedulerDelayedTaskAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { ScheduleDelayedTaskRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new SchedulerDelayedTaskAdminService();

  const body = {
    // ScheduleDelayedTaskReq
    scheduleDelayedTaskReq: ...,
  } satisfies ScheduleDelayedTaskRequest;

  try {
    const data = await api.scheduleDelayedTask(body);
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
| **scheduleDelayedTaskReq** | [ScheduleDelayedTaskReq](ScheduleDelayedTaskReq.md) |  | |

### Return type

[**ScheduleDelayedTaskResp**](ScheduleDelayedTaskResp.md)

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


## triggerDelayedTask

> TriggerDelayedTaskResp triggerDelayedTask(triggerDelayedTaskReq)



按指定参数立即触发一次延迟任务。

### Example

```ts
import {
  Configuration,
  SchedulerDelayedTaskAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { TriggerDelayedTaskRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new SchedulerDelayedTaskAdminService();

  const body = {
    // TriggerDelayedTaskReq
    triggerDelayedTaskReq: ...,
  } satisfies TriggerDelayedTaskRequest;

  try {
    const data = await api.triggerDelayedTask(body);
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
| **triggerDelayedTaskReq** | [TriggerDelayedTaskReq](TriggerDelayedTaskReq.md) |  | |

### Return type

[**TriggerDelayedTaskResp**](TriggerDelayedTaskResp.md)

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


## upsertDelayedTask

> UpsertDelayedTaskResp upsertDelayedTask(upsertDelayedTaskReq)



创建或更新延迟任务配置。

### Example

```ts
import {
  Configuration,
  SchedulerDelayedTaskAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { UpsertDelayedTaskRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new SchedulerDelayedTaskAdminService();

  const body = {
    // UpsertDelayedTaskReq
    upsertDelayedTaskReq: ...,
  } satisfies UpsertDelayedTaskRequest;

  try {
    const data = await api.upsertDelayedTask(body);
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
| **upsertDelayedTaskReq** | [UpsertDelayedTaskReq](UpsertDelayedTaskReq.md) |  | |

### Return type

[**UpsertDelayedTaskResp**](UpsertDelayedTaskResp.md)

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

