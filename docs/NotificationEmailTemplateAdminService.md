# NotificationEmailTemplateAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**pageEmailTemplateVersions**](NotificationEmailTemplateAdminService.md#pageEmailTemplateVersions) | **POST** /v1/admin/notification/templates/email/versions/page |  |
| [**pageEmailTemplateVersionsWithHttpInfo**](NotificationEmailTemplateAdminService.md#pageEmailTemplateVersionsWithHttpInfo) | **POST** /v1/admin/notification/templates/email/versions/page |  |
| [**pageEmailTemplates**](NotificationEmailTemplateAdminService.md#pageEmailTemplates) | **POST** /v1/admin/notification/templates/email/page |  |
| [**pageEmailTemplatesWithHttpInfo**](NotificationEmailTemplateAdminService.md#pageEmailTemplatesWithHttpInfo) | **POST** /v1/admin/notification/templates/email/page |  |
| [**updateEmailTemplate**](NotificationEmailTemplateAdminService.md#updateEmailTemplate) | **POST** /v1/admin/notification/templates/email/update |  |
| [**updateEmailTemplateWithHttpInfo**](NotificationEmailTemplateAdminService.md#updateEmailTemplateWithHttpInfo) | **POST** /v1/admin/notification/templates/email/update |  |



## pageEmailTemplateVersions

> PageEmailTemplateVersionsResp pageEmailTemplateVersions(pageEmailTemplateVersionsRequest)



分页查询邮件模板历史。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationEmailTemplateAdminService;
import com.bass.bbs.api.NotificationEmailTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationEmailTemplateAdminService apiInstance = new NotificationEmailTemplateAdminService(defaultClient);
        PageEmailTemplateVersionsReq pageEmailTemplateVersionsReq = new PageEmailTemplateVersionsReq(); // PageEmailTemplateVersionsReq | 
        try {
            APIpageEmailTemplateVersionsRequest request = APIpageEmailTemplateVersionsRequest.newBuilder()
                .pageEmailTemplateVersionsReq(pageEmailTemplateVersionsReq)
                .build();
            PageEmailTemplateVersionsResp result = apiInstance.pageEmailTemplateVersions(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationEmailTemplateAdminService#pageEmailTemplateVersions");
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
| pageEmailTemplateVersionsRequest | [**APIpageEmailTemplateVersionsRequest**](NotificationEmailTemplateAdminService.md#APIpageEmailTemplateVersionsRequest)|-|-|

### Return type

[**PageEmailTemplateVersionsResp**](PageEmailTemplateVersionsResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageEmailTemplateVersionsWithHttpInfo

> ApiResponse<PageEmailTemplateVersionsResp> pageEmailTemplateVersionsWithHttpInfo(pageEmailTemplateVersionsRequest)



分页查询邮件模板历史。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationEmailTemplateAdminService;
import com.bass.bbs.api.NotificationEmailTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationEmailTemplateAdminService apiInstance = new NotificationEmailTemplateAdminService(defaultClient);
        PageEmailTemplateVersionsReq pageEmailTemplateVersionsReq = new PageEmailTemplateVersionsReq(); // PageEmailTemplateVersionsReq | 
        try {
            APIpageEmailTemplateVersionsRequest request = APIpageEmailTemplateVersionsRequest.newBuilder()
                .pageEmailTemplateVersionsReq(pageEmailTemplateVersionsReq)
                .build();
            ApiResponse<PageEmailTemplateVersionsResp> response = apiInstance.pageEmailTemplateVersionsWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationEmailTemplateAdminService#pageEmailTemplateVersions");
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
| pageEmailTemplateVersionsRequest | [**APIpageEmailTemplateVersionsRequest**](NotificationEmailTemplateAdminService.md#APIpageEmailTemplateVersionsRequest)|-|-|

### Return type

ApiResponse<[**PageEmailTemplateVersionsResp**](PageEmailTemplateVersionsResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageEmailTemplateVersionsRequest"></a>
## APIpageEmailTemplateVersionsRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageEmailTemplateVersionsReq** | [**PageEmailTemplateVersionsReq**](PageEmailTemplateVersionsReq.md) |  | |



## pageEmailTemplates

> PageEmailTemplatesResp pageEmailTemplates(pageEmailTemplatesRequest)



分页查询邮件模板。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationEmailTemplateAdminService;
import com.bass.bbs.api.NotificationEmailTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationEmailTemplateAdminService apiInstance = new NotificationEmailTemplateAdminService(defaultClient);
        PageEmailTemplatesReq pageEmailTemplatesReq = new PageEmailTemplatesReq(); // PageEmailTemplatesReq | 
        try {
            APIpageEmailTemplatesRequest request = APIpageEmailTemplatesRequest.newBuilder()
                .pageEmailTemplatesReq(pageEmailTemplatesReq)
                .build();
            PageEmailTemplatesResp result = apiInstance.pageEmailTemplates(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationEmailTemplateAdminService#pageEmailTemplates");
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
| pageEmailTemplatesRequest | [**APIpageEmailTemplatesRequest**](NotificationEmailTemplateAdminService.md#APIpageEmailTemplatesRequest)|-|-|

### Return type

[**PageEmailTemplatesResp**](PageEmailTemplatesResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageEmailTemplatesWithHttpInfo

> ApiResponse<PageEmailTemplatesResp> pageEmailTemplatesWithHttpInfo(pageEmailTemplatesRequest)



分页查询邮件模板。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationEmailTemplateAdminService;
import com.bass.bbs.api.NotificationEmailTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationEmailTemplateAdminService apiInstance = new NotificationEmailTemplateAdminService(defaultClient);
        PageEmailTemplatesReq pageEmailTemplatesReq = new PageEmailTemplatesReq(); // PageEmailTemplatesReq | 
        try {
            APIpageEmailTemplatesRequest request = APIpageEmailTemplatesRequest.newBuilder()
                .pageEmailTemplatesReq(pageEmailTemplatesReq)
                .build();
            ApiResponse<PageEmailTemplatesResp> response = apiInstance.pageEmailTemplatesWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationEmailTemplateAdminService#pageEmailTemplates");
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
| pageEmailTemplatesRequest | [**APIpageEmailTemplatesRequest**](NotificationEmailTemplateAdminService.md#APIpageEmailTemplatesRequest)|-|-|

### Return type

ApiResponse<[**PageEmailTemplatesResp**](PageEmailTemplatesResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageEmailTemplatesRequest"></a>
## APIpageEmailTemplatesRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageEmailTemplatesReq** | [**PageEmailTemplatesReq**](PageEmailTemplatesReq.md) |  | |



## updateEmailTemplate

> UpdateEmailTemplateResp updateEmailTemplate(updateEmailTemplateRequest)



更新邮件模板。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationEmailTemplateAdminService;
import com.bass.bbs.api.NotificationEmailTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationEmailTemplateAdminService apiInstance = new NotificationEmailTemplateAdminService(defaultClient);
        UpdateEmailTemplateReq updateEmailTemplateReq = new UpdateEmailTemplateReq(); // UpdateEmailTemplateReq | 
        try {
            APIupdateEmailTemplateRequest request = APIupdateEmailTemplateRequest.newBuilder()
                .updateEmailTemplateReq(updateEmailTemplateReq)
                .build();
            UpdateEmailTemplateResp result = apiInstance.updateEmailTemplate(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationEmailTemplateAdminService#updateEmailTemplate");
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
| updateEmailTemplateRequest | [**APIupdateEmailTemplateRequest**](NotificationEmailTemplateAdminService.md#APIupdateEmailTemplateRequest)|-|-|

### Return type

[**UpdateEmailTemplateResp**](UpdateEmailTemplateResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## updateEmailTemplateWithHttpInfo

> ApiResponse<UpdateEmailTemplateResp> updateEmailTemplateWithHttpInfo(updateEmailTemplateRequest)



更新邮件模板。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationEmailTemplateAdminService;
import com.bass.bbs.api.NotificationEmailTemplateAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationEmailTemplateAdminService apiInstance = new NotificationEmailTemplateAdminService(defaultClient);
        UpdateEmailTemplateReq updateEmailTemplateReq = new UpdateEmailTemplateReq(); // UpdateEmailTemplateReq | 
        try {
            APIupdateEmailTemplateRequest request = APIupdateEmailTemplateRequest.newBuilder()
                .updateEmailTemplateReq(updateEmailTemplateReq)
                .build();
            ApiResponse<UpdateEmailTemplateResp> response = apiInstance.updateEmailTemplateWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationEmailTemplateAdminService#updateEmailTemplate");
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
| updateEmailTemplateRequest | [**APIupdateEmailTemplateRequest**](NotificationEmailTemplateAdminService.md#APIupdateEmailTemplateRequest)|-|-|

### Return type

ApiResponse<[**UpdateEmailTemplateResp**](UpdateEmailTemplateResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIupdateEmailTemplateRequest"></a>
## APIupdateEmailTemplateRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **updateEmailTemplateReq** | [**UpdateEmailTemplateReq**](UpdateEmailTemplateReq.md) |  | |


