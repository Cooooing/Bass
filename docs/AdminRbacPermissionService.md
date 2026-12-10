# AdminRbacPermissionService

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**deletePermission**](#deletepermission) | **POST** /v1/user/rbac/permissions/delete | |
|[**pagePermissions**](#pagepermissions) | **POST** /v1/user/rbac/permissions/page | |
|[**upsertPermission**](#upsertpermission) | **POST** /v1/user/rbac/permissions | |

# **deletePermission**
> object deletePermission(deletePermissionReq)

删除自定义 UI 权限。

### Example

```typescript
import {
    AdminRbacPermissionService,
    Configuration,
    DeletePermissionReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new AdminRbacPermissionService(configuration);

let deletePermissionReq: DeletePermissionReq; //

const { status, data } = await apiInstance.deletePermission(
    deletePermissionReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **deletePermissionReq** | **DeletePermissionReq**|  | |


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

# **pagePermissions**
> PagePermissionsResp pagePermissions(pagePermissionsReq)

查询权限树。

### Example

```typescript
import {
    AdminRbacPermissionService,
    Configuration,
    PagePermissionsReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new AdminRbacPermissionService(configuration);

let pagePermissionsReq: PagePermissionsReq; //

const { status, data } = await apiInstance.pagePermissions(
    pagePermissionsReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pagePermissionsReq** | **PagePermissionsReq**|  | |


### Return type

**PagePermissionsResp**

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

# **upsertPermission**
> UpsertPermissionResp upsertPermission(upsertPermissionReq)

保存自定义 UI 权限与其 API 关联。

### Example

```typescript
import {
    AdminRbacPermissionService,
    Configuration,
    UpsertPermissionReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new AdminRbacPermissionService(configuration);

let upsertPermissionReq: UpsertPermissionReq; //

const { status, data } = await apiInstance.upsertPermission(
    upsertPermissionReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **upsertPermissionReq** | **UpsertPermissionReq**|  | |


### Return type

**UpsertPermissionResp**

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

