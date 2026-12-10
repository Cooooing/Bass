# AdminRbacAPIService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**deleteAPIs**](AdminRbacAPIService.md#deleteapis) | **POST** /v1/user/rbac/apis/delete |  |
| [**pageAPIs**](AdminRbacAPIService.md#pageapis) | **POST** /v1/user/rbac/apis/page |  |



## deleteAPIs

> object deleteAPIs(deleteAPIsReq)



删除停用的 API 目录项。

### Example

```ts
import {
  Configuration,
  AdminRbacAPIService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { DeleteAPIsRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new AdminRbacAPIService();

  const body = {
    // DeleteAPIsReq
    deleteAPIsReq: ...,
  } satisfies DeleteAPIsRequest;

  try {
    const data = await api.deleteAPIs(body);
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
| **deleteAPIsReq** | [DeleteAPIsReq](DeleteAPIsReq.md) |  | |

### Return type

**object**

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


## pageAPIs

> PageAPIsResp pageAPIs(pageAPIsReq)



查询 BFF 注册的 API 目录。

### Example

```ts
import {
  Configuration,
  AdminRbacAPIService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageAPIsRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new AdminRbacAPIService();

  const body = {
    // PageAPIsReq
    pageAPIsReq: ...,
  } satisfies PageAPIsRequest;

  try {
    const data = await api.pageAPIs(body);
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
| **pageAPIsReq** | [PageAPIsReq](PageAPIsReq.md) |  | |

### Return type

[**PageAPIsResp**](PageAPIsResp.md)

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

