# SystemConfigurationService

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**getBusinessConfiguration**](#getbusinessconfiguration) | **POST** /v1/admin/system/configuration | |

# **getBusinessConfiguration**
> GetBusinessConfigurationResp getBusinessConfiguration(body)

获取当前生效的管理端业务配置。

### Example

```typescript
import {
    SystemConfigurationService,
    Configuration
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new SystemConfigurationService(configuration);

let body: object; //

const { status, data } = await apiInstance.getBusinessConfiguration(
    body
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **body** | **object**|  | |


### Return type

**GetBusinessConfigurationResp**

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

