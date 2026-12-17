# NotificationTencentSMSDeliveryAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**pageTencentSMSDeliveries**](NotificationTencentSMSDeliveryAdminService.md#pagetencentsmsdeliveries) | **POST** /v1/admin/notification/deliveries/tencent-sms/page |  |



## pageTencentSMSDeliveries

> PageTencentSMSDeliveriesResp pageTencentSMSDeliveries(pageTencentSMSDeliveriesReq)



PageTencentSMSDeliveries returns a paginated SMS delivery list.

### Example

```ts
import {
  Configuration,
  NotificationTencentSMSDeliveryAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageTencentSMSDeliveriesRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationTencentSMSDeliveryAdminService();

  const body = {
    // PageTencentSMSDeliveriesReq
    pageTencentSMSDeliveriesReq: ...,
  } satisfies PageTencentSMSDeliveriesRequest;

  try {
    const data = await api.pageTencentSMSDeliveries(body);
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
| **pageTencentSMSDeliveriesReq** | [PageTencentSMSDeliveriesReq](PageTencentSMSDeliveriesReq.md) |  | |

### Return type

[**PageTencentSMSDeliveriesResp**](PageTencentSMSDeliveriesResp.md)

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

