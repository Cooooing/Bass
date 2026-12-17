# SchedulerScheduledTaskAdminService

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**cancelScheduledTaskExecution**](#cancelscheduledtaskexecution) | **POST** /v1/admin/scheduler/scheduled-task-records/cancel | |
|[**getScheduledTask**](#getscheduledtask) | **POST** /v1/admin/scheduler/scheduled-tasks/get | |
|[**listAvailableScheduledTasks**](#listavailablescheduledtasks) | **POST** /v1/admin/scheduler/scheduled-tasks/available | |
|[**listScheduledTaskVersions**](#listscheduledtaskversions) | **POST** /v1/admin/scheduler/scheduled-tasks/versions | |
|[**pageScheduledTaskExecutionRecords**](#pagescheduledtaskexecutionrecords) | **POST** /v1/admin/scheduler/scheduled-task-records/page | |
|[**pageScheduledTasks**](#pagescheduledtasks) | **POST** /v1/admin/scheduler/scheduled-tasks/page | |
|[**triggerScheduledTask**](#triggerscheduledtask) | **POST** /v1/admin/scheduler/scheduled-tasks/trigger | |
|[**upsertScheduledTask**](#upsertscheduledtask) | **POST** /v1/admin/scheduler/scheduled-tasks | |

# **cancelScheduledTaskExecution**
> CancelScheduledTaskExecutionResp cancelScheduledTaskExecution(cancelScheduledTaskExecutionReq)

取消尚可取消的定时任务执行记录。

### Example

```typescript
import {
    SchedulerScheduledTaskAdminService,
    Configuration,
    CancelScheduledTaskExecutionReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new SchedulerScheduledTaskAdminService(configuration);

let cancelScheduledTaskExecutionReq: CancelScheduledTaskExecutionReq; //

const { status, data } = await apiInstance.cancelScheduledTaskExecution(
    cancelScheduledTaskExecutionReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **cancelScheduledTaskExecutionReq** | **CancelScheduledTaskExecutionReq**|  | |


### Return type

**CancelScheduledTaskExecutionResp**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getScheduledTask**
> GetScheduledTaskResp getScheduledTask(getScheduledTaskReq)

查询指定定时任务配置。

### Example

```typescript
import {
    SchedulerScheduledTaskAdminService,
    Configuration,
    GetScheduledTaskReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new SchedulerScheduledTaskAdminService(configuration);

let getScheduledTaskReq: GetScheduledTaskReq; //

const { status, data } = await apiInstance.getScheduledTask(
    getScheduledTaskReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **getScheduledTaskReq** | **GetScheduledTaskReq**|  | |


### Return type

**GetScheduledTaskResp**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **listAvailableScheduledTasks**
> ListAvailableScheduledTasksResp listAvailableScheduledTasks(listAvailableScheduledTasksReq)

查询代码中已注册的定时任务处理器。

### Example

```typescript
import {
    SchedulerScheduledTaskAdminService,
    Configuration,
    ListAvailableScheduledTasksReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new SchedulerScheduledTaskAdminService(configuration);

let listAvailableScheduledTasksReq: ListAvailableScheduledTasksReq; //

const { status, data } = await apiInstance.listAvailableScheduledTasks(
    listAvailableScheduledTasksReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **listAvailableScheduledTasksReq** | **ListAvailableScheduledTasksReq**|  | |


### Return type

**ListAvailableScheduledTasksResp**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **listScheduledTaskVersions**
> ListScheduledTaskVersionsResp listScheduledTaskVersions(listScheduledTaskVersionsReq)

分页查询定时任务历史版本。

### Example

```typescript
import {
    SchedulerScheduledTaskAdminService,
    Configuration,
    ListScheduledTaskVersionsReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new SchedulerScheduledTaskAdminService(configuration);

let listScheduledTaskVersionsReq: ListScheduledTaskVersionsReq; //

const { status, data } = await apiInstance.listScheduledTaskVersions(
    listScheduledTaskVersionsReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **listScheduledTaskVersionsReq** | **ListScheduledTaskVersionsReq**|  | |


### Return type

**ListScheduledTaskVersionsResp**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **pageScheduledTaskExecutionRecords**
> PageScheduledTaskExecutionRecordsResp pageScheduledTaskExecutionRecords(pageScheduledTaskExecutionRecordsReq)

分页查询定时任务执行记录。

### Example

```typescript
import {
    SchedulerScheduledTaskAdminService,
    Configuration,
    PageScheduledTaskExecutionRecordsReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new SchedulerScheduledTaskAdminService(configuration);

let pageScheduledTaskExecutionRecordsReq: PageScheduledTaskExecutionRecordsReq; //

const { status, data } = await apiInstance.pageScheduledTaskExecutionRecords(
    pageScheduledTaskExecutionRecordsReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageScheduledTaskExecutionRecordsReq** | **PageScheduledTaskExecutionRecordsReq**|  | |


### Return type

**PageScheduledTaskExecutionRecordsResp**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **pageScheduledTasks**
> PageScheduledTasksResp pageScheduledTasks(pageScheduledTasksReq)

分页查询定时任务配置。

### Example

```typescript
import {
    SchedulerScheduledTaskAdminService,
    Configuration,
    PageScheduledTasksReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new SchedulerScheduledTaskAdminService(configuration);

let pageScheduledTasksReq: PageScheduledTasksReq; //

const { status, data } = await apiInstance.pageScheduledTasks(
    pageScheduledTasksReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageScheduledTasksReq** | **PageScheduledTasksReq**|  | |


### Return type

**PageScheduledTasksResp**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **triggerScheduledTask**
> TriggerScheduledTaskResp triggerScheduledTask(triggerScheduledTaskReq)

按指定参数手动触发一次定时任务。

### Example

```typescript
import {
    SchedulerScheduledTaskAdminService,
    Configuration,
    TriggerScheduledTaskReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new SchedulerScheduledTaskAdminService(configuration);

let triggerScheduledTaskReq: TriggerScheduledTaskReq; //

const { status, data } = await apiInstance.triggerScheduledTask(
    triggerScheduledTaskReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **triggerScheduledTaskReq** | **TriggerScheduledTaskReq**|  | |


### Return type

**TriggerScheduledTaskResp**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **upsertScheduledTask**
> UpsertScheduledTaskResp upsertScheduledTask(upsertScheduledTaskReq)

创建或更新定时任务配置。

### Example

```typescript
import {
    SchedulerScheduledTaskAdminService,
    Configuration,
    UpsertScheduledTaskReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new SchedulerScheduledTaskAdminService(configuration);

let upsertScheduledTaskReq: UpsertScheduledTaskReq; //

const { status, data } = await apiInstance.upsertScheduledTask(
    upsertScheduledTaskReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **upsertScheduledTaskReq** | **UpsertScheduledTaskReq**|  | |


### Return type

**UpsertScheduledTaskResp**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

