# NotificationStationDeliveryAdminService

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**pageStationDeliveries**](#pagestationdeliveries) | **POST** /v1/admin/notification/deliveries/station/page | |

# **pageStationDeliveries**
> PageStationDeliveriesResp pageStationDeliveries(pageStationDeliveriesReq)

PageStationDeliveries returns a paginated station delivery list.

### Example

```typescript
import {
    NotificationStationDeliveryAdminService,
    Configuration,
    PageStationDeliveriesReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationStationDeliveryAdminService(configuration);

let pageStationDeliveriesReq: PageStationDeliveriesReq; //

const { status, data } = await apiInstance.pageStationDeliveries(
    pageStationDeliveriesReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageStationDeliveriesReq** | **PageStationDeliveriesReq**|  | |


### Return type

**PageStationDeliveriesResp**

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

