# AdminRbacRoleService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**deleteRole**](AdminRbacRoleService.md#deleteRole) | **POST** /v1/user/rbac/roles/delete |  |
| [**deleteRoleWithHttpInfo**](AdminRbacRoleService.md#deleteRoleWithHttpInfo) | **POST** /v1/user/rbac/roles/delete |  |
| [**pageRoles**](AdminRbacRoleService.md#pageRoles) | **POST** /v1/user/rbac/roles/page |  |
| [**pageRolesWithHttpInfo**](AdminRbacRoleService.md#pageRolesWithHttpInfo) | **POST** /v1/user/rbac/roles/page |  |
| [**setRolePermissions**](AdminRbacRoleService.md#setRolePermissions) | **POST** /v1/user/rbac/roles/permissions |  |
| [**setRolePermissionsWithHttpInfo**](AdminRbacRoleService.md#setRolePermissionsWithHttpInfo) | **POST** /v1/user/rbac/roles/permissions |  |
| [**upsertRole**](AdminRbacRoleService.md#upsertRole) | **POST** /v1/user/rbac/roles |  |
| [**upsertRoleWithHttpInfo**](AdminRbacRoleService.md#upsertRoleWithHttpInfo) | **POST** /v1/user/rbac/roles |  |



## deleteRole

> Object deleteRole(deleteRoleRequest)



删除自定义角色。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacRoleService;
import com.bass.bbs.api.AdminRbacRoleService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacRoleService apiInstance = new AdminRbacRoleService(defaultClient);
        DeleteRoleReq deleteRoleReq = new DeleteRoleReq(); // DeleteRoleReq | 
        try {
            APIdeleteRoleRequest request = APIdeleteRoleRequest.newBuilder()
                .deleteRoleReq(deleteRoleReq)
                .build();
            Object result = apiInstance.deleteRole(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacRoleService#deleteRole");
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
| deleteRoleRequest | [**APIdeleteRoleRequest**](AdminRbacRoleService.md#APIdeleteRoleRequest)|-|-|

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

## deleteRoleWithHttpInfo

> ApiResponse<Object> deleteRoleWithHttpInfo(deleteRoleRequest)



删除自定义角色。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacRoleService;
import com.bass.bbs.api.AdminRbacRoleService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacRoleService apiInstance = new AdminRbacRoleService(defaultClient);
        DeleteRoleReq deleteRoleReq = new DeleteRoleReq(); // DeleteRoleReq | 
        try {
            APIdeleteRoleRequest request = APIdeleteRoleRequest.newBuilder()
                .deleteRoleReq(deleteRoleReq)
                .build();
            ApiResponse<Object> response = apiInstance.deleteRoleWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacRoleService#deleteRole");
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
| deleteRoleRequest | [**APIdeleteRoleRequest**](AdminRbacRoleService.md#APIdeleteRoleRequest)|-|-|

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


<a id="APIdeleteRoleRequest"></a>
## APIdeleteRoleRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **deleteRoleReq** | [**DeleteRoleReq**](DeleteRoleReq.md) |  | |



## pageRoles

> PageRolesResp pageRoles(pageRolesRequest)



查询角色。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacRoleService;
import com.bass.bbs.api.AdminRbacRoleService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacRoleService apiInstance = new AdminRbacRoleService(defaultClient);
        PageRolesReq pageRolesReq = new PageRolesReq(); // PageRolesReq | 
        try {
            APIpageRolesRequest request = APIpageRolesRequest.newBuilder()
                .pageRolesReq(pageRolesReq)
                .build();
            PageRolesResp result = apiInstance.pageRoles(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacRoleService#pageRoles");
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
| pageRolesRequest | [**APIpageRolesRequest**](AdminRbacRoleService.md#APIpageRolesRequest)|-|-|

### Return type

[**PageRolesResp**](PageRolesResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageRolesWithHttpInfo

> ApiResponse<PageRolesResp> pageRolesWithHttpInfo(pageRolesRequest)



查询角色。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacRoleService;
import com.bass.bbs.api.AdminRbacRoleService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacRoleService apiInstance = new AdminRbacRoleService(defaultClient);
        PageRolesReq pageRolesReq = new PageRolesReq(); // PageRolesReq | 
        try {
            APIpageRolesRequest request = APIpageRolesRequest.newBuilder()
                .pageRolesReq(pageRolesReq)
                .build();
            ApiResponse<PageRolesResp> response = apiInstance.pageRolesWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacRoleService#pageRoles");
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
| pageRolesRequest | [**APIpageRolesRequest**](AdminRbacRoleService.md#APIpageRolesRequest)|-|-|

### Return type

ApiResponse<[**PageRolesResp**](PageRolesResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageRolesRequest"></a>
## APIpageRolesRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageRolesReq** | [**PageRolesReq**](PageRolesReq.md) |  | |



## setRolePermissions

> Object setRolePermissions(setRolePermissionsRequest)



替换角色的 UI 权限集合。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacRoleService;
import com.bass.bbs.api.AdminRbacRoleService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacRoleService apiInstance = new AdminRbacRoleService(defaultClient);
        SetRolePermissionsReq setRolePermissionsReq = new SetRolePermissionsReq(); // SetRolePermissionsReq | 
        try {
            APIsetRolePermissionsRequest request = APIsetRolePermissionsRequest.newBuilder()
                .setRolePermissionsReq(setRolePermissionsReq)
                .build();
            Object result = apiInstance.setRolePermissions(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacRoleService#setRolePermissions");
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
| setRolePermissionsRequest | [**APIsetRolePermissionsRequest**](AdminRbacRoleService.md#APIsetRolePermissionsRequest)|-|-|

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

## setRolePermissionsWithHttpInfo

> ApiResponse<Object> setRolePermissionsWithHttpInfo(setRolePermissionsRequest)



替换角色的 UI 权限集合。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacRoleService;
import com.bass.bbs.api.AdminRbacRoleService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacRoleService apiInstance = new AdminRbacRoleService(defaultClient);
        SetRolePermissionsReq setRolePermissionsReq = new SetRolePermissionsReq(); // SetRolePermissionsReq | 
        try {
            APIsetRolePermissionsRequest request = APIsetRolePermissionsRequest.newBuilder()
                .setRolePermissionsReq(setRolePermissionsReq)
                .build();
            ApiResponse<Object> response = apiInstance.setRolePermissionsWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacRoleService#setRolePermissions");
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
| setRolePermissionsRequest | [**APIsetRolePermissionsRequest**](AdminRbacRoleService.md#APIsetRolePermissionsRequest)|-|-|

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


<a id="APIsetRolePermissionsRequest"></a>
## APIsetRolePermissionsRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **setRolePermissionsReq** | [**SetRolePermissionsReq**](SetRolePermissionsReq.md) |  | |



## upsertRole

> UpsertRoleResp upsertRole(upsertRoleRequest)



保存自定义角色。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacRoleService;
import com.bass.bbs.api.AdminRbacRoleService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacRoleService apiInstance = new AdminRbacRoleService(defaultClient);
        UpsertRoleReq upsertRoleReq = new UpsertRoleReq(); // UpsertRoleReq | 
        try {
            APIupsertRoleRequest request = APIupsertRoleRequest.newBuilder()
                .upsertRoleReq(upsertRoleReq)
                .build();
            UpsertRoleResp result = apiInstance.upsertRole(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacRoleService#upsertRole");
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
| upsertRoleRequest | [**APIupsertRoleRequest**](AdminRbacRoleService.md#APIupsertRoleRequest)|-|-|

### Return type

[**UpsertRoleResp**](UpsertRoleResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## upsertRoleWithHttpInfo

> ApiResponse<UpsertRoleResp> upsertRoleWithHttpInfo(upsertRoleRequest)



保存自定义角色。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacRoleService;
import com.bass.bbs.api.AdminRbacRoleService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacRoleService apiInstance = new AdminRbacRoleService(defaultClient);
        UpsertRoleReq upsertRoleReq = new UpsertRoleReq(); // UpsertRoleReq | 
        try {
            APIupsertRoleRequest request = APIupsertRoleRequest.newBuilder()
                .upsertRoleReq(upsertRoleReq)
                .build();
            ApiResponse<UpsertRoleResp> response = apiInstance.upsertRoleWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacRoleService#upsertRole");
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
| upsertRoleRequest | [**APIupsertRoleRequest**](AdminRbacRoleService.md#APIupsertRoleRequest)|-|-|

### Return type

ApiResponse<[**UpsertRoleResp**](UpsertRoleResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIupsertRoleRequest"></a>
## APIupsertRoleRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **upsertRoleReq** | [**UpsertRoleReq**](UpsertRoleReq.md) |  | |


