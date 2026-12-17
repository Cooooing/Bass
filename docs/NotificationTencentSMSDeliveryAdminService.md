# NotificationTencentSMSDeliveryAdminService

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**pageTencentSMSDeliveries**](#pagetencentsmsdeliveries) | **POST** /v1/admin/notification/deliveries/tencent-sms/page | |

# **pageTencentSMSDeliveries**
> PageTencentSMSDeliveriesResp pageTencentSMSDeliveries(pageTencentSMSDeliveriesReq)

PageTencentSMSDeliveries returns a paginated SMS delivery list.

### Example

```typescript
import {
    NotificationTencentSMSDeliveryAdminService,
    Configuration,
    PageTencentSMSDeliveriesReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationTencentSMSDeliveryAdminService(configuration);

let pageTencentSMSDeliveriesReq: PageTencentSMSDeliveriesReq; //

const { status, data } = await apiInstance.pageTencentSMSDeliveries(
    pageTencentSMSDeliveriesReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageTencentSMSDeliveriesReq** | **PageTencentSMSDeliveriesReq**|  | |


### Return type

**PageTencentSMSDeliveriesResp**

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

