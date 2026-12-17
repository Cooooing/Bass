# NotificationStationTemplateAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**pageStationTemplateVersions**](NotificationStationTemplateAdminService.md#pageStationTemplateVersions) | **POST** /v1/admin/notification/templates/station/versions/page |  |
| [**pageStationTemplateVersionsWithHttpInfo**](NotificationStationTemplateAdminService.md#pageStationTemplateVersionsWithHttpInfo) | **POST** /v1/admin/notification/templates/station/versions/page |  |
| [**pageStationTemplates**](NotificationStationTemplateAdminService.md#pageStationTemplates) | **POST** /v1/admin/notification/templates/station/page |  |
| [**pageStationTemplatesWithHttpInfo**](NotificationStationTemplateAdminService.md#pageStationTemplatesWithHttpInfo) | **POST** /v1/admin/notification/templates/station/page |  |
| [**updateStationTemplate**](NotificationStationTemplateAdminService.md#updateStationTemplate) | **POST** /v1/admin/notification/templates/station/update |  |
| [**updateStationTemplateWithHttpInfo**](NotificationStationTemplateAdminService.md#updateStationTemplateWithHttpInfo) | **POST** /v1/admin/notification/templates/station/update |  |



## pageStationTemplateVersions

> PageStationTemplateVersionsResp pageStationTemplateVersions(pageStationTemplateVersionsRequest)



分页查询站内信模板历史。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationStationTemplateAdminService;
import com.bass.bbs.api.NotificationStationTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationStationTemplateAdminService apiInstance = new NotificationStationTemplateAdminService(defaultClient);
        PageStationTemplateVersionsReq pageStationTemplateVersionsReq = new PageStationTemplateVersionsReq(); // PageStationTemplateVersionsReq | 
        try {
            APIpageStationTemplateVersionsRequest request = APIpageStationTemplateVersionsRequest.newBuilder()
                .pageStationTemplateVersionsReq(pageStationTemplateVersionsReq)
                .build();
            PageStationTemplateVersionsResp result = apiInstance.pageStationTemplateVersions(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationStationTemplateAdminService#pageStationTemplateVersions");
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
| pageStationTemplateVersionsRequest | [**APIpageStationTemplateVersionsRequest**](NotificationStationTemplateAdminService.md#APIpageStationTemplateVersionsRequest)|-|-|

### Return type

[**PageStationTemplateVersionsResp**](PageStationTemplateVersionsResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageStationTemplateVersionsWithHttpInfo

> ApiResponse<PageStationTemplateVersionsResp> pageStationTemplateVersionsWithHttpInfo(pageStationTemplateVersionsRequest)



分页查询站内信模板历史。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationStationTemplateAdminService;
import com.bass.bbs.api.NotificationStationTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationStationTemplateAdminService apiInstance = new NotificationStationTemplateAdminService(defaultClient);
        PageStationTemplateVersionsReq pageStationTemplateVersionsReq = new PageStationTemplateVersionsReq(); // PageStationTemplateVersionsReq | 
        try {
            APIpageStationTemplateVersionsRequest request = APIpageStationTemplateVersionsRequest.newBuilder()
                .pageStationTemplateVersionsReq(pageStationTemplateVersionsReq)
                .build();
            ApiResponse<PageStationTemplateVersionsResp> response = apiInstance.pageStationTemplateVersionsWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationStationTemplateAdminService#pageStationTemplateVersions");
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
| pageStationTemplateVersionsRequest | [**APIpageStationTemplateVersionsRequest**](NotificationStationTemplateAdminService.md#APIpageStationTemplateVersionsRequest)|-|-|

### Return type

ApiResponse<[**PageStationTemplateVersionsResp**](PageStationTemplateVersionsResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageStationTemplateVersionsRequest"></a>
## APIpageStationTemplateVersionsRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageStationTemplateVersionsReq** | [**PageStationTemplateVersionsReq**](PageStationTemplateVersionsReq.md) |  | |



## pageStationTemplates

> PageStationTemplatesResp pageStationTemplates(pageStationTemplatesRequest)



分页查询站内信模板。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationStationTemplateAdminService;
import com.bass.bbs.api.NotificationStationTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationStationTemplateAdminService apiInstance = new NotificationStationTemplateAdminService(defaultClient);
        PageStationTemplatesReq pageStationTemplatesReq = new PageStationTemplatesReq(); // PageStationTemplatesReq | 
        try {
            APIpageStationTemplatesRequest request = APIpageStationTemplatesRequest.newBuilder()
                .pageStationTemplatesReq(pageStationTemplatesReq)
                .build();
            PageStationTemplatesResp result = apiInstance.pageStationTemplates(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationStationTemplateAdminService#pageStationTemplates");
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
| pageStationTemplatesRequest | [**APIpageStationTemplatesRequest**](NotificationStationTemplateAdminService.md#APIpageStationTemplatesRequest)|-|-|

### Return type

[**PageStationTemplatesResp**](PageStationTemplatesResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageStationTemplatesWithHttpInfo

> ApiResponse<PageStationTemplatesResp> pageStationTemplatesWithHttpInfo(pageStationTemplatesRequest)



分页查询站内信模板。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationStationTemplateAdminService;
import com.bass.bbs.api.NotificationStationTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationStationTemplateAdminService apiInstance = new NotificationStationTemplateAdminService(defaultClient);
        PageStationTemplatesReq pageStationTemplatesReq = new PageStationTemplatesReq(); // PageStationTemplatesReq | 
        try {
            APIpageStationTemplatesRequest request = APIpageStationTemplatesRequest.newBuilder()
                .pageStationTemplatesReq(pageStationTemplatesReq)
                .build();
            ApiResponse<PageStationTemplatesResp> response = apiInstance.pageStationTemplatesWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationStationTemplateAdminService#pageStationTemplates");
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
| pageStationTemplatesRequest | [**APIpageStationTemplatesRequest**](NotificationStationTemplateAdminService.md#APIpageStationTemplatesRequest)|-|-|

### Return type

ApiResponse<[**PageStationTemplatesResp**](PageStationTemplatesResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageStationTemplatesRequest"></a>
## APIpageStationTemplatesRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageStationTemplatesReq** | [**PageStationTemplatesReq**](PageStationTemplatesReq.md) |  | |



## updateStationTemplate

> UpdateStationTemplateResp updateStationTemplate(updateStationTemplateRequest)



更新站内信模板。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationStationTemplateAdminService;
import com.bass.bbs.api.NotificationStationTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationStationTemplateAdminService apiInstance = new NotificationStationTemplateAdminService(defaultClient);
        UpdateStationTemplateReq updateStationTemplateReq = new UpdateStationTemplateReq(); // UpdateStationTemplateReq | 
        try {
            APIupdateStationTemplateRequest request = APIupdateStationTemplateRequest.newBuilder()
                .updateStationTemplateReq(updateStationTemplateReq)
                .build();
            UpdateStationTemplateResp result = apiInstance.updateStationTemplate(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationStationTemplateAdminService#updateStationTemplate");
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
| updateStationTemplateRequest | [**APIupdateStationTemplateRequest**](NotificationStationTemplateAdminService.md#APIupdateStationTemplateRequest)|-|-|

### Return type

[**UpdateStationTemplateResp**](UpdateStationTemplateResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## updateStationTemplateWithHttpInfo

> ApiResponse<UpdateStationTemplateResp> updateStationTemplateWithHttpInfo(updateStationTemplateRequest)



更新站内信模板。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationStationTemplateAdminService;
import com.bass.bbs.api.NotificationStationTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationStationTemplateAdminService apiInstance = new NotificationStationTemplateAdminService(defaultClient);
        UpdateStationTemplateReq updateStationTemplateReq = new UpdateStationTemplateReq(); // UpdateStationTemplateReq | 
        try {
            APIupdateStationTemplateRequest request = APIupdateStationTemplateRequest.newBuilder()
                .updateStationTemplateReq(updateStationTemplateReq)
                .build();
            ApiResponse<UpdateStationTemplateResp> response = apiInstance.updateStationTemplateWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationStationTemplateAdminService#updateStationTemplate");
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
| updateStationTemplateRequest | [**APIupdateStationTemplateRequest**](NotificationStationTemplateAdminService.md#APIupdateStationTemplateRequest)|-|-|

### Return type

ApiResponse<[**UpdateStationTemplateResp**](UpdateStationTemplateResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIupdateStationTemplateRequest"></a>
## APIupdateStationTemplateRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **updateStationTemplateReq** | [**UpdateStationTemplateReq**](UpdateStationTemplateReq.md) |  | |


