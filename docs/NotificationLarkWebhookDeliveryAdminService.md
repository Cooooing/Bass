# NotificationLarkWebhookDeliveryAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**pageLarkWebhookDeliveries**](NotificationLarkWebhookDeliveryAdminService.md#pagelarkwebhookdeliveries) | **POST** /v1/admin/notification/deliveries/lark-webhook/page |  |



## pageLarkWebhookDeliveries

> PageLarkWebhookDeliveriesResp pageLarkWebhookDeliveries(pageLarkWebhookDeliveriesReq)



PageLarkWebhookDeliveries returns a paginated Lark delivery list.

### Example

```ts
import {
  Configuration,
  NotificationLarkWebhookDeliveryAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageLarkWebhookDeliveriesRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationLarkWebhookDeliveryAdminService();

  const body = {
    // PageLarkWebhookDeliveriesReq
    pageLarkWebhookDeliveriesReq: ...,
  } satisfies PageLarkWebhookDeliveriesRequest;

  try {
    const data = await api.pageLarkWebhookDeliveries(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **pageLarkWebhookDeliveriesReq** | [PageLarkWebhookDeliveriesReq](PageLarkWebhookDeliveriesReq.md) |  | |

### Return type

[**PageLarkWebhookDeliveriesResp**](PageLarkWebhookDeliveriesResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)

