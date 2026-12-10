# AdminRbacAccountService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**pageAccountRoles**](AdminRbacAccountService.md#pageAccountRoles) | **POST** /v1/user/rbac/accounts/roles/page |  |
| [**pageAccountRolesWithHttpInfo**](AdminRbacAccountService.md#pageAccountRolesWithHttpInfo) | **POST** /v1/user/rbac/accounts/roles/page |  |
| [**pageAccounts**](AdminRbacAccountService.md#pageAccounts) | **POST** /v1/user/rbac/accounts/page |  |
| [**pageAccountsWithHttpInfo**](AdminRbacAccountService.md#pageAccountsWithHttpInfo) | **POST** /v1/user/rbac/accounts/page |  |
| [**setAccountRoles**](AdminRbacAccountService.md#setAccountRoles) | **POST** /v1/user/rbac/accounts/roles |  |
| [**setAccountRolesWithHttpInfo**](AdminRbacAccountService.md#setAccountRolesWithHttpInfo) | **POST** /v1/user/rbac/accounts/roles |  |



## pageAccountRoles

> PageAccountRolesResp pageAccountRoles(pageAccountRolesRequest)



查询账号当前拥有的后台角色。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacAccountService;
import com.bass.bbs.api.AdminRbacAccountService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacAccountService apiInstance = new AdminRbacAccountService(defaultClient);
        PageAccountRolesReq pageAccountRolesReq = new PageAccountRolesReq(); // PageAccountRolesReq | 
        try {
            APIpageAccountRolesRequest request = APIpageAccountRolesRequest.newBuilder()
                .pageAccountRolesReq(pageAccountRolesReq)
                .build();
            PageAccountRolesResp result = apiInstance.pageAccountRoles(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacAccountService#pageAccountRoles");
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
| pageAccountRolesRequest | [**APIpageAccountRolesRequest**](AdminRbacAccountService.md#APIpageAccountRolesRequest)|-|-|

### Return type

[**PageAccountRolesResp**](PageAccountRolesResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageAccountRolesWithHttpInfo

> ApiResponse<PageAccountRolesResp> pageAccountRolesWithHttpInfo(pageAccountRolesRequest)



查询账号当前拥有的后台角色。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacAccountService;
import com.bass.bbs.api.AdminRbacAccountService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacAccountService apiInstance = new AdminRbacAccountService(defaultClient);
        PageAccountRolesReq pageAccountRolesReq = new PageAccountRolesReq(); // PageAccountRolesReq | 
        try {
            APIpageAccountRolesRequest request = APIpageAccountRolesRequest.newBuilder()
                .pageAccountRolesReq(pageAccountRolesReq)
                .build();
            ApiResponse<PageAccountRolesResp> response = apiInstance.pageAccountRolesWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacAccountService#pageAccountRoles");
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
| pageAccountRolesRequest | [**APIpageAccountRolesRequest**](AdminRbacAccountService.md#APIpageAccountRolesRequest)|-|-|

### Return type

ApiResponse<[**PageAccountRolesResp**](PageAccountRolesResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageAccountRolesRequest"></a>
## APIpageAccountRolesRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageAccountRolesReq** | [**PageAccountRolesReq**](PageAccountRolesReq.md) |  | |



## pageAccounts

> PageAccountsResp pageAccounts(pageAccountsRequest)



分页查询可授予后台角色的账号目录。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacAccountService;
import com.bass.bbs.api.AdminRbacAccountService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacAccountService apiInstance = new AdminRbacAccountService(defaultClient);
        PageAccountsReq pageAccountsReq = new PageAccountsReq(); // PageAccountsReq | 
        try {
            APIpageAccountsRequest request = APIpageAccountsRequest.newBuilder()
                .pageAccountsReq(pageAccountsReq)
                .build();
            PageAccountsResp result = apiInstance.pageAccounts(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacAccountService#pageAccounts");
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
| pageAccountsRequest | [**APIpageAccountsRequest**](AdminRbacAccountService.md#APIpageAccountsRequest)|-|-|

### Return type

[**PageAccountsResp**](PageAccountsResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageAccountsWithHttpInfo

> ApiResponse<PageAccountsResp> pageAccountsWithHttpInfo(pageAccountsRequest)



分页查询可授予后台角色的账号目录。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacAccountService;
import com.bass.bbs.api.AdminRbacAccountService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacAccountService apiInstance = new AdminRbacAccountService(defaultClient);
        PageAccountsReq pageAccountsReq = new PageAccountsReq(); // PageAccountsReq | 
        try {
            APIpageAccountsRequest request = APIpageAccountsRequest.newBuilder()
                .pageAccountsReq(pageAccountsReq)
                .build();
            ApiResponse<PageAccountsResp> response = apiInstance.pageAccountsWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacAccountService#pageAccounts");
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
| pageAccountsRequest | [**APIpageAccountsRequest**](AdminRbacAccountService.md#APIpageAccountsRequest)|-|-|

### Return type

ApiResponse<[**PageAccountsResp**](PageAccountsResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageAccountsRequest"></a>
## APIpageAccountsRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageAccountsReq** | [**PageAccountsReq**](PageAccountsReq.md) |  | |



## setAccountRoles

> Object setAccountRoles(setAccountRolesRequest)



替换账号在指定登录域内拥有的角色授权。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacAccountService;
import com.bass.bbs.api.AdminRbacAccountService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacAccountService apiInstance = new AdminRbacAccountService(defaultClient);
        SetAccountRolesReq setAccountRolesReq = new SetAccountRolesReq(); // SetAccountRolesReq | 
        try {
            APIsetAccountRolesRequest request = APIsetAccountRolesRequest.newBuilder()
                .setAccountRolesReq(setAccountRolesReq)
                .build();
            Object result = apiInstance.setAccountRoles(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacAccountService#setAccountRoles");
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
| setAccountRolesRequest | [**APIsetAccountRolesRequest**](AdminRbacAccountService.md#APIsetAccountRolesRequest)|-|-|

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

## setAccountRolesWithHttpInfo

> ApiResponse<Object> setAccountRolesWithHttpInfo(setAccountRolesRequest)



替换账号在指定登录域内拥有的角色授权。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacAccountService;
import com.bass.bbs.api.AdminRbacAccountService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacAccountService apiInstance = new AdminRbacAccountService(defaultClient);
        SetAccountRolesReq setAccountRolesReq = new SetAccountRolesReq(); // SetAccountRolesReq | 
        try {
            APIsetAccountRolesRequest request = APIsetAccountRolesRequest.newBuilder()
                .setAccountRolesReq(setAccountRolesReq)
                .build();
            ApiResponse<Object> response = apiInstance.setAccountRolesWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacAccountService#setAccountRoles");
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
| setAccountRolesRequest | [**APIsetAccountRolesRequest**](AdminRbacAccountService.md#APIsetAccountRolesRequest)|-|-|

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


<a id="APIsetAccountRolesRequest"></a>
## APIsetAccountRolesRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **setAccountRolesReq** | [**SetAccountRolesReq**](SetAccountRolesReq.md) |  | |


