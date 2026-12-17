# NotificationEmailDeliveryAdminService

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**pageEmailDeliveries**](#pageemaildeliveries) | **POST** /v1/admin/notification/deliveries/email/page | |

# **pageEmailDeliveries**
> PageEmailDeliveriesResp pageEmailDeliveries(pageEmailDeliveriesReq)

PageEmailDeliveries returns a paginated email delivery list.

### Example

```typescript
import {
    NotificationEmailDeliveryAdminService,
    Configuration,
    PageEmailDeliveriesReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationEmailDeliveryAdminService(configuration);

let pageEmailDeliveriesReq: PageEmailDeliveriesReq; //

const { status, data } = await apiInstance.pageEmailDeliveries(
    pageEmailDeliveriesReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageEmailDeliveriesReq** | **PageEmailDeliveriesReq**|  | |


### Return type

**PageEmailDeliveriesResp**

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

