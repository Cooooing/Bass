# AdminAuthService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getCurrentAvatar**](AdminAuthService.md#getcurrentavatar) | **GET** /v1/admin/auth/avatar |  |
| [**getPrincipal**](AdminAuthService.md#getprincipal) | **POST** /v1/admin/auth/principal |  |
| [**login**](AdminAuthService.md#login) | **POST** /v1/admin/auth/login |  |
| [**logout**](AdminAuthService.md#logout) | **POST** /v1/admin/auth/logout |  |
| [**refreshToken**](AdminAuthService.md#refreshtoken) | **POST** /v1/admin/auth/refresh-token |  |



## getCurrentAvatar

> GetCurrentAvatarResp getCurrentAvatar()



返回当前管理账号的默认头像。

### Example

```ts
import {
  Configuration,
  AdminAuthService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { GetCurrentAvatarRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new AdminAuthService();

  try {
    const data = await api.getCurrentAvatar();
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters

This endpoint does not need any parameter.

### Return type

[**GetCurrentAvatarResp**](GetCurrentAvatarResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## getPrincipal

> GetPrincipalResp getPrincipal(body)



获取当前操作人的角色和 UI 权限树。

### Example

```ts
import {
  Configuration,
  AdminAuthService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { GetPrincipalRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new AdminAuthService();

  const body = {
    // object
    body: Object,
  } satisfies GetPrincipalRequest;

  try {
    const data = await api.getPrincipal(body);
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

[**GetPrincipalResp**](GetPrincipalResp.md)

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


## login

> LoginResp login(loginReq)



使用管理端登录域验证账号并签发双 token。

### Example

```ts
import {
  Configuration,
  AdminAuthService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { LoginRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new AdminAuthService();

  const body = {
    // LoginReq
    loginReq: ...,
  } satisfies LoginRequest;

  try {
    const data = await api.login(body);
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
| **loginReq** | [LoginReq](LoginReq.md) |  | |

### Return type

[**LoginResp**](LoginResp.md)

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


## logout

> object logout(body)



退出当前管理端会话。

### Example

```ts
import {
  Configuration,
  AdminAuthService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { LogoutRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new AdminAuthService();

  const body = {
    // object
    body: Object,
  } satisfies LogoutRequest;

  try {
    const data = await api.logout(body);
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


## refreshToken

> RefreshTokenResp refreshToken(refreshTokenReq)



轮换管理端 refresh token。

### Example

```ts
import {
  Configuration,
  AdminAuthService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { RefreshTokenRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new AdminAuthService();

  const body = {
    // RefreshTokenReq
    refreshTokenReq: ...,
  } satisfies RefreshTokenRequest;

  try {
    const data = await api.refreshToken(body);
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
| **refreshTokenReq** | [RefreshTokenReq](RefreshTokenReq.md) |  | |

### Return type

[**RefreshTokenResp**](RefreshTokenResp.md)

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

