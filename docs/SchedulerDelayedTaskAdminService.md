# SchedulerDelayedTaskAdminService

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**cancelDelayedTaskExecution**](#canceldelayedtaskexecution) | **POST** /v1/admin/scheduler/delayed-task-records/cancel | |
|[**getDelayedTask**](#getdelayedtask) | **POST** /v1/admin/scheduler/delayed-tasks/get | |
|[**listAvailableDelayedTasks**](#listavailabledelayedtasks) | **POST** /v1/admin/scheduler/delayed-tasks/available | |
|[**listDelayedTaskVersions**](#listdelayedtaskversions) | **POST** /v1/admin/scheduler/delayed-tasks/versions | |
|[**pageDelayedTaskExecutionRecords**](#pagedelayedtaskexecutionrecords) | **POST** /v1/admin/scheduler/delayed-task-records/page | |
|[**pageDelayedTasks**](#pagedelayedtasks) | **POST** /v1/admin/scheduler/delayed-tasks/page | |
|[**scheduleDelayedTask**](#scheduledelayedtask) | **POST** /v1/admin/scheduler/delayed-tasks/schedule | |
|[**triggerDelayedTask**](#triggerdelayedtask) | **POST** /v1/admin/scheduler/delayed-tasks/trigger | |
|[**upsertDelayedTask**](#upsertdelayedtask) | **POST** /v1/admin/scheduler/delayed-tasks | |

# **cancelDelayedTaskExecution**
> CancelDelayedTaskExecutionResp cancelDelayedTaskExecution(cancelDelayedTaskExecutionReq)

取消尚可取消的延迟任务执行记录。

### Example

```typescript
import {
    SchedulerDelayedTaskAdminService,
    Configuration,
    CancelDelayedTaskExecutionReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new SchedulerDelayedTaskAdminService(configuration);

let cancelDelayedTaskExecutionReq: CancelDelayedTaskExecutionReq; //

const { status, data } = await apiInstance.cancelDelayedTaskExecution(
    cancelDelayedTaskExecutionReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **cancelDelayedTaskExecutionReq** | **CancelDelayedTaskExecutionReq**|  | |


### Return type

**CancelDelayedTaskExecutionResp**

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

# **getDelayedTask**
> GetDelayedTaskResp getDelayedTask(getDelayedTaskReq)

查询指定延迟任务配置。

### Example

```typescript
import {
    SchedulerDelayedTaskAdminService,
    Configuration,
    GetDelayedTaskReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new SchedulerDelayedTaskAdminService(configuration);

let getDelayedTaskReq: GetDelayedTaskReq; //

const { status, data } = await apiInstance.getDelayedTask(
    getDelayedTaskReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **getDelayedTaskReq** | **GetDelayedTaskReq**|  | |


### Return type

**GetDelayedTaskResp**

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

# **listAvailableDelayedTasks**
> ListAvailableDelayedTasksResp listAvailableDelayedTasks(listAvailableDelayedTasksReq)

查询代码中已注册的延迟任务处理器。

### Example

```typescript
import {
    SchedulerDelayedTaskAdminService,
    Configuration,
    ListAvailableDelayedTasksReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new SchedulerDelayedTaskAdminService(configuration);

let listAvailableDelayedTasksReq: ListAvailableDelayedTasksReq; //

const { status, data } = await apiInstance.listAvailableDelayedTasks(
    listAvailableDelayedTasksReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **listAvailableDelayedTasksReq** | **ListAvailableDelayedTasksReq**|  | |


### Return type

**ListAvailableDelayedTasksResp**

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

# **listDelayedTaskVersions**
> ListDelayedTaskVersionsResp listDelayedTaskVersions(listDelayedTaskVersionsReq)

分页查询延迟任务历史版本。

### Example

```typescript
import {
    SchedulerDelayedTaskAdminService,
    Configuration,
    ListDelayedTaskVersionsReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new SchedulerDelayedTaskAdminService(configuration);

let listDelayedTaskVersionsReq: ListDelayedTaskVersionsReq; //

const { status, data } = await apiInstance.listDelayedTaskVersions(
    listDelayedTaskVersionsReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **listDelayedTaskVersionsReq** | **ListDelayedTaskVersionsReq**|  | |


### Return type

**ListDelayedTaskVersionsResp**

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

# **pageDelayedTaskExecutionRecords**
> PageDelayedTaskExecutionRecordsResp pageDelayedTaskExecutionRecords(pageDelayedTaskExecutionRecordsReq)

分页查询延迟任务执行记录。

### Example

```typescript
import {
    SchedulerDelayedTaskAdminService,
    Configuration,
    PageDelayedTaskExecutionRecordsReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new SchedulerDelayedTaskAdminService(configuration);

let pageDelayedTaskExecutionRecordsReq: PageDelayedTaskExecutionRecordsReq; //

const { status, data } = await apiInstance.pageDelayedTaskExecutionRecords(
    pageDelayedTaskExecutionRecordsReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageDelayedTaskExecutionRecordsReq** | **PageDelayedTaskExecutionRecordsReq**|  | |


### Return type

**PageDelayedTaskExecutionRecordsResp**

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

# **pageDelayedTasks**
> PageDelayedTasksResp pageDelayedTasks(pageDelayedTasksReq)

分页查询延迟任务配置。

### Example

```typescript
import {
    SchedulerDelayedTaskAdminService,
    Configuration,
    PageDelayedTasksReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new SchedulerDelayedTaskAdminService(configuration);

let pageDelayedTasksReq: PageDelayedTasksReq; //

const { status, data } = await apiInstance.pageDelayedTasks(
    pageDelayedTasksReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageDelayedTasksReq** | **PageDelayedTasksReq**|  | |


### Return type

**PageDelayedTasksResp**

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

# **scheduleDelayedTask**
> ScheduleDelayedTaskResp scheduleDelayedTask(scheduleDelayedTaskReq)

注册一次延迟任务执行。

### Example

```typescript
import {
    SchedulerDelayedTaskAdminService,
    Configuration,
    ScheduleDelayedTaskReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new SchedulerDelayedTaskAdminService(configuration);

let scheduleDelayedTaskReq: ScheduleDelayedTaskReq; //

const { status, data } = await apiInstance.scheduleDelayedTask(
    scheduleDelayedTaskReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **scheduleDelayedTaskReq** | **ScheduleDelayedTaskReq**|  | |


### Return type

**ScheduleDelayedTaskResp**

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

# **triggerDelayedTask**
> TriggerDelayedTaskResp triggerDelayedTask(triggerDelayedTaskReq)

按指定参数立即触发一次延迟任务。

### Example

```typescript
import {
    SchedulerDelayedTaskAdminService,
    Configuration,
    TriggerDelayedTaskReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new SchedulerDelayedTaskAdminService(configuration);

let triggerDelayedTaskReq: TriggerDelayedTaskReq; //

const { status, data } = await apiInstance.triggerDelayedTask(
    triggerDelayedTaskReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **triggerDelayedTaskReq** | **TriggerDelayedTaskReq**|  | |


### Return type

**TriggerDelayedTaskResp**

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

# **upsertDelayedTask**
> UpsertDelayedTaskResp upsertDelayedTask(upsertDelayedTaskReq)

创建或更新延迟任务配置。

### Example

```typescript
import {
    SchedulerDelayedTaskAdminService,
    Configuration,
    UpsertDelayedTaskReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new SchedulerDelayedTaskAdminService(configuration);

let upsertDelayedTaskReq: UpsertDelayedTaskReq; //

const { status, data } = await apiInstance.upsertDelayedTask(
    upsertDelayedTaskReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **upsertDelayedTaskReq** | **UpsertDelayedTaskReq**|  | |


### Return type

**UpsertDelayedTaskResp**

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

