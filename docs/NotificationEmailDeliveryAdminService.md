# NotificationEmailDeliveryAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**pageEmailDeliveries**](NotificationEmailDeliveryAdminService.md#pageemaildeliveries) | **POST** /v1/admin/notification/deliveries/email/page |  |



## pageEmailDeliveries

> PageEmailDeliveriesResp pageEmailDeliveries(pageEmailDeliveriesReq)



PageEmailDeliveries returns a paginated email delivery list.

### Example

```ts
import {
  Configuration,
  NotificationEmailDeliveryAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageEmailDeliveriesRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationEmailDeliveryAdminService();

  const body = {
    // PageEmailDeliveriesReq
    pageEmailDeliveriesReq: ...,
  } satisfies PageEmailDeliveriesRequest;

  try {
    const data = await api.pageEmailDeliveries(body);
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
| **pageEmailDeliveriesReq** | [PageEmailDeliveriesReq](PageEmailDeliveriesReq.md) |  | |

### Return type

[**PageEmailDeliveriesResp**](PageEmailDeliveriesResp.md)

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

