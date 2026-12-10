# AdminRbacPermissionService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**deletePermission**](AdminRbacPermissionService.md#deletepermission) | **POST** /v1/user/rbac/permissions/delete |  |
| [**pagePermissions**](AdminRbacPermissionService.md#pagepermissions) | **POST** /v1/user/rbac/permissions/page |  |
| [**upsertPermission**](AdminRbacPermissionService.md#upsertpermission) | **POST** /v1/user/rbac/permissions |  |



## deletePermission

> object deletePermission(deletePermissionReq)



删除自定义 UI 权限。

### Example

```ts
import {
  Configuration,
  AdminRbacPermissionService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { DeletePermissionRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new AdminRbacPermissionService();

  const body = {
    // DeletePermissionReq
    deletePermissionReq: ...,
  } satisfies DeletePermissionRequest;

  try {
    const data = await api.deletePermission(body);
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
| **deletePermissionReq** | [DeletePermissionReq](DeletePermissionReq.md) |  | |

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


## pagePermissions

> PagePermissionsResp pagePermissions(pagePermissionsReq)



查询权限树。

### Example

```ts
import {
  Configuration,
  AdminRbacPermissionService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PagePermissionsRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new AdminRbacPermissionService();

  const body = {
    // PagePermissionsReq
    pagePermissionsReq: ...,
  } satisfies PagePermissionsRequest;

  try {
    const data = await api.pagePermissions(body);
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
| **pagePermissionsReq** | [PagePermissionsReq](PagePermissionsReq.md) |  | |

### Return type

[**PagePermissionsResp**](PagePermissionsResp.md)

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


## upsertPermission

> UpsertPermissionResp upsertPermission(upsertPermissionReq)



保存自定义 UI 权限与其 API 关联。

### Example

```ts
import {
  Configuration,
  AdminRbacPermissionService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { UpsertPermissionRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new AdminRbacPermissionService();

  const body = {
    // UpsertPermissionReq
    upsertPermissionReq: ...,
  } satisfies UpsertPermissionRequest;

  try {
    const data = await api.upsertPermission(body);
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
| **upsertPermissionReq** | [UpsertPermissionReq](UpsertPermissionReq.md) |  | |

### Return type

[**UpsertPermissionResp**](UpsertPermissionResp.md)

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

