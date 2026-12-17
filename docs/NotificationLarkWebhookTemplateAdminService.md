# NotificationLarkWebhookTemplateAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**pageLarkWebhookTemplateVersions**](NotificationLarkWebhookTemplateAdminService.md#pageLarkWebhookTemplateVersions) | **POST** /v1/admin/notification/templates/lark-webhook/versions/page |  |
| [**pageLarkWebhookTemplateVersionsWithHttpInfo**](NotificationLarkWebhookTemplateAdminService.md#pageLarkWebhookTemplateVersionsWithHttpInfo) | **POST** /v1/admin/notification/templates/lark-webhook/versions/page |  |
| [**pageLarkWebhookTemplates**](NotificationLarkWebhookTemplateAdminService.md#pageLarkWebhookTemplates) | **POST** /v1/admin/notification/templates/lark-webhook/page |  |
| [**pageLarkWebhookTemplatesWithHttpInfo**](NotificationLarkWebhookTemplateAdminService.md#pageLarkWebhookTemplatesWithHttpInfo) | **POST** /v1/admin/notification/templates/lark-webhook/page |  |
| [**updateLarkWebhookTemplate**](NotificationLarkWebhookTemplateAdminService.md#updateLarkWebhookTemplate) | **POST** /v1/admin/notification/templates/lark-webhook/update |  |
| [**updateLarkWebhookTemplateWithHttpInfo**](NotificationLarkWebhookTemplateAdminService.md#updateLarkWebhookTemplateWithHttpInfo) | **POST** /v1/admin/notification/templates/lark-webhook/update |  |



## pageLarkWebhookTemplateVersions

> PageLarkWebhookTemplateVersionsResp pageLarkWebhookTemplateVersions(pageLarkWebhookTemplateVersionsRequest)



分页查询 Lark webhook 模板历史。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationLarkWebhookTemplateAdminService;
import com.bass.bbs.api.NotificationLarkWebhookTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationLarkWebhookTemplateAdminService apiInstance = new NotificationLarkWebhookTemplateAdminService(defaultClient);
        PageLarkWebhookTemplateVersionsReq pageLarkWebhookTemplateVersionsReq = new PageLarkWebhookTemplateVersionsReq(); // PageLarkWebhookTemplateVersionsReq | 
        try {
            APIpageLarkWebhookTemplateVersionsRequest request = APIpageLarkWebhookTemplateVersionsRequest.newBuilder()
                .pageLarkWebhookTemplateVersionsReq(pageLarkWebhookTemplateVersionsReq)
                .build();
            PageLarkWebhookTemplateVersionsResp result = apiInstance.pageLarkWebhookTemplateVersions(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationLarkWebhookTemplateAdminService#pageLarkWebhookTemplateVersions");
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
| pageLarkWebhookTemplateVersionsRequest | [**APIpageLarkWebhookTemplateVersionsRequest**](NotificationLarkWebhookTemplateAdminService.md#APIpageLarkWebhookTemplateVersionsRequest)|-|-|

### Return type

[**PageLarkWebhookTemplateVersionsResp**](PageLarkWebhookTemplateVersionsResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageLarkWebhookTemplateVersionsWithHttpInfo

> ApiResponse<PageLarkWebhookTemplateVersionsResp> pageLarkWebhookTemplateVersionsWithHttpInfo(pageLarkWebhookTemplateVersionsRequest)



分页查询 Lark webhook 模板历史。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationLarkWebhookTemplateAdminService;
import com.bass.bbs.api.NotificationLarkWebhookTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationLarkWebhookTemplateAdminService apiInstance = new NotificationLarkWebhookTemplateAdminService(defaultClient);
        PageLarkWebhookTemplateVersionsReq pageLarkWebhookTemplateVersionsReq = new PageLarkWebhookTemplateVersionsReq(); // PageLarkWebhookTemplateVersionsReq | 
        try {
            APIpageLarkWebhookTemplateVersionsRequest request = APIpageLarkWebhookTemplateVersionsRequest.newBuilder()
                .pageLarkWebhookTemplateVersionsReq(pageLarkWebhookTemplateVersionsReq)
                .build();
            ApiResponse<PageLarkWebhookTemplateVersionsResp> response = apiInstance.pageLarkWebhookTemplateVersionsWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationLarkWebhookTemplateAdminService#pageLarkWebhookTemplateVersions");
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
| pageLarkWebhookTemplateVersionsRequest | [**APIpageLarkWebhookTemplateVersionsRequest**](NotificationLarkWebhookTemplateAdminService.md#APIpageLarkWebhookTemplateVersionsRequest)|-|-|

### Return type

ApiResponse<[**PageLarkWebhookTemplateVersionsResp**](PageLarkWebhookTemplateVersionsResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageLarkWebhookTemplateVersionsRequest"></a>
## APIpageLarkWebhookTemplateVersionsRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageLarkWebhookTemplateVersionsReq** | [**PageLarkWebhookTemplateVersionsReq**](PageLarkWebhookTemplateVersionsReq.md) |  | |



## pageLarkWebhookTemplates

> PageLarkWebhookTemplatesResp pageLarkWebhookTemplates(pageLarkWebhookTemplatesRequest)



分页查询 Lark webhook 模板。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationLarkWebhookTemplateAdminService;
import com.bass.bbs.api.NotificationLarkWebhookTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationLarkWebhookTemplateAdminService apiInstance = new NotificationLarkWebhookTemplateAdminService(defaultClient);
        PageLarkWebhookTemplatesReq pageLarkWebhookTemplatesReq = new PageLarkWebhookTemplatesReq(); // PageLarkWebhookTemplatesReq | 
        try {
            APIpageLarkWebhookTemplatesRequest request = APIpageLarkWebhookTemplatesRequest.newBuilder()
                .pageLarkWebhookTemplatesReq(pageLarkWebhookTemplatesReq)
                .build();
            PageLarkWebhookTemplatesResp result = apiInstance.pageLarkWebhookTemplates(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationLarkWebhookTemplateAdminService#pageLarkWebhookTemplates");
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
| pageLarkWebhookTemplatesRequest | [**APIpageLarkWebhookTemplatesRequest**](NotificationLarkWebhookTemplateAdminService.md#APIpageLarkWebhookTemplatesRequest)|-|-|

### Return type

[**PageLarkWebhookTemplatesResp**](PageLarkWebhookTemplatesResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageLarkWebhookTemplatesWithHttpInfo

> ApiResponse<PageLarkWebhookTemplatesResp> pageLarkWebhookTemplatesWithHttpInfo(pageLarkWebhookTemplatesRequest)



分页查询 Lark webhook 模板。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationLarkWebhookTemplateAdminService;
import com.bass.bbs.api.NotificationLarkWebhookTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationLarkWebhookTemplateAdminService apiInstance = new NotificationLarkWebhookTemplateAdminService(defaultClient);
        PageLarkWebhookTemplatesReq pageLarkWebhookTemplatesReq = new PageLarkWebhookTemplatesReq(); // PageLarkWebhookTemplatesReq | 
        try {
            APIpageLarkWebhookTemplatesRequest request = APIpageLarkWebhookTemplatesRequest.newBuilder()
                .pageLarkWebhookTemplatesReq(pageLarkWebhookTemplatesReq)
                .build();
            ApiResponse<PageLarkWebhookTemplatesResp> response = apiInstance.pageLarkWebhookTemplatesWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationLarkWebhookTemplateAdminService#pageLarkWebhookTemplates");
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
| pageLarkWebhookTemplatesRequest | [**APIpageLarkWebhookTemplatesRequest**](NotificationLarkWebhookTemplateAdminService.md#APIpageLarkWebhookTemplatesRequest)|-|-|

### Return type

ApiResponse<[**PageLarkWebhookTemplatesResp**](PageLarkWebhookTemplatesResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageLarkWebhookTemplatesRequest"></a>
## APIpageLarkWebhookTemplatesRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageLarkWebhookTemplatesReq** | [**PageLarkWebhookTemplatesReq**](PageLarkWebhookTemplatesReq.md) |  | |



## updateLarkWebhookTemplate

> UpdateLarkWebhookTemplateResp updateLarkWebhookTemplate(updateLarkWebhookTemplateRequest)



更新 Lark webhook 模板。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationLarkWebhookTemplateAdminService;
import com.bass.bbs.api.NotificationLarkWebhookTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationLarkWebhookTemplateAdminService apiInstance = new NotificationLarkWebhookTemplateAdminService(defaultClient);
        UpdateLarkWebhookTemplateReq updateLarkWebhookTemplateReq = new UpdateLarkWebhookTemplateReq(); // UpdateLarkWebhookTemplateReq | 
        try {
            APIupdateLarkWebhookTemplateRequest request = APIupdateLarkWebhookTemplateRequest.newBuilder()
                .updateLarkWebhookTemplateReq(updateLarkWebhookTemplateReq)
                .build();
            UpdateLarkWebhookTemplateResp result = apiInstance.updateLarkWebhookTemplate(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationLarkWebhookTemplateAdminService#updateLarkWebhookTemplate");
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
| updateLarkWebhookTemplateRequest | [**APIupdateLarkWebhookTemplateRequest**](NotificationLarkWebhookTemplateAdminService.md#APIupdateLarkWebhookTemplateRequest)|-|-|

### Return type

[**UpdateLarkWebhookTemplateResp**](UpdateLarkWebhookTemplateResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## updateLarkWebhookTemplateWithHttpInfo

> ApiResponse<UpdateLarkWebhookTemplateResp> updateLarkWebhookTemplateWithHttpInfo(updateLarkWebhookTemplateRequest)



更新 Lark webhook 模板。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationLarkWebhookTemplateAdminService;
import com.bass.bbs.api.NotificationLarkWebhookTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationLarkWebhookTemplateAdminService apiInstance = new NotificationLarkWebhookTemplateAdminService(defaultClient);
        UpdateLarkWebhookTemplateReq updateLarkWebhookTemplateReq = new UpdateLarkWebhookTemplateReq(); // UpdateLarkWebhookTemplateReq | 
        try {
            APIupdateLarkWebhookTemplateRequest request = APIupdateLarkWebhookTemplateRequest.newBuilder()
                .updateLarkWebhookTemplateReq(updateLarkWebhookTemplateReq)
                .build();
            ApiResponse<UpdateLarkWebhookTemplateResp> response = apiInstance.updateLarkWebhookTemplateWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationLarkWebhookTemplateAdminService#updateLarkWebhookTemplate");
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
| updateLarkWebhookTemplateRequest | [**APIupdateLarkWebhookTemplateRequest**](NotificationLarkWebhookTemplateAdminService.md#APIupdateLarkWebhookTemplateRequest)|-|-|

### Return type

ApiResponse<[**UpdateLarkWebhookTemplateResp**](UpdateLarkWebhookTemplateResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIupdateLarkWebhookTemplateRequest"></a>
## APIupdateLarkWebhookTemplateRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **updateLarkWebhookTemplateReq** | [**UpdateLarkWebhookTemplateReq**](UpdateLarkWebhookTemplateReq.md) |  | |


