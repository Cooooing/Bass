# AdminRbacAccountService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**pageAccountRoles**](AdminRbacAccountService.md#pageaccountroles) | **POST** /v1/user/rbac/accounts/roles/page |  |
| [**pageAccounts**](AdminRbacAccountService.md#pageaccounts) | **POST** /v1/user/rbac/accounts/page |  |
| [**setAccountRoles**](AdminRbacAccountService.md#setaccountroles) | **POST** /v1/user/rbac/accounts/roles |  |



## pageAccountRoles

> PageAccountRolesResp pageAccountRoles(pageAccountRolesReq)



查询账号当前拥有的后台角色。

### Example

```ts
import {
  Configuration,
  AdminRbacAccountService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageAccountRolesRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new AdminRbacAccountService();

  const body = {
    // PageAccountRolesReq
    pageAccountRolesReq: ...,
  } satisfies PageAccountRolesRequest;

  try {
    const data = await api.pageAccountRoles(body);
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
| **pageAccountRolesReq** | [PageAccountRolesReq](PageAccountRolesReq.md) |  | |

### Return type

[**PageAccountRolesResp**](PageAccountRolesResp.md)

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


## pageAccounts

> PageAccountsResp pageAccounts(pageAccountsReq)



分页查询可授予后台角色的账号目录。

### Example

```ts
import {
  Configuration,
  AdminRbacAccountService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageAccountsRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new AdminRbacAccountService();

  const body = {
    // PageAccountsReq
    pageAccountsReq: ...,
  } satisfies PageAccountsRequest;

  try {
    const data = await api.pageAccounts(body);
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
| **pageAccountsReq** | [PageAccountsReq](PageAccountsReq.md) |  | |

### Return type

[**PageAccountsResp**](PageAccountsResp.md)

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


## setAccountRoles

> object setAccountRoles(setAccountRolesReq)



替换账号在指定登录域内拥有的角色授权。

### Example

```ts
import {
  Configuration,
  AdminRbacAccountService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { SetAccountRolesRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new AdminRbacAccountService();

  const body = {
    // SetAccountRolesReq
    setAccountRolesReq: ...,
  } satisfies SetAccountRolesRequest;

  try {
    const data = await api.setAccountRoles(body);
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
| **setAccountRolesReq** | [SetAccountRolesReq](SetAccountRolesReq.md) |  | |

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

