# NotificationLarkWebhookDeliveryAdminService

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**pageLarkWebhookDeliveries**](#pagelarkwebhookdeliveries) | **POST** /v1/admin/notification/deliveries/lark-webhook/page | |

# **pageLarkWebhookDeliveries**
> PageLarkWebhookDeliveriesResp pageLarkWebhookDeliveries(pageLarkWebhookDeliveriesReq)

PageLarkWebhookDeliveries returns a paginated Lark delivery list.

### Example

```typescript
import {
    NotificationLarkWebhookDeliveryAdminService,
    Configuration,
    PageLarkWebhookDeliveriesReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationLarkWebhookDeliveryAdminService(configuration);

let pageLarkWebhookDeliveriesReq: PageLarkWebhookDeliveriesReq; //

const { status, data } = await apiInstance.pageLarkWebhookDeliveries(
    pageLarkWebhookDeliveriesReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageLarkWebhookDeliveriesReq** | **PageLarkWebhookDeliveriesReq**|  | |


### Return type

**PageLarkWebhookDeliveriesResp**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

