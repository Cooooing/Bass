# AdminRbacPermissionService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**deletePermission**](AdminRbacPermissionService.md#deletePermission) | **POST** /v1/user/rbac/permissions/delete |  |
| [**deletePermissionWithHttpInfo**](AdminRbacPermissionService.md#deletePermissionWithHttpInfo) | **POST** /v1/user/rbac/permissions/delete |  |
| [**pagePermissions**](AdminRbacPermissionService.md#pagePermissions) | **POST** /v1/user/rbac/permissions/page |  |
| [**pagePermissionsWithHttpInfo**](AdminRbacPermissionService.md#pagePermissionsWithHttpInfo) | **POST** /v1/user/rbac/permissions/page |  |
| [**upsertPermission**](AdminRbacPermissionService.md#upsertPermission) | **POST** /v1/user/rbac/permissions |  |
| [**upsertPermissionWithHttpInfo**](AdminRbacPermissionService.md#upsertPermissionWithHttpInfo) | **POST** /v1/user/rbac/permissions |  |



## deletePermission

> Object deletePermission(deletePermissionRequest)



删除自定义 UI 权限。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacPermissionService;
import com.bass.bbs.api.AdminRbacPermissionService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacPermissionService apiInstance = new AdminRbacPermissionService(defaultClient);
        DeletePermissionReq deletePermissionReq = new DeletePermissionReq(); // DeletePermissionReq | 
        try {
            APIdeletePermissionRequest request = APIdeletePermissionRequest.newBuilder()
                .deletePermissionReq(deletePermissionReq)
                .build();
            Object result = apiInstance.deletePermission(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacPermissionService#deletePermission");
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
| deletePermissionRequest | [**APIdeletePermissionRequest**](AdminRbacPermissionService.md#APIdeletePermissionRequest)|-|-|

### Return type

**Object**


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## deletePermissionWithHttpInfo

> ApiResponse<Object> deletePermissionWithHttpInfo(deletePermissionRequest)



删除自定义 UI 权限。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacPermissionService;
import com.bass.bbs.api.AdminRbacPermissionService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacPermissionService apiInstance = new AdminRbacPermissionService(defaultClient);
        DeletePermissionReq deletePermissionReq = new DeletePermissionReq(); // DeletePermissionReq | 
        try {
            APIdeletePermissionRequest request = APIdeletePermissionRequest.newBuilder()
                .deletePermissionReq(deletePermissionReq)
                .build();
            ApiResponse<Object> response = apiInstance.deletePermissionWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacPermissionService#deletePermission");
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
| deletePermissionRequest | [**APIdeletePermissionRequest**](AdminRbacPermissionService.md#APIdeletePermissionRequest)|-|-|

### Return type

ApiResponse<**Object**>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIdeletePermissionRequest"></a>
## APIdeletePermissionRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **deletePermissionReq** | [**DeletePermissionReq**](DeletePermissionReq.md) |  | |



## pagePermissions

> PagePermissionsResp pagePermissions(pagePermissionsRequest)



查询权限树。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacPermissionService;
import com.bass.bbs.api.AdminRbacPermissionService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacPermissionService apiInstance = new AdminRbacPermissionService(defaultClient);
        PagePermissionsReq pagePermissionsReq = new PagePermissionsReq(); // PagePermissionsReq | 
        try {
            APIpagePermissionsRequest request = APIpagePermissionsRequest.newBuilder()
                .pagePermissionsReq(pagePermissionsReq)
                .build();
            PagePermissionsResp result = apiInstance.pagePermissions(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacPermissionService#pagePermissions");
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
| pagePermissionsRequest | [**APIpagePermissionsRequest**](AdminRbacPermissionService.md#APIpagePermissionsRequest)|-|-|

### Return type

[**PagePermissionsResp**](PagePermissionsResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pagePermissionsWithHttpInfo

> ApiResponse<PagePermissionsResp> pagePermissionsWithHttpInfo(pagePermissionsRequest)



查询权限树。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacPermissionService;
import com.bass.bbs.api.AdminRbacPermissionService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacPermissionService apiInstance = new AdminRbacPermissionService(defaultClient);
        PagePermissionsReq pagePermissionsReq = new PagePermissionsReq(); // PagePermissionsReq | 
        try {
            APIpagePermissionsRequest request = APIpagePermissionsRequest.newBuilder()
                .pagePermissionsReq(pagePermissionsReq)
                .build();
            ApiResponse<PagePermissionsResp> response = apiInstance.pagePermissionsWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacPermissionService#pagePermissions");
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
| pagePermissionsRequest | [**APIpagePermissionsRequest**](AdminRbacPermissionService.md#APIpagePermissionsRequest)|-|-|

### Return type

ApiResponse<[**PagePermissionsResp**](PagePermissionsResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpagePermissionsRequest"></a>
## APIpagePermissionsRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pagePermissionsReq** | [**PagePermissionsReq**](PagePermissionsReq.md) |  | |



## upsertPermission

> UpsertPermissionResp upsertPermission(upsertPermissionRequest)



保存自定义 UI 权限与其 API 关联。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacPermissionService;
import com.bass.bbs.api.AdminRbacPermissionService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacPermissionService apiInstance = new AdminRbacPermissionService(defaultClient);
        UpsertPermissionReq upsertPermissionReq = new UpsertPermissionReq(); // UpsertPermissionReq | 
        try {
            APIupsertPermissionRequest request = APIupsertPermissionRequest.newBuilder()
                .upsertPermissionReq(upsertPermissionReq)
                .build();
            UpsertPermissionResp result = apiInstance.upsertPermission(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacPermissionService#upsertPermission");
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
| upsertPermissionRequest | [**APIupsertPermissionRequest**](AdminRbacPermissionService.md#APIupsertPermissionRequest)|-|-|

### Return type

[**UpsertPermissionResp**](UpsertPermissionResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## upsertPermissionWithHttpInfo

> ApiResponse<UpsertPermissionResp> upsertPermissionWithHttpInfo(upsertPermissionRequest)



保存自定义 UI 权限与其 API 关联。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacPermissionService;
import com.bass.bbs.api.AdminRbacPermissionService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacPermissionService apiInstance = new AdminRbacPermissionService(defaultClient);
        UpsertPermissionReq upsertPermissionReq = new UpsertPermissionReq(); // UpsertPermissionReq | 
        try {
            APIupsertPermissionRequest request = APIupsertPermissionRequest.newBuilder()
                .upsertPermissionReq(upsertPermissionReq)
                .build();
            ApiResponse<UpsertPermissionResp> response = apiInstance.upsertPermissionWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacPermissionService#upsertPermission");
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
| upsertPermissionRequest | [**APIupsertPermissionRequest**](AdminRbacPermissionService.md#APIupsertPermissionRequest)|-|-|

### Return type

ApiResponse<[**UpsertPermissionResp**](UpsertPermissionResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIupsertPermissionRequest"></a>
## APIupsertPermissionRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **upsertPermissionReq** | [**UpsertPermissionReq**](UpsertPermissionReq.md) |  | |


