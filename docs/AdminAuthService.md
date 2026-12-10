# AdminAuthService

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**getCurrentAvatar**](#getcurrentavatar) | **GET** /v1/admin/auth/avatar | |
|[**getPrincipal**](#getprincipal) | **POST** /v1/admin/auth/principal | |
|[**login**](#login) | **POST** /v1/admin/auth/login | |
|[**logout**](#logout) | **POST** /v1/admin/auth/logout | |
|[**refreshToken**](#refreshtoken) | **POST** /v1/admin/auth/refresh-token | |

# **getCurrentAvatar**
> GetCurrentAvatarResp getCurrentAvatar()

返回当前管理账号的默认头像。

### Example

```typescript
import {
    AdminAuthService,
    Configuration
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new AdminAuthService(configuration);

const { status, data } = await apiInstance.getCurrentAvatar();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**GetCurrentAvatarResp**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getPrincipal**
> GetPrincipalResp getPrincipal(body)

获取当前操作人的角色和 UI 权限树。

### Example

```typescript
import {
    AdminAuthService,
    Configuration
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new AdminAuthService(configuration);

let body: object; //

const { status, data } = await apiInstance.getPrincipal(
    body
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **body** | **object**|  | |


### Return type

**GetPrincipalResp**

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

# **login**
> LoginResp login(loginReq)

使用管理端登录域验证账号并签发双 token。

### Example

```typescript
import {
    AdminAuthService,
    Configuration,
    LoginReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new AdminAuthService(configuration);

let loginReq: LoginReq; //

const { status, data } = await apiInstance.login(
    loginReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **loginReq** | **LoginReq**|  | |


### Return type

**LoginResp**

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

# **logout**
> object logout(body)

退出当前管理端会话。

### Example

```typescript
import {
    AdminAuthService,
    Configuration
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new AdminAuthService(configuration);

let body: object; //

const { status, data } = await apiInstance.logout(
    body
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **body** | **object**|  | |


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

# **refreshToken**
> RefreshTokenResp refreshToken(refreshTokenReq)

轮换管理端 refresh token。

### Example

```typescript
import {
    AdminAuthService,
    Configuration,
    RefreshTokenReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new AdminAuthService(configuration);

let refreshTokenReq: RefreshTokenReq; //

const { status, data } = await apiInstance.refreshToken(
    refreshTokenReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **refreshTokenReq** | **RefreshTokenReq**|  | |


### Return type

**RefreshTokenResp**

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

