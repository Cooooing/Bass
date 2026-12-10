# SystemConfigurationService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getBusinessConfiguration**](SystemConfigurationService.md#getbusinessconfiguration) | **POST** /v1/system/configuration |  |



## getBusinessConfiguration

> GetBusinessConfigurationResp getBusinessConfiguration(body)



读取当前生效的业务配置。

### Example

```ts
import {
  Configuration,
  SystemConfigurationService,
} from '@bass/bff_bbs-sdk-fetch';
import type { GetBusinessConfigurationRequest } from '@bass/bff_bbs-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs-sdk-fetch SDK...");
  const api = new SystemConfigurationService();

  const body = {
    // object
    body: Object,
  } satisfies GetBusinessConfigurationRequest;

  try {
    const data = await api.getBusinessConfiguration(body);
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

[**GetBusinessConfigurationResp**](GetBusinessConfigurationResp.md)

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

