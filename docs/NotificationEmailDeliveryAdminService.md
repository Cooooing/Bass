# NotificationEmailDeliveryAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**pageEmailDeliveries**](NotificationEmailDeliveryAdminService.md#pageEmailDeliveries) | **POST** /v1/admin/notification/deliveries/email/page |  |
| [**pageEmailDeliveriesWithHttpInfo**](NotificationEmailDeliveryAdminService.md#pageEmailDeliveriesWithHttpInfo) | **POST** /v1/admin/notification/deliveries/email/page |  |



## pageEmailDeliveries

> PageEmailDeliveriesResp pageEmailDeliveries(pageEmailDeliveriesRequest)



PageEmailDeliveries returns a paginated email delivery list.

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationEmailDeliveryAdminService;
import com.bass.bbs.api.NotificationEmailDeliveryAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationEmailDeliveryAdminService apiInstance = new NotificationEmailDeliveryAdminService(defaultClient);
        PageEmailDeliveriesReq pageEmailDeliveriesReq = new PageEmailDeliveriesReq(); // PageEmailDeliveriesReq | 
        try {
            APIpageEmailDeliveriesRequest request = APIpageEmailDeliveriesRequest.newBuilder()
                .pageEmailDeliveriesReq(pageEmailDeliveriesReq)
                .build();
            PageEmailDeliveriesResp result = apiInstance.pageEmailDeliveries(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationEmailDeliveryAdminService#pageEmailDeliveries");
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
| pageEmailDeliveriesRequest | [**APIpageEmailDeliveriesRequest**](NotificationEmailDeliveryAdminService.md#APIpageEmailDeliveriesRequest)|-|-|

### Return type

[**PageEmailDeliveriesResp**](PageEmailDeliveriesResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageEmailDeliveriesWithHttpInfo

> ApiResponse<PageEmailDeliveriesResp> pageEmailDeliveriesWithHttpInfo(pageEmailDeliveriesRequest)



PageEmailDeliveries returns a paginated email delivery list.

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationEmailDeliveryAdminService;
import com.bass.bbs.api.NotificationEmailDeliveryAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationEmailDeliveryAdminService apiInstance = new NotificationEmailDeliveryAdminService(defaultClient);
        PageEmailDeliveriesReq pageEmailDeliveriesReq = new PageEmailDeliveriesReq(); // PageEmailDeliveriesReq | 
        try {
            APIpageEmailDeliveriesRequest request = APIpageEmailDeliveriesRequest.newBuilder()
                .pageEmailDeliveriesReq(pageEmailDeliveriesReq)
                .build();
            ApiResponse<PageEmailDeliveriesResp> response = apiInstance.pageEmailDeliveriesWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationEmailDeliveryAdminService#pageEmailDeliveries");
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
| pageEmailDeliveriesRequest | [**APIpageEmailDeliveriesRequest**](NotificationEmailDeliveryAdminService.md#APIpageEmailDeliveriesRequest)|-|-|

### Return type

ApiResponse<[**PageEmailDeliveriesResp**](PageEmailDeliveriesResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageEmailDeliveriesRequest"></a>
## APIpageEmailDeliveriesRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageEmailDeliveriesReq** | [**PageEmailDeliveriesReq**](PageEmailDeliveriesReq.md) |  | |


