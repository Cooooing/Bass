# NotificationTencentSmsTemplateAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**pageTencentSMSTemplateVersions**](NotificationTencentSmsTemplateAdminService.md#pageTencentSMSTemplateVersions) | **POST** /v1/admin/notification/templates/tencent-sms/versions/page |  |
| [**pageTencentSMSTemplateVersionsWithHttpInfo**](NotificationTencentSmsTemplateAdminService.md#pageTencentSMSTemplateVersionsWithHttpInfo) | **POST** /v1/admin/notification/templates/tencent-sms/versions/page |  |
| [**pageTencentSMSTemplates**](NotificationTencentSmsTemplateAdminService.md#pageTencentSMSTemplates) | **POST** /v1/admin/notification/templates/tencent-sms/page |  |
| [**pageTencentSMSTemplatesWithHttpInfo**](NotificationTencentSmsTemplateAdminService.md#pageTencentSMSTemplatesWithHttpInfo) | **POST** /v1/admin/notification/templates/tencent-sms/page |  |
| [**updateTencentSMSTemplate**](NotificationTencentSmsTemplateAdminService.md#updateTencentSMSTemplate) | **POST** /v1/admin/notification/templates/tencent-sms/update |  |
| [**updateTencentSMSTemplateWithHttpInfo**](NotificationTencentSmsTemplateAdminService.md#updateTencentSMSTemplateWithHttpInfo) | **POST** /v1/admin/notification/templates/tencent-sms/update |  |



## pageTencentSMSTemplateVersions

> PageTencentSMSTemplateVersionsResp pageTencentSMSTemplateVersions(pageTencentSMSTemplateVersionsRequest)



分页查询腾讯云短信模板历史。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationTencentSmsTemplateAdminService;
import com.bass.bbs.api.NotificationTencentSmsTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationTencentSmsTemplateAdminService apiInstance = new NotificationTencentSmsTemplateAdminService(defaultClient);
        PageTencentSMSTemplateVersionsReq pageTencentSMSTemplateVersionsReq = new PageTencentSMSTemplateVersionsReq(); // PageTencentSMSTemplateVersionsReq | 
        try {
            APIpageTencentSMSTemplateVersionsRequest request = APIpageTencentSMSTemplateVersionsRequest.newBuilder()
                .pageTencentSMSTemplateVersionsReq(pageTencentSMSTemplateVersionsReq)
                .build();
            PageTencentSMSTemplateVersionsResp result = apiInstance.pageTencentSMSTemplateVersions(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationTencentSmsTemplateAdminService#pageTencentSMSTemplateVersions");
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
| pageTencentSMSTemplateVersionsRequest | [**APIpageTencentSMSTemplateVersionsRequest**](NotificationTencentSmsTemplateAdminService.md#APIpageTencentSMSTemplateVersionsRequest)|-|-|

### Return type

[**PageTencentSMSTemplateVersionsResp**](PageTencentSMSTemplateVersionsResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageTencentSMSTemplateVersionsWithHttpInfo

> ApiResponse<PageTencentSMSTemplateVersionsResp> pageTencentSMSTemplateVersionsWithHttpInfo(pageTencentSMSTemplateVersionsRequest)



分页查询腾讯云短信模板历史。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationTencentSmsTemplateAdminService;
import com.bass.bbs.api.NotificationTencentSmsTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationTencentSmsTemplateAdminService apiInstance = new NotificationTencentSmsTemplateAdminService(defaultClient);
        PageTencentSMSTemplateVersionsReq pageTencentSMSTemplateVersionsReq = new PageTencentSMSTemplateVersionsReq(); // PageTencentSMSTemplateVersionsReq | 
        try {
            APIpageTencentSMSTemplateVersionsRequest request = APIpageTencentSMSTemplateVersionsRequest.newBuilder()
                .pageTencentSMSTemplateVersionsReq(pageTencentSMSTemplateVersionsReq)
                .build();
            ApiResponse<PageTencentSMSTemplateVersionsResp> response = apiInstance.pageTencentSMSTemplateVersionsWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationTencentSmsTemplateAdminService#pageTencentSMSTemplateVersions");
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
| pageTencentSMSTemplateVersionsRequest | [**APIpageTencentSMSTemplateVersionsRequest**](NotificationTencentSmsTemplateAdminService.md#APIpageTencentSMSTemplateVersionsRequest)|-|-|

### Return type

ApiResponse<[**PageTencentSMSTemplateVersionsResp**](PageTencentSMSTemplateVersionsResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageTencentSMSTemplateVersionsRequest"></a>
## APIpageTencentSMSTemplateVersionsRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageTencentSMSTemplateVersionsReq** | [**PageTencentSMSTemplateVersionsReq**](PageTencentSMSTemplateVersionsReq.md) |  | |



## pageTencentSMSTemplates

> PageTencentSMSTemplatesResp pageTencentSMSTemplates(pageTencentSMSTemplatesRequest)



分页查询腾讯云短信模板。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationTencentSmsTemplateAdminService;
import com.bass.bbs.api.NotificationTencentSmsTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationTencentSmsTemplateAdminService apiInstance = new NotificationTencentSmsTemplateAdminService(defaultClient);
        PageTencentSMSTemplatesReq pageTencentSMSTemplatesReq = new PageTencentSMSTemplatesReq(); // PageTencentSMSTemplatesReq | 
        try {
            APIpageTencentSMSTemplatesRequest request = APIpageTencentSMSTemplatesRequest.newBuilder()
                .pageTencentSMSTemplatesReq(pageTencentSMSTemplatesReq)
                .build();
            PageTencentSMSTemplatesResp result = apiInstance.pageTencentSMSTemplates(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationTencentSmsTemplateAdminService#pageTencentSMSTemplates");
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
| pageTencentSMSTemplatesRequest | [**APIpageTencentSMSTemplatesRequest**](NotificationTencentSmsTemplateAdminService.md#APIpageTencentSMSTemplatesRequest)|-|-|

### Return type

[**PageTencentSMSTemplatesResp**](PageTencentSMSTemplatesResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageTencentSMSTemplatesWithHttpInfo

> ApiResponse<PageTencentSMSTemplatesResp> pageTencentSMSTemplatesWithHttpInfo(pageTencentSMSTemplatesRequest)



分页查询腾讯云短信模板。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationTencentSmsTemplateAdminService;
import com.bass.bbs.api.NotificationTencentSmsTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationTencentSmsTemplateAdminService apiInstance = new NotificationTencentSmsTemplateAdminService(defaultClient);
        PageTencentSMSTemplatesReq pageTencentSMSTemplatesReq = new PageTencentSMSTemplatesReq(); // PageTencentSMSTemplatesReq | 
        try {
            APIpageTencentSMSTemplatesRequest request = APIpageTencentSMSTemplatesRequest.newBuilder()
                .pageTencentSMSTemplatesReq(pageTencentSMSTemplatesReq)
                .build();
            ApiResponse<PageTencentSMSTemplatesResp> response = apiInstance.pageTencentSMSTemplatesWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationTencentSmsTemplateAdminService#pageTencentSMSTemplates");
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
| pageTencentSMSTemplatesRequest | [**APIpageTencentSMSTemplatesRequest**](NotificationTencentSmsTemplateAdminService.md#APIpageTencentSMSTemplatesRequest)|-|-|

### Return type

ApiResponse<[**PageTencentSMSTemplatesResp**](PageTencentSMSTemplatesResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageTencentSMSTemplatesRequest"></a>
## APIpageTencentSMSTemplatesRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageTencentSMSTemplatesReq** | [**PageTencentSMSTemplatesReq**](PageTencentSMSTemplatesReq.md) |  | |



## updateTencentSMSTemplate

> UpdateTencentSMSTemplateResp updateTencentSMSTemplate(updateTencentSMSTemplateRequest)



更新腾讯云短信模板。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationTencentSmsTemplateAdminService;
import com.bass.bbs.api.NotificationTencentSmsTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationTencentSmsTemplateAdminService apiInstance = new NotificationTencentSmsTemplateAdminService(defaultClient);
        UpdateTencentSMSTemplateReq updateTencentSMSTemplateReq = new UpdateTencentSMSTemplateReq(); // UpdateTencentSMSTemplateReq | 
        try {
            APIupdateTencentSMSTemplateRequest request = APIupdateTencentSMSTemplateRequest.newBuilder()
                .updateTencentSMSTemplateReq(updateTencentSMSTemplateReq)
                .build();
            UpdateTencentSMSTemplateResp result = apiInstance.updateTencentSMSTemplate(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationTencentSmsTemplateAdminService#updateTencentSMSTemplate");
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
| updateTencentSMSTemplateRequest | [**APIupdateTencentSMSTemplateRequest**](NotificationTencentSmsTemplateAdminService.md#APIupdateTencentSMSTemplateRequest)|-|-|

### Return type

[**UpdateTencentSMSTemplateResp**](UpdateTencentSMSTemplateResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## updateTencentSMSTemplateWithHttpInfo

> ApiResponse<UpdateTencentSMSTemplateResp> updateTencentSMSTemplateWithHttpInfo(updateTencentSMSTemplateRequest)



更新腾讯云短信模板。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationTencentSmsTemplateAdminService;
import com.bass.bbs.api.NotificationTencentSmsTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationTencentSmsTemplateAdminService apiInstance = new NotificationTencentSmsTemplateAdminService(defaultClient);
        UpdateTencentSMSTemplateReq updateTencentSMSTemplateReq = new UpdateTencentSMSTemplateReq(); // UpdateTencentSMSTemplateReq | 
        try {
            APIupdateTencentSMSTemplateRequest request = APIupdateTencentSMSTemplateRequest.newBuilder()
                .updateTencentSMSTemplateReq(updateTencentSMSTemplateReq)
                .build();
            ApiResponse<UpdateTencentSMSTemplateResp> response = apiInstance.updateTencentSMSTemplateWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationTencentSmsTemplateAdminService#updateTencentSMSTemplate");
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
| updateTencentSMSTemplateRequest | [**APIupdateTencentSMSTemplateRequest**](NotificationTencentSmsTemplateAdminService.md#APIupdateTencentSMSTemplateRequest)|-|-|

### Return type

ApiResponse<[**UpdateTencentSMSTemplateResp**](UpdateTencentSMSTemplateResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIupdateTencentSMSTemplateRequest"></a>
## APIupdateTencentSMSTemplateRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **updateTencentSMSTemplateReq** | [**UpdateTencentSMSTemplateReq**](UpdateTencentSMSTemplateReq.md) |  | |


