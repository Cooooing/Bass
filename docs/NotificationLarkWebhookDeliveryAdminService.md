# NotificationLarkWebhookDeliveryAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**pageLarkWebhookDeliveries**](NotificationLarkWebhookDeliveryAdminService.md#pageLarkWebhookDeliveries) | **POST** /v1/admin/notification/deliveries/lark-webhook/page |  |
| [**pageLarkWebhookDeliveriesWithHttpInfo**](NotificationLarkWebhookDeliveryAdminService.md#pageLarkWebhookDeliveriesWithHttpInfo) | **POST** /v1/admin/notification/deliveries/lark-webhook/page |  |



## pageLarkWebhookDeliveries

> PageLarkWebhookDeliveriesResp pageLarkWebhookDeliveries(pageLarkWebhookDeliveriesRequest)



PageLarkWebhookDeliveries returns a paginated Lark delivery list.

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationLarkWebhookDeliveryAdminService;
import com.bass.bbs.api.NotificationLarkWebhookDeliveryAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationLarkWebhookDeliveryAdminService apiInstance = new NotificationLarkWebhookDeliveryAdminService(defaultClient);
        PageLarkWebhookDeliveriesReq pageLarkWebhookDeliveriesReq = new PageLarkWebhookDeliveriesReq(); // PageLarkWebhookDeliveriesReq | 
        try {
            APIpageLarkWebhookDeliveriesRequest request = APIpageLarkWebhookDeliveriesRequest.newBuilder()
                .pageLarkWebhookDeliveriesReq(pageLarkWebhookDeliveriesReq)
                .build();
            PageLarkWebhookDeliveriesResp result = apiInstance.pageLarkWebhookDeliveries(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationLarkWebhookDeliveryAdminService#pageLarkWebhookDeliveries");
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
| pageLarkWebhookDeliveriesRequest | [**APIpageLarkWebhookDeliveriesRequest**](NotificationLarkWebhookDeliveryAdminService.md#APIpageLarkWebhookDeliveriesRequest)|-|-|

### Return type

[**PageLarkWebhookDeliveriesResp**](PageLarkWebhookDeliveriesResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageLarkWebhookDeliveriesWithHttpInfo

> ApiResponse<PageLarkWebhookDeliveriesResp> pageLarkWebhookDeliveriesWithHttpInfo(pageLarkWebhookDeliveriesRequest)



PageLarkWebhookDeliveries returns a paginated Lark delivery list.

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationLarkWebhookDeliveryAdminService;
import com.bass.bbs.api.NotificationLarkWebhookDeliveryAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationLarkWebhookDeliveryAdminService apiInstance = new NotificationLarkWebhookDeliveryAdminService(defaultClient);
        PageLarkWebhookDeliveriesReq pageLarkWebhookDeliveriesReq = new PageLarkWebhookDeliveriesReq(); // PageLarkWebhookDeliveriesReq | 
        try {
            APIpageLarkWebhookDeliveriesRequest request = APIpageLarkWebhookDeliveriesRequest.newBuilder()
                .pageLarkWebhookDeliveriesReq(pageLarkWebhookDeliveriesReq)
                .build();
            ApiResponse<PageLarkWebhookDeliveriesResp> response = apiInstance.pageLarkWebhookDeliveriesWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationLarkWebhookDeliveryAdminService#pageLarkWebhookDeliveries");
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
| pageLarkWebhookDeliveriesRequest | [**APIpageLarkWebhookDeliveriesRequest**](NotificationLarkWebhookDeliveryAdminService.md#APIpageLarkWebhookDeliveriesRequest)|-|-|

### Return type

ApiResponse<[**PageLarkWebhookDeliveriesResp**](PageLarkWebhookDeliveriesResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageLarkWebhookDeliveriesRequest"></a>
## APIpageLarkWebhookDeliveriesRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageLarkWebhookDeliveriesReq** | [**PageLarkWebhookDeliveriesReq**](PageLarkWebhookDeliveriesReq.md) |  | |


