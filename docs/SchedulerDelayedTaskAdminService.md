# SchedulerDelayedTaskAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**cancelDelayedTaskExecution**](SchedulerDelayedTaskAdminService.md#cancelDelayedTaskExecution) | **POST** /v1/admin/scheduler/delayed-task-records/cancel |  |
| [**cancelDelayedTaskExecutionWithHttpInfo**](SchedulerDelayedTaskAdminService.md#cancelDelayedTaskExecutionWithHttpInfo) | **POST** /v1/admin/scheduler/delayed-task-records/cancel |  |
| [**getDelayedTask**](SchedulerDelayedTaskAdminService.md#getDelayedTask) | **POST** /v1/admin/scheduler/delayed-tasks/get |  |
| [**getDelayedTaskWithHttpInfo**](SchedulerDelayedTaskAdminService.md#getDelayedTaskWithHttpInfo) | **POST** /v1/admin/scheduler/delayed-tasks/get |  |
| [**listAvailableDelayedTasks**](SchedulerDelayedTaskAdminService.md#listAvailableDelayedTasks) | **POST** /v1/admin/scheduler/delayed-tasks/available |  |
| [**listAvailableDelayedTasksWithHttpInfo**](SchedulerDelayedTaskAdminService.md#listAvailableDelayedTasksWithHttpInfo) | **POST** /v1/admin/scheduler/delayed-tasks/available |  |
| [**listDelayedTaskVersions**](SchedulerDelayedTaskAdminService.md#listDelayedTaskVersions) | **POST** /v1/admin/scheduler/delayed-tasks/versions |  |
| [**listDelayedTaskVersionsWithHttpInfo**](SchedulerDelayedTaskAdminService.md#listDelayedTaskVersionsWithHttpInfo) | **POST** /v1/admin/scheduler/delayed-tasks/versions |  |
| [**pageDelayedTaskExecutionRecords**](SchedulerDelayedTaskAdminService.md#pageDelayedTaskExecutionRecords) | **POST** /v1/admin/scheduler/delayed-task-records/page |  |
| [**pageDelayedTaskExecutionRecordsWithHttpInfo**](SchedulerDelayedTaskAdminService.md#pageDelayedTaskExecutionRecordsWithHttpInfo) | **POST** /v1/admin/scheduler/delayed-task-records/page |  |
| [**pageDelayedTasks**](SchedulerDelayedTaskAdminService.md#pageDelayedTasks) | **POST** /v1/admin/scheduler/delayed-tasks/page |  |
| [**pageDelayedTasksWithHttpInfo**](SchedulerDelayedTaskAdminService.md#pageDelayedTasksWithHttpInfo) | **POST** /v1/admin/scheduler/delayed-tasks/page |  |
| [**scheduleDelayedTask**](SchedulerDelayedTaskAdminService.md#scheduleDelayedTask) | **POST** /v1/admin/scheduler/delayed-tasks/schedule |  |
| [**scheduleDelayedTaskWithHttpInfo**](SchedulerDelayedTaskAdminService.md#scheduleDelayedTaskWithHttpInfo) | **POST** /v1/admin/scheduler/delayed-tasks/schedule |  |
| [**triggerDelayedTask**](SchedulerDelayedTaskAdminService.md#triggerDelayedTask) | **POST** /v1/admin/scheduler/delayed-tasks/trigger |  |
| [**triggerDelayedTaskWithHttpInfo**](SchedulerDelayedTaskAdminService.md#triggerDelayedTaskWithHttpInfo) | **POST** /v1/admin/scheduler/delayed-tasks/trigger |  |
| [**upsertDelayedTask**](SchedulerDelayedTaskAdminService.md#upsertDelayedTask) | **POST** /v1/admin/scheduler/delayed-tasks |  |
| [**upsertDelayedTaskWithHttpInfo**](SchedulerDelayedTaskAdminService.md#upsertDelayedTaskWithHttpInfo) | **POST** /v1/admin/scheduler/delayed-tasks |  |



## cancelDelayedTaskExecution

> CancelDelayedTaskExecutionResp cancelDelayedTaskExecution(cancelDelayedTaskExecutionRequest)



取消尚可取消的延迟任务执行记录。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerDelayedTaskAdminService apiInstance = new SchedulerDelayedTaskAdminService(defaultClient);
        CancelDelayedTaskExecutionReq cancelDelayedTaskExecutionReq = new CancelDelayedTaskExecutionReq(); // CancelDelayedTaskExecutionReq | 
        try {
            APIcancelDelayedTaskExecutionRequest request = APIcancelDelayedTaskExecutionRequest.newBuilder()
                .cancelDelayedTaskExecutionReq(cancelDelayedTaskExecutionReq)
                .build();
            CancelDelayedTaskExecutionResp result = apiInstance.cancelDelayedTaskExecution(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerDelayedTaskAdminService#cancelDelayedTaskExecution");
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
| cancelDelayedTaskExecutionRequest | [**APIcancelDelayedTaskExecutionRequest**](SchedulerDelayedTaskAdminService.md#APIcancelDelayedTaskExecutionRequest)|-|-|

### Return type

[**CancelDelayedTaskExecutionResp**](CancelDelayedTaskExecutionResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## cancelDelayedTaskExecutionWithHttpInfo

> ApiResponse<CancelDelayedTaskExecutionResp> cancelDelayedTaskExecutionWithHttpInfo(cancelDelayedTaskExecutionRequest)



取消尚可取消的延迟任务执行记录。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerDelayedTaskAdminService apiInstance = new SchedulerDelayedTaskAdminService(defaultClient);
        CancelDelayedTaskExecutionReq cancelDelayedTaskExecutionReq = new CancelDelayedTaskExecutionReq(); // CancelDelayedTaskExecutionReq | 
        try {
            APIcancelDelayedTaskExecutionRequest request = APIcancelDelayedTaskExecutionRequest.newBuilder()
                .cancelDelayedTaskExecutionReq(cancelDelayedTaskExecutionReq)
                .build();
            ApiResponse<CancelDelayedTaskExecutionResp> response = apiInstance.cancelDelayedTaskExecutionWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerDelayedTaskAdminService#cancelDelayedTaskExecution");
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
| cancelDelayedTaskExecutionRequest | [**APIcancelDelayedTaskExecutionRequest**](SchedulerDelayedTaskAdminService.md#APIcancelDelayedTaskExecutionRequest)|-|-|

### Return type

ApiResponse<[**CancelDelayedTaskExecutionResp**](CancelDelayedTaskExecutionResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIcancelDelayedTaskExecutionRequest"></a>
## APIcancelDelayedTaskExecutionRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **cancelDelayedTaskExecutionReq** | [**CancelDelayedTaskExecutionReq**](CancelDelayedTaskExecutionReq.md) |  | |



## getDelayedTask

> GetDelayedTaskResp getDelayedTask(getDelayedTaskRequest)



查询指定延迟任务配置。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerDelayedTaskAdminService apiInstance = new SchedulerDelayedTaskAdminService(defaultClient);
        GetDelayedTaskReq getDelayedTaskReq = new GetDelayedTaskReq(); // GetDelayedTaskReq | 
        try {
            APIgetDelayedTaskRequest request = APIgetDelayedTaskRequest.newBuilder()
                .getDelayedTaskReq(getDelayedTaskReq)
                .build();
            GetDelayedTaskResp result = apiInstance.getDelayedTask(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerDelayedTaskAdminService#getDelayedTask");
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
| getDelayedTaskRequest | [**APIgetDelayedTaskRequest**](SchedulerDelayedTaskAdminService.md#APIgetDelayedTaskRequest)|-|-|

### Return type

[**GetDelayedTaskResp**](GetDelayedTaskResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## getDelayedTaskWithHttpInfo

> ApiResponse<GetDelayedTaskResp> getDelayedTaskWithHttpInfo(getDelayedTaskRequest)



查询指定延迟任务配置。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerDelayedTaskAdminService apiInstance = new SchedulerDelayedTaskAdminService(defaultClient);
        GetDelayedTaskReq getDelayedTaskReq = new GetDelayedTaskReq(); // GetDelayedTaskReq | 
        try {
            APIgetDelayedTaskRequest request = APIgetDelayedTaskRequest.newBuilder()
                .getDelayedTaskReq(getDelayedTaskReq)
                .build();
            ApiResponse<GetDelayedTaskResp> response = apiInstance.getDelayedTaskWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerDelayedTaskAdminService#getDelayedTask");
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
| getDelayedTaskRequest | [**APIgetDelayedTaskRequest**](SchedulerDelayedTaskAdminService.md#APIgetDelayedTaskRequest)|-|-|

### Return type

ApiResponse<[**GetDelayedTaskResp**](GetDelayedTaskResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIgetDelayedTaskRequest"></a>
## APIgetDelayedTaskRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **getDelayedTaskReq** | [**GetDelayedTaskReq**](GetDelayedTaskReq.md) |  | |



## listAvailableDelayedTasks

> ListAvailableDelayedTasksResp listAvailableDelayedTasks(listAvailableDelayedTasksRequest)



查询代码中已注册的延迟任务处理器。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerDelayedTaskAdminService apiInstance = new SchedulerDelayedTaskAdminService(defaultClient);
        ListAvailableDelayedTasksReq listAvailableDelayedTasksReq = new ListAvailableDelayedTasksReq(); // ListAvailableDelayedTasksReq | 
        try {
            APIlistAvailableDelayedTasksRequest request = APIlistAvailableDelayedTasksRequest.newBuilder()
                .listAvailableDelayedTasksReq(listAvailableDelayedTasksReq)
                .build();
            ListAvailableDelayedTasksResp result = apiInstance.listAvailableDelayedTasks(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerDelayedTaskAdminService#listAvailableDelayedTasks");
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
| listAvailableDelayedTasksRequest | [**APIlistAvailableDelayedTasksRequest**](SchedulerDelayedTaskAdminService.md#APIlistAvailableDelayedTasksRequest)|-|-|

### Return type

[**ListAvailableDelayedTasksResp**](ListAvailableDelayedTasksResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## listAvailableDelayedTasksWithHttpInfo

> ApiResponse<ListAvailableDelayedTasksResp> listAvailableDelayedTasksWithHttpInfo(listAvailableDelayedTasksRequest)



查询代码中已注册的延迟任务处理器。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerDelayedTaskAdminService apiInstance = new SchedulerDelayedTaskAdminService(defaultClient);
        ListAvailableDelayedTasksReq listAvailableDelayedTasksReq = new ListAvailableDelayedTasksReq(); // ListAvailableDelayedTasksReq | 
        try {
            APIlistAvailableDelayedTasksRequest request = APIlistAvailableDelayedTasksRequest.newBuilder()
                .listAvailableDelayedTasksReq(listAvailableDelayedTasksReq)
                .build();
            ApiResponse<ListAvailableDelayedTasksResp> response = apiInstance.listAvailableDelayedTasksWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerDelayedTaskAdminService#listAvailableDelayedTasks");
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
| listAvailableDelayedTasksRequest | [**APIlistAvailableDelayedTasksRequest**](SchedulerDelayedTaskAdminService.md#APIlistAvailableDelayedTasksRequest)|-|-|

### Return type

ApiResponse<[**ListAvailableDelayedTasksResp**](ListAvailableDelayedTasksResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIlistAvailableDelayedTasksRequest"></a>
## APIlistAvailableDelayedTasksRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **listAvailableDelayedTasksReq** | [**ListAvailableDelayedTasksReq**](ListAvailableDelayedTasksReq.md) |  | |



## listDelayedTaskVersions

> ListDelayedTaskVersionsResp listDelayedTaskVersions(listDelayedTaskVersionsRequest)



分页查询延迟任务历史版本。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerDelayedTaskAdminService apiInstance = new SchedulerDelayedTaskAdminService(defaultClient);
        ListDelayedTaskVersionsReq listDelayedTaskVersionsReq = new ListDelayedTaskVersionsReq(); // ListDelayedTaskVersionsReq | 
        try {
            APIlistDelayedTaskVersionsRequest request = APIlistDelayedTaskVersionsRequest.newBuilder()
                .listDelayedTaskVersionsReq(listDelayedTaskVersionsReq)
                .build();
            ListDelayedTaskVersionsResp result = apiInstance.listDelayedTaskVersions(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerDelayedTaskAdminService#listDelayedTaskVersions");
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
| listDelayedTaskVersionsRequest | [**APIlistDelayedTaskVersionsRequest**](SchedulerDelayedTaskAdminService.md#APIlistDelayedTaskVersionsRequest)|-|-|

### Return type

[**ListDelayedTaskVersionsResp**](ListDelayedTaskVersionsResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## listDelayedTaskVersionsWithHttpInfo

> ApiResponse<ListDelayedTaskVersionsResp> listDelayedTaskVersionsWithHttpInfo(listDelayedTaskVersionsRequest)



分页查询延迟任务历史版本。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerDelayedTaskAdminService apiInstance = new SchedulerDelayedTaskAdminService(defaultClient);
        ListDelayedTaskVersionsReq listDelayedTaskVersionsReq = new ListDelayedTaskVersionsReq(); // ListDelayedTaskVersionsReq | 
        try {
            APIlistDelayedTaskVersionsRequest request = APIlistDelayedTaskVersionsRequest.newBuilder()
                .listDelayedTaskVersionsReq(listDelayedTaskVersionsReq)
                .build();
            ApiResponse<ListDelayedTaskVersionsResp> response = apiInstance.listDelayedTaskVersionsWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerDelayedTaskAdminService#listDelayedTaskVersions");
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
| listDelayedTaskVersionsRequest | [**APIlistDelayedTaskVersionsRequest**](SchedulerDelayedTaskAdminService.md#APIlistDelayedTaskVersionsRequest)|-|-|

### Return type

ApiResponse<[**ListDelayedTaskVersionsResp**](ListDelayedTaskVersionsResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIlistDelayedTaskVersionsRequest"></a>
## APIlistDelayedTaskVersionsRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **listDelayedTaskVersionsReq** | [**ListDelayedTaskVersionsReq**](ListDelayedTaskVersionsReq.md) |  | |



## pageDelayedTaskExecutionRecords

> PageDelayedTaskExecutionRecordsResp pageDelayedTaskExecutionRecords(pageDelayedTaskExecutionRecordsRequest)



分页查询延迟任务执行记录。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerDelayedTaskAdminService apiInstance = new SchedulerDelayedTaskAdminService(defaultClient);
        PageDelayedTaskExecutionRecordsReq pageDelayedTaskExecutionRecordsReq = new PageDelayedTaskExecutionRecordsReq(); // PageDelayedTaskExecutionRecordsReq | 
        try {
            APIpageDelayedTaskExecutionRecordsRequest request = APIpageDelayedTaskExecutionRecordsRequest.newBuilder()
                .pageDelayedTaskExecutionRecordsReq(pageDelayedTaskExecutionRecordsReq)
                .build();
            PageDelayedTaskExecutionRecordsResp result = apiInstance.pageDelayedTaskExecutionRecords(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerDelayedTaskAdminService#pageDelayedTaskExecutionRecords");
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
| pageDelayedTaskExecutionRecordsRequest | [**APIpageDelayedTaskExecutionRecordsRequest**](SchedulerDelayedTaskAdminService.md#APIpageDelayedTaskExecutionRecordsRequest)|-|-|

### Return type

[**PageDelayedTaskExecutionRecordsResp**](PageDelayedTaskExecutionRecordsResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageDelayedTaskExecutionRecordsWithHttpInfo

> ApiResponse<PageDelayedTaskExecutionRecordsResp> pageDelayedTaskExecutionRecordsWithHttpInfo(pageDelayedTaskExecutionRecordsRequest)



分页查询延迟任务执行记录。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerDelayedTaskAdminService apiInstance = new SchedulerDelayedTaskAdminService(defaultClient);
        PageDelayedTaskExecutionRecordsReq pageDelayedTaskExecutionRecordsReq = new PageDelayedTaskExecutionRecordsReq(); // PageDelayedTaskExecutionRecordsReq | 
        try {
            APIpageDelayedTaskExecutionRecordsRequest request = APIpageDelayedTaskExecutionRecordsRequest.newBuilder()
                .pageDelayedTaskExecutionRecordsReq(pageDelayedTaskExecutionRecordsReq)
                .build();
            ApiResponse<PageDelayedTaskExecutionRecordsResp> response = apiInstance.pageDelayedTaskExecutionRecordsWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerDelayedTaskAdminService#pageDelayedTaskExecutionRecords");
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
| pageDelayedTaskExecutionRecordsRequest | [**APIpageDelayedTaskExecutionRecordsRequest**](SchedulerDelayedTaskAdminService.md#APIpageDelayedTaskExecutionRecordsRequest)|-|-|

### Return type

ApiResponse<[**PageDelayedTaskExecutionRecordsResp**](PageDelayedTaskExecutionRecordsResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageDelayedTaskExecutionRecordsRequest"></a>
## APIpageDelayedTaskExecutionRecordsRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageDelayedTaskExecutionRecordsReq** | [**PageDelayedTaskExecutionRecordsReq**](PageDelayedTaskExecutionRecordsReq.md) |  | |



## pageDelayedTasks

> PageDelayedTasksResp pageDelayedTasks(pageDelayedTasksRequest)



分页查询延迟任务配置。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerDelayedTaskAdminService apiInstance = new SchedulerDelayedTaskAdminService(defaultClient);
        PageDelayedTasksReq pageDelayedTasksReq = new PageDelayedTasksReq(); // PageDelayedTasksReq | 
        try {
            APIpageDelayedTasksRequest request = APIpageDelayedTasksRequest.newBuilder()
                .pageDelayedTasksReq(pageDelayedTasksReq)
                .build();
            PageDelayedTasksResp result = apiInstance.pageDelayedTasks(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerDelayedTaskAdminService#pageDelayedTasks");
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
| pageDelayedTasksRequest | [**APIpageDelayedTasksRequest**](SchedulerDelayedTaskAdminService.md#APIpageDelayedTasksRequest)|-|-|

### Return type

[**PageDelayedTasksResp**](PageDelayedTasksResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageDelayedTasksWithHttpInfo

> ApiResponse<PageDelayedTasksResp> pageDelayedTasksWithHttpInfo(pageDelayedTasksRequest)



分页查询延迟任务配置。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerDelayedTaskAdminService apiInstance = new SchedulerDelayedTaskAdminService(defaultClient);
        PageDelayedTasksReq pageDelayedTasksReq = new PageDelayedTasksReq(); // PageDelayedTasksReq | 
        try {
            APIpageDelayedTasksRequest request = APIpageDelayedTasksRequest.newBuilder()
                .pageDelayedTasksReq(pageDelayedTasksReq)
                .build();
            ApiResponse<PageDelayedTasksResp> response = apiInstance.pageDelayedTasksWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerDelayedTaskAdminService#pageDelayedTasks");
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
| pageDelayedTasksRequest | [**APIpageDelayedTasksRequest**](SchedulerDelayedTaskAdminService.md#APIpageDelayedTasksRequest)|-|-|

### Return type

ApiResponse<[**PageDelayedTasksResp**](PageDelayedTasksResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageDelayedTasksRequest"></a>
## APIpageDelayedTasksRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageDelayedTasksReq** | [**PageDelayedTasksReq**](PageDelayedTasksReq.md) |  | |



## scheduleDelayedTask

> ScheduleDelayedTaskResp scheduleDelayedTask(scheduleDelayedTaskRequest)



注册一次延迟任务执行。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerDelayedTaskAdminService apiInstance = new SchedulerDelayedTaskAdminService(defaultClient);
        ScheduleDelayedTaskReq scheduleDelayedTaskReq = new ScheduleDelayedTaskReq(); // ScheduleDelayedTaskReq | 
        try {
            APIscheduleDelayedTaskRequest request = APIscheduleDelayedTaskRequest.newBuilder()
                .scheduleDelayedTaskReq(scheduleDelayedTaskReq)
                .build();
            ScheduleDelayedTaskResp result = apiInstance.scheduleDelayedTask(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerDelayedTaskAdminService#scheduleDelayedTask");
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
| scheduleDelayedTaskRequest | [**APIscheduleDelayedTaskRequest**](SchedulerDelayedTaskAdminService.md#APIscheduleDelayedTaskRequest)|-|-|

### Return type

[**ScheduleDelayedTaskResp**](ScheduleDelayedTaskResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## scheduleDelayedTaskWithHttpInfo

> ApiResponse<ScheduleDelayedTaskResp> scheduleDelayedTaskWithHttpInfo(scheduleDelayedTaskRequest)



注册一次延迟任务执行。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerDelayedTaskAdminService apiInstance = new SchedulerDelayedTaskAdminService(defaultClient);
        ScheduleDelayedTaskReq scheduleDelayedTaskReq = new ScheduleDelayedTaskReq(); // ScheduleDelayedTaskReq | 
        try {
            APIscheduleDelayedTaskRequest request = APIscheduleDelayedTaskRequest.newBuilder()
                .scheduleDelayedTaskReq(scheduleDelayedTaskReq)
                .build();
            ApiResponse<ScheduleDelayedTaskResp> response = apiInstance.scheduleDelayedTaskWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerDelayedTaskAdminService#scheduleDelayedTask");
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
| scheduleDelayedTaskRequest | [**APIscheduleDelayedTaskRequest**](SchedulerDelayedTaskAdminService.md#APIscheduleDelayedTaskRequest)|-|-|

### Return type

ApiResponse<[**ScheduleDelayedTaskResp**](ScheduleDelayedTaskResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIscheduleDelayedTaskRequest"></a>
## APIscheduleDelayedTaskRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **scheduleDelayedTaskReq** | [**ScheduleDelayedTaskReq**](ScheduleDelayedTaskReq.md) |  | |



## triggerDelayedTask

> TriggerDelayedTaskResp triggerDelayedTask(triggerDelayedTaskRequest)



按指定参数立即触发一次延迟任务。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerDelayedTaskAdminService apiInstance = new SchedulerDelayedTaskAdminService(defaultClient);
        TriggerDelayedTaskReq triggerDelayedTaskReq = new TriggerDelayedTaskReq(); // TriggerDelayedTaskReq | 
        try {
            APItriggerDelayedTaskRequest request = APItriggerDelayedTaskRequest.newBuilder()
                .triggerDelayedTaskReq(triggerDelayedTaskReq)
                .build();
            TriggerDelayedTaskResp result = apiInstance.triggerDelayedTask(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerDelayedTaskAdminService#triggerDelayedTask");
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
| triggerDelayedTaskRequest | [**APItriggerDelayedTaskRequest**](SchedulerDelayedTaskAdminService.md#APItriggerDelayedTaskRequest)|-|-|

### Return type

[**TriggerDelayedTaskResp**](TriggerDelayedTaskResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## triggerDelayedTaskWithHttpInfo

> ApiResponse<TriggerDelayedTaskResp> triggerDelayedTaskWithHttpInfo(triggerDelayedTaskRequest)



按指定参数立即触发一次延迟任务。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerDelayedTaskAdminService apiInstance = new SchedulerDelayedTaskAdminService(defaultClient);
        TriggerDelayedTaskReq triggerDelayedTaskReq = new TriggerDelayedTaskReq(); // TriggerDelayedTaskReq | 
        try {
            APItriggerDelayedTaskRequest request = APItriggerDelayedTaskRequest.newBuilder()
                .triggerDelayedTaskReq(triggerDelayedTaskReq)
                .build();
            ApiResponse<TriggerDelayedTaskResp> response = apiInstance.triggerDelayedTaskWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerDelayedTaskAdminService#triggerDelayedTask");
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
| triggerDelayedTaskRequest | [**APItriggerDelayedTaskRequest**](SchedulerDelayedTaskAdminService.md#APItriggerDelayedTaskRequest)|-|-|

### Return type

ApiResponse<[**TriggerDelayedTaskResp**](TriggerDelayedTaskResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APItriggerDelayedTaskRequest"></a>
## APItriggerDelayedTaskRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **triggerDelayedTaskReq** | [**TriggerDelayedTaskReq**](TriggerDelayedTaskReq.md) |  | |



## upsertDelayedTask

> UpsertDelayedTaskResp upsertDelayedTask(upsertDelayedTaskRequest)



创建或更新延迟任务配置。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerDelayedTaskAdminService apiInstance = new SchedulerDelayedTaskAdminService(defaultClient);
        UpsertDelayedTaskReq upsertDelayedTaskReq = new UpsertDelayedTaskReq(); // UpsertDelayedTaskReq | 
        try {
            APIupsertDelayedTaskRequest request = APIupsertDelayedTaskRequest.newBuilder()
                .upsertDelayedTaskReq(upsertDelayedTaskReq)
                .build();
            UpsertDelayedTaskResp result = apiInstance.upsertDelayedTask(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerDelayedTaskAdminService#upsertDelayedTask");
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
| upsertDelayedTaskRequest | [**APIupsertDelayedTaskRequest**](SchedulerDelayedTaskAdminService.md#APIupsertDelayedTaskRequest)|-|-|

### Return type

[**UpsertDelayedTaskResp**](UpsertDelayedTaskResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## upsertDelayedTaskWithHttpInfo

> ApiResponse<UpsertDelayedTaskResp> upsertDelayedTaskWithHttpInfo(upsertDelayedTaskRequest)



创建或更新延迟任务配置。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService;
import com.bass.bbs.api.SchedulerDelayedTaskAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SchedulerDelayedTaskAdminService apiInstance = new SchedulerDelayedTaskAdminService(defaultClient);
        UpsertDelayedTaskReq upsertDelayedTaskReq = new UpsertDelayedTaskReq(); // UpsertDelayedTaskReq | 
        try {
            APIupsertDelayedTaskRequest request = APIupsertDelayedTaskRequest.newBuilder()
                .upsertDelayedTaskReq(upsertDelayedTaskReq)
                .build();
            ApiResponse<UpsertDelayedTaskResp> response = apiInstance.upsertDelayedTaskWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling SchedulerDelayedTaskAdminService#upsertDelayedTask");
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
| upsertDelayedTaskRequest | [**APIupsertDelayedTaskRequest**](SchedulerDelayedTaskAdminService.md#APIupsertDelayedTaskRequest)|-|-|

### Return type

ApiResponse<[**UpsertDelayedTaskResp**](UpsertDelayedTaskResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIupsertDelayedTaskRequest"></a>
## APIupsertDelayedTaskRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **upsertDelayedTaskReq** | [**UpsertDelayedTaskReq**](UpsertDelayedTaskReq.md) |  | |


