# AdminRbacAPIService

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**deleteAPIs**](#deleteapis) | **POST** /v1/user/rbac/apis/delete | |
|[**pageAPIs**](#pageapis) | **POST** /v1/user/rbac/apis/page | |

# **deleteAPIs**
> object deleteAPIs(deleteAPIsReq)

删除停用的 API 目录项。

### Example

```typescript
import {
    AdminRbacAPIService,
    Configuration,
    DeleteAPIsReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new AdminRbacAPIService(configuration);

let deleteAPIsReq: DeleteAPIsReq; //

const { status, data } = await apiInstance.deleteAPIs(
    deleteAPIsReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **deleteAPIsReq** | **DeleteAPIsReq**|  | |


### Return type

**object**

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

# **pageAPIs**
> PageAPIsResp pageAPIs(pageAPIsReq)

查询 BFF 注册的 API 目录。

### Example

```typescript
import {
    AdminRbacAPIService,
    Configuration,
    PageAPIsReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new AdminRbacAPIService(configuration);

let pageAPIsReq: PageAPIsReq; //

const { status, data } = await apiInstance.pageAPIs(
    pageAPIsReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageAPIsReq** | **PageAPIsReq**|  | |


### Return type

**PageAPIsResp**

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

