# NotificationStationAnnouncementAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**createStationAnnouncement**](NotificationStationAnnouncementAdminService.md#createStationAnnouncement) | **POST** /v1/admin/notification/announcements/create |  |
| [**createStationAnnouncementWithHttpInfo**](NotificationStationAnnouncementAdminService.md#createStationAnnouncementWithHttpInfo) | **POST** /v1/admin/notification/announcements/create |  |
| [**pageStationAnnouncements**](NotificationStationAnnouncementAdminService.md#pageStationAnnouncements) | **POST** /v1/admin/notification/announcements/page |  |
| [**pageStationAnnouncementsWithHttpInfo**](NotificationStationAnnouncementAdminService.md#pageStationAnnouncementsWithHttpInfo) | **POST** /v1/admin/notification/announcements/page |  |



## createStationAnnouncement

> CreateStationAnnouncementResp createStationAnnouncement(createStationAnnouncementRequest)



创建公告并提交立即或定时发送。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationStationAnnouncementAdminService;
import com.bass.bbs.api.NotificationStationAnnouncementAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationStationAnnouncementAdminService apiInstance = new NotificationStationAnnouncementAdminService(defaultClient);
        CreateStationAnnouncementReq createStationAnnouncementReq = new CreateStationAnnouncementReq(); // CreateStationAnnouncementReq | 
        try {
            APIcreateStationAnnouncementRequest request = APIcreateStationAnnouncementRequest.newBuilder()
                .createStationAnnouncementReq(createStationAnnouncementReq)
                .build();
            CreateStationAnnouncementResp result = apiInstance.createStationAnnouncement(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationStationAnnouncementAdminService#createStationAnnouncement");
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
| createStationAnnouncementRequest | [**APIcreateStationAnnouncementRequest**](NotificationStationAnnouncementAdminService.md#APIcreateStationAnnouncementRequest)|-|-|

### Return type

[**CreateStationAnnouncementResp**](CreateStationAnnouncementResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## createStationAnnouncementWithHttpInfo

> ApiResponse<CreateStationAnnouncementResp> createStationAnnouncementWithHttpInfo(createStationAnnouncementRequest)



创建公告并提交立即或定时发送。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationStationAnnouncementAdminService;
import com.bass.bbs.api.NotificationStationAnnouncementAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationStationAnnouncementAdminService apiInstance = new NotificationStationAnnouncementAdminService(defaultClient);
        CreateStationAnnouncementReq createStationAnnouncementReq = new CreateStationAnnouncementReq(); // CreateStationAnnouncementReq | 
        try {
            APIcreateStationAnnouncementRequest request = APIcreateStationAnnouncementRequest.newBuilder()
                .createStationAnnouncementReq(createStationAnnouncementReq)
                .build();
            ApiResponse<CreateStationAnnouncementResp> response = apiInstance.createStationAnnouncementWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationStationAnnouncementAdminService#createStationAnnouncement");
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
| createStationAnnouncementRequest | [**APIcreateStationAnnouncementRequest**](NotificationStationAnnouncementAdminService.md#APIcreateStationAnnouncementRequest)|-|-|

### Return type

ApiResponse<[**CreateStationAnnouncementResp**](CreateStationAnnouncementResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIcreateStationAnnouncementRequest"></a>
## APIcreateStationAnnouncementRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **createStationAnnouncementReq** | [**CreateStationAnnouncementReq**](CreateStationAnnouncementReq.md) |  | |



## pageStationAnnouncements

> PageStationAnnouncementsResp pageStationAnnouncements(pageStationAnnouncementsRequest)



分页查询站内信公告。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationStationAnnouncementAdminService;
import com.bass.bbs.api.NotificationStationAnnouncementAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationStationAnnouncementAdminService apiInstance = new NotificationStationAnnouncementAdminService(defaultClient);
        PageStationAnnouncementsReq pageStationAnnouncementsReq = new PageStationAnnouncementsReq(); // PageStationAnnouncementsReq | 
        try {
            APIpageStationAnnouncementsRequest request = APIpageStationAnnouncementsRequest.newBuilder()
                .pageStationAnnouncementsReq(pageStationAnnouncementsReq)
                .build();
            PageStationAnnouncementsResp result = apiInstance.pageStationAnnouncements(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationStationAnnouncementAdminService#pageStationAnnouncements");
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
| pageStationAnnouncementsRequest | [**APIpageStationAnnouncementsRequest**](NotificationStationAnnouncementAdminService.md#APIpageStationAnnouncementsRequest)|-|-|

### Return type

[**PageStationAnnouncementsResp**](PageStationAnnouncementsResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageStationAnnouncementsWithHttpInfo

> ApiResponse<PageStationAnnouncementsResp> pageStationAnnouncementsWithHttpInfo(pageStationAnnouncementsRequest)



分页查询站内信公告。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationStationAnnouncementAdminService;
import com.bass.bbs.api.NotificationStationAnnouncementAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationStationAnnouncementAdminService apiInstance = new NotificationStationAnnouncementAdminService(defaultClient);
        PageStationAnnouncementsReq pageStationAnnouncementsReq = new PageStationAnnouncementsReq(); // PageStationAnnouncementsReq | 
        try {
            APIpageStationAnnouncementsRequest request = APIpageStationAnnouncementsRequest.newBuilder()
                .pageStationAnnouncementsReq(pageStationAnnouncementsReq)
                .build();
            ApiResponse<PageStationAnnouncementsResp> response = apiInstance.pageStationAnnouncementsWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationStationAnnouncementAdminService#pageStationAnnouncements");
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
| pageStationAnnouncementsRequest | [**APIpageStationAnnouncementsRequest**](NotificationStationAnnouncementAdminService.md#APIpageStationAnnouncementsRequest)|-|-|

### Return type

ApiResponse<[**PageStationAnnouncementsResp**](PageStationAnnouncementsResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageStationAnnouncementsRequest"></a>
## APIpageStationAnnouncementsRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageStationAnnouncementsReq** | [**PageStationAnnouncementsReq**](PageStationAnnouncementsReq.md) |  | |


