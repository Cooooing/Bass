# LocationService

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**getCurrentLocation**](#getcurrentlocation) | **POST** /v1/platform/location/get-current | |

# **getCurrentLocation**
> GetCurrentLocationResp getCurrentLocation(body)

按当前请求来源 IP 获取地理数据。

### Example

```typescript
import {
    LocationService,
    Configuration
} from '@bass/bff_bbs-sdk-axios';

const configuration = new Configuration();
const apiInstance = new LocationService(configuration);

let body: object; //

const { status, data } = await apiInstance.getCurrentLocation(
    body
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **body** | **object**|  | |


### Return type

**GetCurrentLocationResp**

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

