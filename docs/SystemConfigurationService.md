# SystemConfigurationService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getBusinessConfiguration**](SystemConfigurationService.md#getBusinessConfiguration) | **POST** /v1/admin/system/configuration |  |
| [**getBusinessConfigurationWithHttpInfo**](SystemConfigurationService.md#getBusinessConfigurationWithHttpInfo) | **POST** /v1/admin/system/configuration |  |



## getBusinessConfiguration

> GetBusinessConfigurationResp getBusinessConfiguration(getBusinessConfigurationRequest)



获取当前生效的管理端业务配置。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SystemConfigurationService;
import com.bass.bbs.api.SystemConfigurationService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SystemConfigurationService apiInstance = new SystemConfigurationService(defaultClient);
        Object body = null; // Object | 
        try {
            APIgetBusinessConfigurationRequest request = APIgetBusinessConfigurationRequest.newBuilder()
                .body(body)
                .build();
            GetBusinessConfigurationResp result = apiInstance.getBusinessConfiguration(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling SystemConfigurationService#getBusinessConfiguration");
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
| getBusinessConfigurationRequest | [**APIgetBusinessConfigurationRequest**](SystemConfigurationService.md#APIgetBusinessConfigurationRequest)|-|-|

### Return type

[**GetBusinessConfigurationResp**](GetBusinessConfigurationResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## getBusinessConfigurationWithHttpInfo

> ApiResponse<GetBusinessConfigurationResp> getBusinessConfigurationWithHttpInfo(getBusinessConfigurationRequest)



获取当前生效的管理端业务配置。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.SystemConfigurationService;
import com.bass.bbs.api.SystemConfigurationService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        SystemConfigurationService apiInstance = new SystemConfigurationService(defaultClient);
        Object body = null; // Object | 
        try {
            APIgetBusinessConfigurationRequest request = APIgetBusinessConfigurationRequest.newBuilder()
                .body(body)
                .build();
            ApiResponse<GetBusinessConfigurationResp> response = apiInstance.getBusinessConfigurationWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling SystemConfigurationService#getBusinessConfiguration");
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
| getBusinessConfigurationRequest | [**APIgetBusinessConfigurationRequest**](SystemConfigurationService.md#APIgetBusinessConfigurationRequest)|-|-|

### Return type

ApiResponse<[**GetBusinessConfigurationResp**](GetBusinessConfigurationResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIgetBusinessConfigurationRequest"></a>
## APIgetBusinessConfigurationRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **body** | **Object** |  | |


