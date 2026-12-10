# AdminRbacRoleService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**deleteRole**](AdminRbacRoleService.md#deleterole) | **POST** /v1/user/rbac/roles/delete |  |
| [**pageRoles**](AdminRbacRoleService.md#pageroles) | **POST** /v1/user/rbac/roles/page |  |
| [**setRolePermissions**](AdminRbacRoleService.md#setrolepermissions) | **POST** /v1/user/rbac/roles/permissions |  |
| [**upsertRole**](AdminRbacRoleService.md#upsertrole) | **POST** /v1/user/rbac/roles |  |



## deleteRole

> object deleteRole(deleteRoleReq)



删除自定义角色。

### Example

```ts
import {
  Configuration,
  AdminRbacRoleService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { DeleteRoleRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new AdminRbacRoleService();

  const body = {
    // DeleteRoleReq
    deleteRoleReq: ...,
  } satisfies DeleteRoleRequest;

  try {
    const data = await api.deleteRole(body);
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
| **deleteRoleReq** | [DeleteRoleReq](DeleteRoleReq.md) |  | |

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


## pageRoles

> PageRolesResp pageRoles(pageRolesReq)



查询角色。

### Example

```ts
import {
  Configuration,
  AdminRbacRoleService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageRolesRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new AdminRbacRoleService();

  const body = {
    // PageRolesReq
    pageRolesReq: ...,
  } satisfies PageRolesRequest;

  try {
    const data = await api.pageRoles(body);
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
| **pageRolesReq** | [PageRolesReq](PageRolesReq.md) |  | |

### Return type

[**PageRolesResp**](PageRolesResp.md)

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


## setRolePermissions

> object setRolePermissions(setRolePermissionsReq)



替换角色的 UI 权限集合。

### Example

```ts
import {
  Configuration,
  AdminRbacRoleService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { SetRolePermissionsRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new AdminRbacRoleService();

  const body = {
    // SetRolePermissionsReq
    setRolePermissionsReq: ...,
  } satisfies SetRolePermissionsRequest;

  try {
    const data = await api.setRolePermissions(body);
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
| **setRolePermissionsReq** | [SetRolePermissionsReq](SetRolePermissionsReq.md) |  | |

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


## upsertRole

> UpsertRoleResp upsertRole(upsertRoleReq)



保存自定义角色。

### Example

```ts
import {
  Configuration,
  AdminRbacRoleService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { UpsertRoleRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new AdminRbacRoleService();

  const body = {
    // UpsertRoleReq
    upsertRoleReq: ...,
  } satisfies UpsertRoleRequest;

  try {
    const data = await api.upsertRole(body);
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
| **upsertRoleReq** | [UpsertRoleReq](UpsertRoleReq.md) |  | |

### Return type

[**UpsertRoleResp**](UpsertRoleResp.md)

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

