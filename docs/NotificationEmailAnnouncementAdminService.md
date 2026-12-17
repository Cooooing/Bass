# NotificationEmailAnnouncementAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**createEmailAnnouncement**](NotificationEmailAnnouncementAdminService.md#createEmailAnnouncement) | **POST** /v1/admin/notification/email-announcements/create |  |
| [**createEmailAnnouncementWithHttpInfo**](NotificationEmailAnnouncementAdminService.md#createEmailAnnouncementWithHttpInfo) | **POST** /v1/admin/notification/email-announcements/create |  |
| [**pageEmailAnnouncements**](NotificationEmailAnnouncementAdminService.md#pageEmailAnnouncements) | **POST** /v1/admin/notification/email-announcements/page |  |
| [**pageEmailAnnouncementsWithHttpInfo**](NotificationEmailAnnouncementAdminService.md#pageEmailAnnouncementsWithHttpInfo) | **POST** /v1/admin/notification/email-announcements/page |  |



## createEmailAnnouncement

> CreateEmailAnnouncementResp createEmailAnnouncement(createEmailAnnouncementRequest)



创建邮件公告并提交立即或定时发送。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationEmailAnnouncementAdminService;
import com.bass.bbs.api.NotificationEmailAnnouncementAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationEmailAnnouncementAdminService apiInstance = new NotificationEmailAnnouncementAdminService(defaultClient);
        CreateEmailAnnouncementReq createEmailAnnouncementReq = new CreateEmailAnnouncementReq(); // CreateEmailAnnouncementReq | 
        try {
            APIcreateEmailAnnouncementRequest request = APIcreateEmailAnnouncementRequest.newBuilder()
                .createEmailAnnouncementReq(createEmailAnnouncementReq)
                .build();
            CreateEmailAnnouncementResp result = apiInstance.createEmailAnnouncement(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationEmailAnnouncementAdminService#createEmailAnnouncement");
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
| createEmailAnnouncementRequest | [**APIcreateEmailAnnouncementRequest**](NotificationEmailAnnouncementAdminService.md#APIcreateEmailAnnouncementRequest)|-|-|

### Return type

[**CreateEmailAnnouncementResp**](CreateEmailAnnouncementResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## createEmailAnnouncementWithHttpInfo

> ApiResponse<CreateEmailAnnouncementResp> createEmailAnnouncementWithHttpInfo(createEmailAnnouncementRequest)



创建邮件公告并提交立即或定时发送。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationEmailAnnouncementAdminService;
import com.bass.bbs.api.NotificationEmailAnnouncementAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationEmailAnnouncementAdminService apiInstance = new NotificationEmailAnnouncementAdminService(defaultClient);
        CreateEmailAnnouncementReq createEmailAnnouncementReq = new CreateEmailAnnouncementReq(); // CreateEmailAnnouncementReq | 
        try {
            APIcreateEmailAnnouncementRequest request = APIcreateEmailAnnouncementRequest.newBuilder()
                .createEmailAnnouncementReq(createEmailAnnouncementReq)
                .build();
            ApiResponse<CreateEmailAnnouncementResp> response = apiInstance.createEmailAnnouncementWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationEmailAnnouncementAdminService#createEmailAnnouncement");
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
| createEmailAnnouncementRequest | [**APIcreateEmailAnnouncementRequest**](NotificationEmailAnnouncementAdminService.md#APIcreateEmailAnnouncementRequest)|-|-|

### Return type

ApiResponse<[**CreateEmailAnnouncementResp**](CreateEmailAnnouncementResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIcreateEmailAnnouncementRequest"></a>
## APIcreateEmailAnnouncementRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **createEmailAnnouncementReq** | [**CreateEmailAnnouncementReq**](CreateEmailAnnouncementReq.md) |  | |



## pageEmailAnnouncements

> PageEmailAnnouncementsResp pageEmailAnnouncements(pageEmailAnnouncementsRequest)



分页查询邮件公告。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationEmailAnnouncementAdminService;
import com.bass.bbs.api.NotificationEmailAnnouncementAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationEmailAnnouncementAdminService apiInstance = new NotificationEmailAnnouncementAdminService(defaultClient);
        PageEmailAnnouncementsReq pageEmailAnnouncementsReq = new PageEmailAnnouncementsReq(); // PageEmailAnnouncementsReq | 
        try {
            APIpageEmailAnnouncementsRequest request = APIpageEmailAnnouncementsRequest.newBuilder()
                .pageEmailAnnouncementsReq(pageEmailAnnouncementsReq)
                .build();
            PageEmailAnnouncementsResp result = apiInstance.pageEmailAnnouncements(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationEmailAnnouncementAdminService#pageEmailAnnouncements");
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
| pageEmailAnnouncementsRequest | [**APIpageEmailAnnouncementsRequest**](NotificationEmailAnnouncementAdminService.md#APIpageEmailAnnouncementsRequest)|-|-|

### Return type

[**PageEmailAnnouncementsResp**](PageEmailAnnouncementsResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageEmailAnnouncementsWithHttpInfo

> ApiResponse<PageEmailAnnouncementsResp> pageEmailAnnouncementsWithHttpInfo(pageEmailAnnouncementsRequest)



分页查询邮件公告。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationEmailAnnouncementAdminService;
import com.bass.bbs.api.NotificationEmailAnnouncementAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationEmailAnnouncementAdminService apiInstance = new NotificationEmailAnnouncementAdminService(defaultClient);
        PageEmailAnnouncementsReq pageEmailAnnouncementsReq = new PageEmailAnnouncementsReq(); // PageEmailAnnouncementsReq | 
        try {
            APIpageEmailAnnouncementsRequest request = APIpageEmailAnnouncementsRequest.newBuilder()
                .pageEmailAnnouncementsReq(pageEmailAnnouncementsReq)
                .build();
            ApiResponse<PageEmailAnnouncementsResp> response = apiInstance.pageEmailAnnouncementsWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationEmailAnnouncementAdminService#pageEmailAnnouncements");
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
| pageEmailAnnouncementsRequest | [**APIpageEmailAnnouncementsRequest**](NotificationEmailAnnouncementAdminService.md#APIpageEmailAnnouncementsRequest)|-|-|

### Return type

ApiResponse<[**PageEmailAnnouncementsResp**](PageEmailAnnouncementsResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageEmailAnnouncementsRequest"></a>
## APIpageEmailAnnouncementsRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageEmailAnnouncementsReq** | [**PageEmailAnnouncementsReq**](PageEmailAnnouncementsReq.md) |  | |


