# AdminRbacRoleService

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**deleteRole**](#deleterole) | **POST** /v1/user/rbac/roles/delete | |
|[**pageRoles**](#pageroles) | **POST** /v1/user/rbac/roles/page | |
|[**setRolePermissions**](#setrolepermissions) | **POST** /v1/user/rbac/roles/permissions | |
|[**upsertRole**](#upsertrole) | **POST** /v1/user/rbac/roles | |

# **deleteRole**
> object deleteRole(deleteRoleReq)

删除自定义角色。

### Example

```typescript
import {
    AdminRbacRoleService,
    Configuration,
    DeleteRoleReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new AdminRbacRoleService(configuration);

let deleteRoleReq: DeleteRoleReq; //

const { status, data } = await apiInstance.deleteRole(
    deleteRoleReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **deleteRoleReq** | **DeleteRoleReq**|  | |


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

# **pageRoles**
> PageRolesResp pageRoles(pageRolesReq)

查询角色。

### Example

```typescript
import {
    AdminRbacRoleService,
    Configuration,
    PageRolesReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new AdminRbacRoleService(configuration);

let pageRolesReq: PageRolesReq; //

const { status, data } = await apiInstance.pageRoles(
    pageRolesReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageRolesReq** | **PageRolesReq**|  | |


### Return type

**PageRolesResp**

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

# **setRolePermissions**
> object setRolePermissions(setRolePermissionsReq)

替换角色的 UI 权限集合。

### Example

```typescript
import {
    AdminRbacRoleService,
    Configuration,
    SetRolePermissionsReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new AdminRbacRoleService(configuration);

let setRolePermissionsReq: SetRolePermissionsReq; //

const { status, data } = await apiInstance.setRolePermissions(
    setRolePermissionsReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **setRolePermissionsReq** | **SetRolePermissionsReq**|  | |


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

# **upsertRole**
> UpsertRoleResp upsertRole(upsertRoleReq)

保存自定义角色。

### Example

```typescript
import {
    AdminRbacRoleService,
    Configuration,
    UpsertRoleReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new AdminRbacRoleService(configuration);

let upsertRoleReq: UpsertRoleReq; //

const { status, data } = await apiInstance.upsertRole(
    upsertRoleReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **upsertRoleReq** | **UpsertRoleReq**|  | |


### Return type

**UpsertRoleResp**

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

