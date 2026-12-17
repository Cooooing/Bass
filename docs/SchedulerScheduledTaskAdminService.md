# SchedulerScheduledTaskAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**cancelScheduledTaskExecution**](SchedulerScheduledTaskAdminService.md#cancelScheduledTaskExecution) | **POST** /v1/admin/scheduler/scheduled-task-records/cancel |  |
| [**cancelScheduledTaskExecutionWithHttpInfo**](SchedulerScheduledTaskAdminService.md#cancelScheduledTaskExecutionWithHttpInfo) | **POST** /v1/admin/scheduler/scheduled-task-records/cancel |  |
| [**getScheduledTask**](SchedulerScheduledTaskAdminService.md#getScheduledTask) | **POST** /v1/admin/scheduler/scheduled-tasks/get |  |
| [**getScheduledTaskWithHttpInfo**](SchedulerScheduledTaskAdminService.md#getScheduledTaskWithHttpInfo) | **POST** /v1/admin/scheduler/scheduled-tasks/get |  |
| [**listAvailableScheduledTasks**](SchedulerScheduledTaskAdminService.md#listAvailableScheduledTasks) | **POST** /v1/admin/scheduler/scheduled-tasks/available |  |
| [**listAvailableScheduledTasksWithHttpInfo**](SchedulerScheduledTaskAdminService.md#listAvailableScheduledTasksWithHttpInfo) | **POST** /v1/admin/scheduler/scheduled-tasks/available |  |
| [**listScheduledTaskVersions**](SchedulerScheduledTaskAdminService.md#listScheduledTaskVersions) | **POST** /v1/admin/scheduler/scheduled-tasks/versions |  |
| [**listScheduledTaskVersionsWithHttpInfo**](SchedulerScheduledTaskAdminService.md#listScheduledTaskVersionsWithHttpInfo) | **POST** /v1/admin/scheduler/scheduled-tasks/versions |  |
| [**pageScheduledTaskExecutionRecords**](SchedulerScheduledTaskAdminService.md#pageScheduledTaskExecutionRecords) | **POST** /v1/admin/scheduler/scheduled-task-records/page |  |
| [**pageScheduledTaskExecutionRecordsWithHttpInfo**](SchedulerScheduledTaskAdminService.md#pageScheduledTaskExecutionRecordsWithHttpInfo) | **POST** /v1/admin/scheduler/scheduled-task-records/page |  |
| [**pageScheduledTasks**](SchedulerScheduledTaskAdminService.md#pageScheduledTasks) | **POST** /v1/admin/scheduler/scheduled-tasks/page |  |
| [**pageScheduledTasksWithHttpInfo**](SchedulerScheduledTaskAdminService.md#pageScheduledTasksWithHttpInfo) | **POST** /v1/admin/scheduler/scheduled-tasks/page |  |
| [**triggerScheduledTask**](SchedulerScheduledTaskAdminService.md#triggerScheduledTask) | **POST** /v1/admin/scheduler/scheduled-tasks/trigger |  |
| [**triggerScheduledTaskWithHttpInfo**](SchedulerScheduledTaskAdminService.md#triggerScheduledTaskWithHttpInfo) | **POST** /v1/admin/scheduler/scheduled-tasks/trigger |  |
| [**upsertScheduledTask**](SchedulerScheduledTaskAdminService.md#upsertScheduledTask) | **POST** /v1/admin/scheduler/scheduled-tasks |  |
| [**upsertScheduledTaskWithHttpInfo**](SchedulerScheduledTaskAdminService.md#upsertScheduledTaskWithHttpInfo) | **POST** /v1/admin/scheduler/scheduled-tasks |  |



## cancelScheduledTaskExecution

> CancelScheduledTaskExecutionResp cancelScheduledTaskExecution(cancelScheduledTaskExecutionRequest)



取消尚可取消的定时任务执行记录。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerScheduledTaskAdminService apiInstance = new SchedulerScheduledTaskAdminService(defaultClient);
        CancelScheduledTaskExecutionReq cancelScheduledTaskExecutionReq = new CancelScheduledTaskExecutionReq(); // CancelScheduledTaskExecutionReq | 
        try {
            APIcancelScheduledTaskExecutionRequest request = APIcancelScheduledTaskExecutionRequest.newBuilder()
                .cancelScheduledTaskExecutionReq(cancelScheduledTaskExecutionReq)
                .build();
            CancelScheduledTaskExecutionResp result = apiInstance.cancelScheduledTaskExecution(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerScheduledTaskAdminService#cancelScheduledTaskExecution");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| cancelScheduledTaskExecutionRequest | [**APIcancelScheduledTaskExecutionRequest**](SchedulerScheduledTaskAdminService.md#APIcancelScheduledTaskExecutionRequest)|-|-|

### Return type

[**CancelScheduledTaskExecutionResp**](CancelScheduledTaskExecutionResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## cancelScheduledTaskExecutionWithHttpInfo

> ApiResponse<CancelScheduledTaskExecutionResp> cancelScheduledTaskExecutionWithHttpInfo(cancelScheduledTaskExecutionRequest)



取消尚可取消的定时任务执行记录。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerScheduledTaskAdminService apiInstance = new SchedulerScheduledTaskAdminService(defaultClient);
        CancelScheduledTaskExecutionReq cancelScheduledTaskExecutionReq = new CancelScheduledTaskExecutionReq(); // CancelScheduledTaskExecutionReq | 
        try {
            APIcancelScheduledTaskExecutionRequest request = APIcancelScheduledTaskExecutionRequest.newBuilder()
                .cancelScheduledTaskExecutionReq(cancelScheduledTaskExecutionReq)
                .build();
            ApiResponse<CancelScheduledTaskExecutionResp> response = apiInstance.cancelScheduledTaskExecutionWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerScheduledTaskAdminService#cancelScheduledTaskExecution");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| cancelScheduledTaskExecutionRequest | [**APIcancelScheduledTaskExecutionRequest**](SchedulerScheduledTaskAdminService.md#APIcancelScheduledTaskExecutionRequest)|-|-|

### Return type

ApiResponse<[**CancelScheduledTaskExecutionResp**](CancelScheduledTaskExecutionResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIcancelScheduledTaskExecutionRequest"></a>
## APIcancelScheduledTaskExecutionRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **cancelScheduledTaskExecutionReq** | [**CancelScheduledTaskExecutionReq**](CancelScheduledTaskExecutionReq.md) |  | |



## getScheduledTask

> GetScheduledTaskResp getScheduledTask(getScheduledTaskRequest)



查询指定定时任务配置。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerScheduledTaskAdminService apiInstance = new SchedulerScheduledTaskAdminService(defaultClient);
        GetScheduledTaskReq getScheduledTaskReq = new GetScheduledTaskReq(); // GetScheduledTaskReq | 
        try {
            APIgetScheduledTaskRequest request = APIgetScheduledTaskRequest.newBuilder()
                .getScheduledTaskReq(getScheduledTaskReq)
                .build();
            GetScheduledTaskResp result = apiInstance.getScheduledTask(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerScheduledTaskAdminService#getScheduledTask");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| getScheduledTaskRequest | [**APIgetScheduledTaskRequest**](SchedulerScheduledTaskAdminService.md#APIgetScheduledTaskRequest)|-|-|

### Return type

[**GetScheduledTaskResp**](GetScheduledTaskResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## getScheduledTaskWithHttpInfo

> ApiResponse<GetScheduledTaskResp> getScheduledTaskWithHttpInfo(getScheduledTaskRequest)



查询指定定时任务配置。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerScheduledTaskAdminService apiInstance = new SchedulerScheduledTaskAdminService(defaultClient);
        GetScheduledTaskReq getScheduledTaskReq = new GetScheduledTaskReq(); // GetScheduledTaskReq | 
        try {
            APIgetScheduledTaskRequest request = APIgetScheduledTaskRequest.newBuilder()
                .getScheduledTaskReq(getScheduledTaskReq)
                .build();
            ApiResponse<GetScheduledTaskResp> response = apiInstance.getScheduledTaskWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerScheduledTaskAdminService#getScheduledTask");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| getScheduledTaskRequest | [**APIgetScheduledTaskRequest**](SchedulerScheduledTaskAdminService.md#APIgetScheduledTaskRequest)|-|-|

### Return type

ApiResponse<[**GetScheduledTaskResp**](GetScheduledTaskResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIgetScheduledTaskRequest"></a>
## APIgetScheduledTaskRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **getScheduledTaskReq** | [**GetScheduledTaskReq**](GetScheduledTaskReq.md) |  | |



## listAvailableScheduledTasks

> ListAvailableScheduledTasksResp listAvailableScheduledTasks(listAvailableScheduledTasksRequest)



查询代码中已注册的定时任务处理器。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerScheduledTaskAdminService apiInstance = new SchedulerScheduledTaskAdminService(defaultClient);
        ListAvailableScheduledTasksReq listAvailableScheduledTasksReq = new ListAvailableScheduledTasksReq(); // ListAvailableScheduledTasksReq | 
        try {
            APIlistAvailableScheduledTasksRequest request = APIlistAvailableScheduledTasksRequest.newBuilder()
                .listAvailableScheduledTasksReq(listAvailableScheduledTasksReq)
                .build();
            ListAvailableScheduledTasksResp result = apiInstance.listAvailableScheduledTasks(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerScheduledTaskAdminService#listAvailableScheduledTasks");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| listAvailableScheduledTasksRequest | [**APIlistAvailableScheduledTasksRequest**](SchedulerScheduledTaskAdminService.md#APIlistAvailableScheduledTasksRequest)|-|-|

### Return type

[**ListAvailableScheduledTasksResp**](ListAvailableScheduledTasksResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## listAvailableScheduledTasksWithHttpInfo

> ApiResponse<ListAvailableScheduledTasksResp> listAvailableScheduledTasksWithHttpInfo(listAvailableScheduledTasksRequest)



查询代码中已注册的定时任务处理器。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerScheduledTaskAdminService apiInstance = new SchedulerScheduledTaskAdminService(defaultClient);
        ListAvailableScheduledTasksReq listAvailableScheduledTasksReq = new ListAvailableScheduledTasksReq(); // ListAvailableScheduledTasksReq | 
        try {
            APIlistAvailableScheduledTasksRequest request = APIlistAvailableScheduledTasksRequest.newBuilder()
                .listAvailableScheduledTasksReq(listAvailableScheduledTasksReq)
                .build();
            ApiResponse<ListAvailableScheduledTasksResp> response = apiInstance.listAvailableScheduledTasksWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerScheduledTaskAdminService#listAvailableScheduledTasks");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| listAvailableScheduledTasksRequest | [**APIlistAvailableScheduledTasksRequest**](SchedulerScheduledTaskAdminService.md#APIlistAvailableScheduledTasksRequest)|-|-|

### Return type

ApiResponse<[**ListAvailableScheduledTasksResp**](ListAvailableScheduledTasksResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIlistAvailableScheduledTasksRequest"></a>
## APIlistAvailableScheduledTasksRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **listAvailableScheduledTasksReq** | [**ListAvailableScheduledTasksReq**](ListAvailableScheduledTasksReq.md) |  | |



## listScheduledTaskVersions

> ListScheduledTaskVersionsResp listScheduledTaskVersions(listScheduledTaskVersionsRequest)



分页查询定时任务历史版本。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerScheduledTaskAdminService apiInstance = new SchedulerScheduledTaskAdminService(defaultClient);
        ListScheduledTaskVersionsReq listScheduledTaskVersionsReq = new ListScheduledTaskVersionsReq(); // ListScheduledTaskVersionsReq | 
        try {
            APIlistScheduledTaskVersionsRequest request = APIlistScheduledTaskVersionsRequest.newBuilder()
                .listScheduledTaskVersionsReq(listScheduledTaskVersionsReq)
                .build();
            ListScheduledTaskVersionsResp result = apiInstance.listScheduledTaskVersions(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerScheduledTaskAdminService#listScheduledTaskVersions");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| listScheduledTaskVersionsRequest | [**APIlistScheduledTaskVersionsRequest**](SchedulerScheduledTaskAdminService.md#APIlistScheduledTaskVersionsRequest)|-|-|

### Return type

[**ListScheduledTaskVersionsResp**](ListScheduledTaskVersionsResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## listScheduledTaskVersionsWithHttpInfo

> ApiResponse<ListScheduledTaskVersionsResp> listScheduledTaskVersionsWithHttpInfo(listScheduledTaskVersionsRequest)



分页查询定时任务历史版本。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerScheduledTaskAdminService apiInstance = new SchedulerScheduledTaskAdminService(defaultClient);
        ListScheduledTaskVersionsReq listScheduledTaskVersionsReq = new ListScheduledTaskVersionsReq(); // ListScheduledTaskVersionsReq | 
        try {
            APIlistScheduledTaskVersionsRequest request = APIlistScheduledTaskVersionsRequest.newBuilder()
                .listScheduledTaskVersionsReq(listScheduledTaskVersionsReq)
                .build();
            ApiResponse<ListScheduledTaskVersionsResp> response = apiInstance.listScheduledTaskVersionsWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerScheduledTaskAdminService#listScheduledTaskVersions");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| listScheduledTaskVersionsRequest | [**APIlistScheduledTaskVersionsRequest**](SchedulerScheduledTaskAdminService.md#APIlistScheduledTaskVersionsRequest)|-|-|

### Return type

ApiResponse<[**ListScheduledTaskVersionsResp**](ListScheduledTaskVersionsResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIlistScheduledTaskVersionsRequest"></a>
## APIlistScheduledTaskVersionsRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **listScheduledTaskVersionsReq** | [**ListScheduledTaskVersionsReq**](ListScheduledTaskVersionsReq.md) |  | |



## pageScheduledTaskExecutionRecords

> PageScheduledTaskExecutionRecordsResp pageScheduledTaskExecutionRecords(pageScheduledTaskExecutionRecordsRequest)



分页查询定时任务执行记录。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerScheduledTaskAdminService apiInstance = new SchedulerScheduledTaskAdminService(defaultClient);
        PageScheduledTaskExecutionRecordsReq pageScheduledTaskExecutionRecordsReq = new PageScheduledTaskExecutionRecordsReq(); // PageScheduledTaskExecutionRecordsReq | 
        try {
            APIpageScheduledTaskExecutionRecordsRequest request = APIpageScheduledTaskExecutionRecordsRequest.newBuilder()
                .pageScheduledTaskExecutionRecordsReq(pageScheduledTaskExecutionRecordsReq)
                .build();
            PageScheduledTaskExecutionRecordsResp result = apiInstance.pageScheduledTaskExecutionRecords(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerScheduledTaskAdminService#pageScheduledTaskExecutionRecords");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| pageScheduledTaskExecutionRecordsRequest | [**APIpageScheduledTaskExecutionRecordsRequest**](SchedulerScheduledTaskAdminService.md#APIpageScheduledTaskExecutionRecordsRequest)|-|-|

### Return type

[**PageScheduledTaskExecutionRecordsResp**](PageScheduledTaskExecutionRecordsResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageScheduledTaskExecutionRecordsWithHttpInfo

> ApiResponse<PageScheduledTaskExecutionRecordsResp> pageScheduledTaskExecutionRecordsWithHttpInfo(pageScheduledTaskExecutionRecordsRequest)



分页查询定时任务执行记录。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerScheduledTaskAdminService apiInstance = new SchedulerScheduledTaskAdminService(defaultClient);
        PageScheduledTaskExecutionRecordsReq pageScheduledTaskExecutionRecordsReq = new PageScheduledTaskExecutionRecordsReq(); // PageScheduledTaskExecutionRecordsReq | 
        try {
            APIpageScheduledTaskExecutionRecordsRequest request = APIpageScheduledTaskExecutionRecordsRequest.newBuilder()
                .pageScheduledTaskExecutionRecordsReq(pageScheduledTaskExecutionRecordsReq)
                .build();
            ApiResponse<PageScheduledTaskExecutionRecordsResp> response = apiInstance.pageScheduledTaskExecutionRecordsWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerScheduledTaskAdminService#pageScheduledTaskExecutionRecords");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| pageScheduledTaskExecutionRecordsRequest | [**APIpageScheduledTaskExecutionRecordsRequest**](SchedulerScheduledTaskAdminService.md#APIpageScheduledTaskExecutionRecordsRequest)|-|-|

### Return type

ApiResponse<[**PageScheduledTaskExecutionRecordsResp**](PageScheduledTaskExecutionRecordsResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageScheduledTaskExecutionRecordsRequest"></a>
## APIpageScheduledTaskExecutionRecordsRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageScheduledTaskExecutionRecordsReq** | [**PageScheduledTaskExecutionRecordsReq**](PageScheduledTaskExecutionRecordsReq.md) |  | |



## pageScheduledTasks

> PageScheduledTasksResp pageScheduledTasks(pageScheduledTasksRequest)



分页查询定时任务配置。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerScheduledTaskAdminService apiInstance = new SchedulerScheduledTaskAdminService(defaultClient);
        PageScheduledTasksReq pageScheduledTasksReq = new PageScheduledTasksReq(); // PageScheduledTasksReq | 
        try {
            APIpageScheduledTasksRequest request = APIpageScheduledTasksRequest.newBuilder()
                .pageScheduledTasksReq(pageScheduledTasksReq)
                .build();
            PageScheduledTasksResp result = apiInstance.pageScheduledTasks(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerScheduledTaskAdminService#pageScheduledTasks");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| pageScheduledTasksRequest | [**APIpageScheduledTasksRequest**](SchedulerScheduledTaskAdminService.md#APIpageScheduledTasksRequest)|-|-|

### Return type

[**PageScheduledTasksResp**](PageScheduledTasksResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageScheduledTasksWithHttpInfo

> ApiResponse<PageScheduledTasksResp> pageScheduledTasksWithHttpInfo(pageScheduledTasksRequest)



分页查询定时任务配置。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerScheduledTaskAdminService apiInstance = new SchedulerScheduledTaskAdminService(defaultClient);
        PageScheduledTasksReq pageScheduledTasksReq = new PageScheduledTasksReq(); // PageScheduledTasksReq | 
        try {
            APIpageScheduledTasksRequest request = APIpageScheduledTasksRequest.newBuilder()
                .pageScheduledTasksReq(pageScheduledTasksReq)
                .build();
            ApiResponse<PageScheduledTasksResp> response = apiInstance.pageScheduledTasksWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerScheduledTaskAdminService#pageScheduledTasks");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| pageScheduledTasksRequest | [**APIpageScheduledTasksRequest**](SchedulerScheduledTaskAdminService.md#APIpageScheduledTasksRequest)|-|-|

### Return type

ApiResponse<[**PageScheduledTasksResp**](PageScheduledTasksResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageScheduledTasksRequest"></a>
## APIpageScheduledTasksRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageScheduledTasksReq** | [**PageScheduledTasksReq**](PageScheduledTasksReq.md) |  | |



## triggerScheduledTask

> TriggerScheduledTaskResp triggerScheduledTask(triggerScheduledTaskRequest)



按指定参数手动触发一次定时任务。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerScheduledTaskAdminService apiInstance = new SchedulerScheduledTaskAdminService(defaultClient);
        TriggerScheduledTaskReq triggerScheduledTaskReq = new TriggerScheduledTaskReq(); // TriggerScheduledTaskReq | 
        try {
            APItriggerScheduledTaskRequest request = APItriggerScheduledTaskRequest.newBuilder()
                .triggerScheduledTaskReq(triggerScheduledTaskReq)
                .build();
            TriggerScheduledTaskResp result = apiInstance.triggerScheduledTask(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerScheduledTaskAdminService#triggerScheduledTask");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| triggerScheduledTaskRequest | [**APItriggerScheduledTaskRequest**](SchedulerScheduledTaskAdminService.md#APItriggerScheduledTaskRequest)|-|-|

### Return type

[**TriggerScheduledTaskResp**](TriggerScheduledTaskResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## triggerScheduledTaskWithHttpInfo

> ApiResponse<TriggerScheduledTaskResp> triggerScheduledTaskWithHttpInfo(triggerScheduledTaskRequest)



按指定参数手动触发一次定时任务。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerScheduledTaskAdminService apiInstance = new SchedulerScheduledTaskAdminService(defaultClient);
        TriggerScheduledTaskReq triggerScheduledTaskReq = new TriggerScheduledTaskReq(); // TriggerScheduledTaskReq | 
        try {
            APItriggerScheduledTaskRequest request = APItriggerScheduledTaskRequest.newBuilder()
                .triggerScheduledTaskReq(triggerScheduledTaskReq)
                .build();
            ApiResponse<TriggerScheduledTaskResp> response = apiInstance.triggerScheduledTaskWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerScheduledTaskAdminService#triggerScheduledTask");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| triggerScheduledTaskRequest | [**APItriggerScheduledTaskRequest**](SchedulerScheduledTaskAdminService.md#APItriggerScheduledTaskRequest)|-|-|

### Return type

ApiResponse<[**TriggerScheduledTaskResp**](TriggerScheduledTaskResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APItriggerScheduledTaskRequest"></a>
## APItriggerScheduledTaskRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **triggerScheduledTaskReq** | [**TriggerScheduledTaskReq**](TriggerScheduledTaskReq.md) |  | |



## upsertScheduledTask

> UpsertScheduledTaskResp upsertScheduledTask(upsertScheduledTaskRequest)



创建或更新定时任务配置。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerScheduledTaskAdminService apiInstance = new SchedulerScheduledTaskAdminService(defaultClient);
        UpsertScheduledTaskReq upsertScheduledTaskReq = new UpsertScheduledTaskReq(); // UpsertScheduledTaskReq | 
        try {
            APIupsertScheduledTaskRequest request = APIupsertScheduledTaskRequest.newBuilder()
                .upsertScheduledTaskReq(upsertScheduledTaskReq)
                .build();
            UpsertScheduledTaskResp result = apiInstance.upsertScheduledTask(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerScheduledTaskAdminService#upsertScheduledTask");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| upsertScheduledTaskRequest | [**APIupsertScheduledTaskRequest**](SchedulerScheduledTaskAdminService.md#APIupsertScheduledTaskRequest)|-|-|

### Return type

[**UpsertScheduledTaskResp**](UpsertScheduledTaskResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## upsertScheduledTaskWithHttpInfo

> ApiResponse<UpsertScheduledTaskResp> upsertScheduledTaskWithHttpInfo(upsertScheduledTaskRequest)



创建或更新定时任务配置。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService;
import com.bass.bbs.api.SchedulerScheduledTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerScheduledTaskAdminService apiInstance = new SchedulerScheduledTaskAdminService(defaultClient);
        UpsertScheduledTaskReq upsertScheduledTaskReq = new UpsertScheduledTaskReq(); // UpsertScheduledTaskReq | 
        try {
            APIupsertScheduledTaskRequest request = APIupsertScheduledTaskRequest.newBuilder()
                .upsertScheduledTaskReq(upsertScheduledTaskReq)
                .build();
            ApiResponse<UpsertScheduledTaskResp> response = apiInstance.upsertScheduledTaskWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerScheduledTaskAdminService#upsertScheduledTask");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| upsertScheduledTaskRequest | [**APIupsertScheduledTaskRequest**](SchedulerScheduledTaskAdminService.md#APIupsertScheduledTaskRequest)|-|-|

### Return type

ApiResponse<[**UpsertScheduledTaskResp**](UpsertScheduledTaskResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIupsertScheduledTaskRequest"></a>
## APIupsertScheduledTaskRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **upsertScheduledTaskReq** | [**UpsertScheduledTaskReq**](UpsertScheduledTaskReq.md) |  | |


