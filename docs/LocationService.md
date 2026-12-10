# LocationService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getCurrentLocation**](LocationService.md#getcurrentlocation) | **POST** /v1/platform/location/get-current |  |



## getCurrentLocation

> GetCurrentLocationResp getCurrentLocation(body)



按当前请求来源 IP 获取地理数据。

### Example

```ts
import {
  Configuration,
  LocationService,
} from '@bass/bff_bbs-sdk-fetch';
import type { GetCurrentLocationRequest } from '@bass/bff_bbs-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs-sdk-fetch SDK...");
  const api = new LocationService();

  const body = {
    // object
    body: Object,
  } satisfies GetCurrentLocationRequest;

  try {
    const data = await api.getCurrentLocation(body);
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
| **body** | `object` |  | |

### Return type

[**GetCurrentLocationResp**](GetCurrentLocationResp.md)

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

