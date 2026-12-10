# AdminRbacAccountService

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**pageAccountRoles**](#pageaccountroles) | **POST** /v1/user/rbac/accounts/roles/page | |
|[**pageAccounts**](#pageaccounts) | **POST** /v1/user/rbac/accounts/page | |
|[**setAccountRoles**](#setaccountroles) | **POST** /v1/user/rbac/accounts/roles | |

# **pageAccountRoles**
> PageAccountRolesResp pageAccountRoles(pageAccountRolesReq)

查询账号当前拥有的后台角色。

### Example

```typescript
import {
    AdminRbacAccountService,
    Configuration,
    PageAccountRolesReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new AdminRbacAccountService(configuration);

let pageAccountRolesReq: PageAccountRolesReq; //

const { status, data } = await apiInstance.pageAccountRoles(
    pageAccountRolesReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageAccountRolesReq** | **PageAccountRolesReq**|  | |


### Return type

**PageAccountRolesResp**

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

# **pageAccounts**
> PageAccountsResp pageAccounts(pageAccountsReq)

分页查询可授予后台角色的账号目录。

### Example

```typescript
import {
    AdminRbacAccountService,
    Configuration,
    PageAccountsReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new AdminRbacAccountService(configuration);

let pageAccountsReq: PageAccountsReq; //

const { status, data } = await apiInstance.pageAccounts(
    pageAccountsReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageAccountsReq** | **PageAccountsReq**|  | |


### Return type

**PageAccountsResp**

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

# **setAccountRoles**
> object setAccountRoles(setAccountRolesReq)

替换账号在指定登录域内拥有的角色授权。

### Example

```typescript
import {
    AdminRbacAccountService,
    Configuration,
    SetAccountRolesReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new AdminRbacAccountService(configuration);

let setAccountRolesReq: SetAccountRolesReq; //

const { status, data } = await apiInstance.setAccountRoles(
    setAccountRolesReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **setAccountRolesReq** | **SetAccountRolesReq**|  | |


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

