# NotificationStationDeliveryAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**pageStationDeliveries**](NotificationStationDeliveryAdminService.md#pagestationdeliveries) | **POST** /v1/admin/notification/deliveries/station/page |  |



## pageStationDeliveries

> PageStationDeliveriesResp pageStationDeliveries(pageStationDeliveriesReq)



PageStationDeliveries returns a paginated station delivery list.

### Example

```ts
import {
  Configuration,
  NotificationStationDeliveryAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageStationDeliveriesRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationStationDeliveryAdminService();

  const body = {
    // PageStationDeliveriesReq
    pageStationDeliveriesReq: ...,
  } satisfies PageStationDeliveriesRequest;

  try {
    const data = await api.pageStationDeliveries(body);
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
| **pageStationDeliveriesReq** | [PageStationDeliveriesReq](PageStationDeliveriesReq.md) |  | |

### Return type

[**PageStationDeliveriesResp**](PageStationDeliveriesResp.md)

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

