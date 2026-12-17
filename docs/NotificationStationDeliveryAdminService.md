# NotificationStationDeliveryAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**pageStationDeliveries**](NotificationStationDeliveryAdminService.md#pageStationDeliveries) | **POST** /v1/admin/notification/deliveries/station/page |  |
| [**pageStationDeliveriesWithHttpInfo**](NotificationStationDeliveryAdminService.md#pageStationDeliveriesWithHttpInfo) | **POST** /v1/admin/notification/deliveries/station/page |  |



## pageStationDeliveries

> PageStationDeliveriesResp pageStationDeliveries(pageStationDeliveriesRequest)



PageStationDeliveries returns a paginated station delivery list.

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationStationDeliveryAdminService;
import com.bass.bbs.api.NotificationStationDeliveryAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationStationDeliveryAdminService apiInstance = new NotificationStationDeliveryAdminService(defaultClient);
        PageStationDeliveriesReq pageStationDeliveriesReq = new PageStationDeliveriesReq(); // PageStationDeliveriesReq | 
        try {
            APIpageStationDeliveriesRequest request = APIpageStationDeliveriesRequest.newBuilder()
                .pageStationDeliveriesReq(pageStationDeliveriesReq)
                .build();
            PageStationDeliveriesResp result = apiInstance.pageStationDeliveries(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationStationDeliveryAdminService#pageStationDeliveries");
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
| pageStationDeliveriesRequest | [**APIpageStationDeliveriesRequest**](NotificationStationDeliveryAdminService.md#APIpageStationDeliveriesRequest)|-|-|

### Return type

[**PageStationDeliveriesResp**](PageStationDeliveriesResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageStationDeliveriesWithHttpInfo

> ApiResponse<PageStationDeliveriesResp> pageStationDeliveriesWithHttpInfo(pageStationDeliveriesRequest)



PageStationDeliveries returns a paginated station delivery list.

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationStationDeliveryAdminService;
import com.bass.bbs.api.NotificationStationDeliveryAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationStationDeliveryAdminService apiInstance = new NotificationStationDeliveryAdminService(defaultClient);
        PageStationDeliveriesReq pageStationDeliveriesReq = new PageStationDeliveriesReq(); // PageStationDeliveriesReq | 
        try {
            APIpageStationDeliveriesRequest request = APIpageStationDeliveriesRequest.newBuilder()
                .pageStationDeliveriesReq(pageStationDeliveriesReq)
                .build();
            ApiResponse<PageStationDeliveriesResp> response = apiInstance.pageStationDeliveriesWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationStationDeliveryAdminService#pageStationDeliveries");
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
| pageStationDeliveriesRequest | [**APIpageStationDeliveriesRequest**](NotificationStationDeliveryAdminService.md#APIpageStationDeliveriesRequest)|-|-|

### Return type

ApiResponse<[**PageStationDeliveriesResp**](PageStationDeliveriesResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageStationDeliveriesRequest"></a>
## APIpageStationDeliveriesRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageStationDeliveriesReq** | [**PageStationDeliveriesReq**](PageStationDeliveriesReq.md) |  | |


