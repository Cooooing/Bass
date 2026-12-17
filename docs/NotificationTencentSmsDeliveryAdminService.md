# NotificationTencentSmsDeliveryAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**pageTencentSMSDeliveries**](NotificationTencentSmsDeliveryAdminService.md#pageTencentSMSDeliveries) | **POST** /v1/admin/notification/deliveries/tencent-sms/page |  |
| [**pageTencentSMSDeliveriesWithHttpInfo**](NotificationTencentSmsDeliveryAdminService.md#pageTencentSMSDeliveriesWithHttpInfo) | **POST** /v1/admin/notification/deliveries/tencent-sms/page |  |



## pageTencentSMSDeliveries

> PageTencentSMSDeliveriesResp pageTencentSMSDeliveries(pageTencentSMSDeliveriesRequest)



PageTencentSMSDeliveries returns a paginated SMS delivery list.

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationTencentSmsDeliveryAdminService;
import com.bass.bbs.api.NotificationTencentSmsDeliveryAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationTencentSmsDeliveryAdminService apiInstance = new NotificationTencentSmsDeliveryAdminService(defaultClient);
        PageTencentSMSDeliveriesReq pageTencentSMSDeliveriesReq = new PageTencentSMSDeliveriesReq(); // PageTencentSMSDeliveriesReq | 
        try {
            APIpageTencentSMSDeliveriesRequest request = APIpageTencentSMSDeliveriesRequest.newBuilder()
                .pageTencentSMSDeliveriesReq(pageTencentSMSDeliveriesReq)
                .build();
            PageTencentSMSDeliveriesResp result = apiInstance.pageTencentSMSDeliveries(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationTencentSmsDeliveryAdminService#pageTencentSMSDeliveries");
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
| pageTencentSMSDeliveriesRequest | [**APIpageTencentSMSDeliveriesRequest**](NotificationTencentSmsDeliveryAdminService.md#APIpageTencentSMSDeliveriesRequest)|-|-|

### Return type

[**PageTencentSMSDeliveriesResp**](PageTencentSMSDeliveriesResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageTencentSMSDeliveriesWithHttpInfo

> ApiResponse<PageTencentSMSDeliveriesResp> pageTencentSMSDeliveriesWithHttpInfo(pageTencentSMSDeliveriesRequest)



PageTencentSMSDeliveries returns a paginated SMS delivery list.

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationTencentSmsDeliveryAdminService;
import com.bass.bbs.api.NotificationTencentSmsDeliveryAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationTencentSmsDeliveryAdminService apiInstance = new NotificationTencentSmsDeliveryAdminService(defaultClient);
        PageTencentSMSDeliveriesReq pageTencentSMSDeliveriesReq = new PageTencentSMSDeliveriesReq(); // PageTencentSMSDeliveriesReq | 
        try {
            APIpageTencentSMSDeliveriesRequest request = APIpageTencentSMSDeliveriesRequest.newBuilder()
                .pageTencentSMSDeliveriesReq(pageTencentSMSDeliveriesReq)
                .build();
            ApiResponse<PageTencentSMSDeliveriesResp> response = apiInstance.pageTencentSMSDeliveriesWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationTencentSmsDeliveryAdminService#pageTencentSMSDeliveries");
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
| pageTencentSMSDeliveriesRequest | [**APIpageTencentSMSDeliveriesRequest**](NotificationTencentSmsDeliveryAdminService.md#APIpageTencentSMSDeliveriesRequest)|-|-|

### Return type

ApiResponse<[**PageTencentSMSDeliveriesResp**](PageTencentSMSDeliveriesResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageTencentSMSDeliveriesRequest"></a>
## APIpageTencentSMSDeliveriesRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageTencentSMSDeliveriesReq** | [**PageTencentSMSDeliveriesReq**](PageTencentSMSDeliveriesReq.md) |  | |


