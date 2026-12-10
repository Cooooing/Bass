# AdminRbacApiService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**deleteAPIs**](AdminRbacApiService.md#deleteAPIs) | **POST** /v1/user/rbac/apis/delete |  |
| [**deleteAPIsWithHttpInfo**](AdminRbacApiService.md#deleteAPIsWithHttpInfo) | **POST** /v1/user/rbac/apis/delete |  |
| [**pageAPIs**](AdminRbacApiService.md#pageAPIs) | **POST** /v1/user/rbac/apis/page |  |
| [**pageAPIsWithHttpInfo**](AdminRbacApiService.md#pageAPIsWithHttpInfo) | **POST** /v1/user/rbac/apis/page |  |



## deleteAPIs

> Object deleteAPIs(deleteAPIsRequest)



删除停用的 API 目录项。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacApiService;
import com.bass.bbs.api.AdminRbacApiService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacApiService apiInstance = new AdminRbacApiService(defaultClient);
        DeleteAPIsReq deleteAPIsReq = new DeleteAPIsReq(); // DeleteAPIsReq | 
        try {
            APIdeleteAPIsRequest request = APIdeleteAPIsRequest.newBuilder()
                .deleteAPIsReq(deleteAPIsReq)
                .build();
            Object result = apiInstance.deleteAPIs(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacApiService#deleteAPIs");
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
| deleteAPIsRequest | [**APIdeleteAPIsRequest**](AdminRbacApiService.md#APIdeleteAPIsRequest)|-|-|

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

## deleteAPIsWithHttpInfo

> ApiResponse<Object> deleteAPIsWithHttpInfo(deleteAPIsRequest)



删除停用的 API 目录项。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacApiService;
import com.bass.bbs.api.AdminRbacApiService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacApiService apiInstance = new AdminRbacApiService(defaultClient);
        DeleteAPIsReq deleteAPIsReq = new DeleteAPIsReq(); // DeleteAPIsReq | 
        try {
            APIdeleteAPIsRequest request = APIdeleteAPIsRequest.newBuilder()
                .deleteAPIsReq(deleteAPIsReq)
                .build();
            ApiResponse<Object> response = apiInstance.deleteAPIsWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacApiService#deleteAPIs");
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
| deleteAPIsRequest | [**APIdeleteAPIsRequest**](AdminRbacApiService.md#APIdeleteAPIsRequest)|-|-|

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


<a id="APIdeleteAPIsRequest"></a>
## APIdeleteAPIsRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **deleteAPIsReq** | [**DeleteAPIsReq**](DeleteAPIsReq.md) |  | |



## pageAPIs

> PageAPIsResp pageAPIs(pageAPIsRequest)



查询 BFF 注册的 API 目录。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacApiService;
import com.bass.bbs.api.AdminRbacApiService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacApiService apiInstance = new AdminRbacApiService(defaultClient);
        PageAPIsReq pageAPIsReq = new PageAPIsReq(); // PageAPIsReq | 
        try {
            APIpageAPIsRequest request = APIpageAPIsRequest.newBuilder()
                .pageAPIsReq(pageAPIsReq)
                .build();
            PageAPIsResp result = apiInstance.pageAPIs(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacApiService#pageAPIs");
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
| pageAPIsRequest | [**APIpageAPIsRequest**](AdminRbacApiService.md#APIpageAPIsRequest)|-|-|

### Return type

[**PageAPIsResp**](PageAPIsResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageAPIsWithHttpInfo

> ApiResponse<PageAPIsResp> pageAPIsWithHttpInfo(pageAPIsRequest)



查询 BFF 注册的 API 目录。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminRbacApiService;
import com.bass.bbs.api.AdminRbacApiService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminRbacApiService apiInstance = new AdminRbacApiService(defaultClient);
        PageAPIsReq pageAPIsReq = new PageAPIsReq(); // PageAPIsReq | 
        try {
            APIpageAPIsRequest request = APIpageAPIsRequest.newBuilder()
                .pageAPIsReq(pageAPIsReq)
                .build();
            ApiResponse<PageAPIsResp> response = apiInstance.pageAPIsWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminRbacApiService#pageAPIs");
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
| pageAPIsRequest | [**APIpageAPIsRequest**](AdminRbacApiService.md#APIpageAPIsRequest)|-|-|

### Return type

ApiResponse<[**PageAPIsResp**](PageAPIsResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageAPIsRequest"></a>
## APIpageAPIsRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageAPIsReq** | [**PageAPIsReq**](PageAPIsReq.md) |  | |


