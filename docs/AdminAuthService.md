# AdminAuthService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getCurrentAvatar**](AdminAuthService.md#getCurrentAvatar) | **GET** /v1/admin/auth/avatar |  |
| [**getCurrentAvatarWithHttpInfo**](AdminAuthService.md#getCurrentAvatarWithHttpInfo) | **GET** /v1/admin/auth/avatar |  |
| [**getPrincipal**](AdminAuthService.md#getPrincipal) | **POST** /v1/admin/auth/principal |  |
| [**getPrincipalWithHttpInfo**](AdminAuthService.md#getPrincipalWithHttpInfo) | **POST** /v1/admin/auth/principal |  |
| [**login**](AdminAuthService.md#login) | **POST** /v1/admin/auth/login |  |
| [**loginWithHttpInfo**](AdminAuthService.md#loginWithHttpInfo) | **POST** /v1/admin/auth/login |  |
| [**logout**](AdminAuthService.md#logout) | **POST** /v1/admin/auth/logout |  |
| [**logoutWithHttpInfo**](AdminAuthService.md#logoutWithHttpInfo) | **POST** /v1/admin/auth/logout |  |
| [**refreshToken**](AdminAuthService.md#refreshToken) | **POST** /v1/admin/auth/refresh-token |  |
| [**refreshTokenWithHttpInfo**](AdminAuthService.md#refreshTokenWithHttpInfo) | **POST** /v1/admin/auth/refresh-token |  |



## getCurrentAvatar

> GetCurrentAvatarResp getCurrentAvatar()



返回当前管理账号的默认头像。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminAuthService;
import com.bass.bbs.api.AdminAuthService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminAuthService apiInstance = new AdminAuthService(defaultClient);
        try {
            GetCurrentAvatarResp result = apiInstance.getCurrentAvatar();
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminAuthService#getCurrentAvatar");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters

This endpoint does not need any parameter.

### Return type

[**GetCurrentAvatarResp**](GetCurrentAvatarResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## getCurrentAvatarWithHttpInfo

> ApiResponse<GetCurrentAvatarResp> getCurrentAvatarWithHttpInfo()



返回当前管理账号的默认头像。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminAuthService;
import com.bass.bbs.api.AdminAuthService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminAuthService apiInstance = new AdminAuthService(defaultClient);
        try {
            ApiResponse<GetCurrentAvatarResp> response = apiInstance.getCurrentAvatarWithHttpInfo();
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminAuthService#getCurrentAvatar");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters

This endpoint does not need any parameter.

### Return type

ApiResponse<[**GetCurrentAvatarResp**](GetCurrentAvatarResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


## getPrincipal

> GetPrincipalResp getPrincipal(getPrincipalRequest)



获取当前操作人的角色和 UI 权限树。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminAuthService;
import com.bass.bbs.api.AdminAuthService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminAuthService apiInstance = new AdminAuthService(defaultClient);
        Object body = null; // Object | 
        try {
            APIgetPrincipalRequest request = APIgetPrincipalRequest.newBuilder()
                .body(body)
                .build();
            GetPrincipalResp result = apiInstance.getPrincipal(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminAuthService#getPrincipal");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| getPrincipalRequest | [**APIgetPrincipalRequest**](AdminAuthService.md#APIgetPrincipalRequest)|-|-|

### Return type

[**GetPrincipalResp**](GetPrincipalResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## getPrincipalWithHttpInfo

> ApiResponse<GetPrincipalResp> getPrincipalWithHttpInfo(getPrincipalRequest)



获取当前操作人的角色和 UI 权限树。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminAuthService;
import com.bass.bbs.api.AdminAuthService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminAuthService apiInstance = new AdminAuthService(defaultClient);
        Object body = null; // Object | 
        try {
            APIgetPrincipalRequest request = APIgetPrincipalRequest.newBuilder()
                .body(body)
                .build();
            ApiResponse<GetPrincipalResp> response = apiInstance.getPrincipalWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminAuthService#getPrincipal");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| getPrincipalRequest | [**APIgetPrincipalRequest**](AdminAuthService.md#APIgetPrincipalRequest)|-|-|

### Return type

ApiResponse<[**GetPrincipalResp**](GetPrincipalResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIgetPrincipalRequest"></a>
## APIgetPrincipalRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **body** | **Object** |  | |



## login

> LoginResp login(loginRequest)



使用管理端登录域验证账号并签发双 token。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminAuthService;
import com.bass.bbs.api.AdminAuthService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminAuthService apiInstance = new AdminAuthService(defaultClient);
        LoginReq loginReq = new LoginReq(); // LoginReq | 
        try {
            APIloginRequest request = APIloginRequest.newBuilder()
                .loginReq(loginReq)
                .build();
            LoginResp result = apiInstance.login(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminAuthService#login");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| loginRequest | [**APIloginRequest**](AdminAuthService.md#APIloginRequest)|-|-|

### Return type

[**LoginResp**](LoginResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## loginWithHttpInfo

> ApiResponse<LoginResp> loginWithHttpInfo(loginRequest)



使用管理端登录域验证账号并签发双 token。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminAuthService;
import com.bass.bbs.api.AdminAuthService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminAuthService apiInstance = new AdminAuthService(defaultClient);
        LoginReq loginReq = new LoginReq(); // LoginReq | 
        try {
            APIloginRequest request = APIloginRequest.newBuilder()
                .loginReq(loginReq)
                .build();
            ApiResponse<LoginResp> response = apiInstance.loginWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminAuthService#login");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| loginRequest | [**APIloginRequest**](AdminAuthService.md#APIloginRequest)|-|-|

### Return type

ApiResponse<[**LoginResp**](LoginResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIloginRequest"></a>
## APIloginRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **loginReq** | [**LoginReq**](LoginReq.md) |  | |



## logout

> Object logout(logoutRequest)



退出当前管理端会话。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminAuthService;
import com.bass.bbs.api.AdminAuthService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminAuthService apiInstance = new AdminAuthService(defaultClient);
        Object body = null; // Object | 
        try {
            APIlogoutRequest request = APIlogoutRequest.newBuilder()
                .body(body)
                .build();
            Object result = apiInstance.logout(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminAuthService#logout");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| logoutRequest | [**APIlogoutRequest**](AdminAuthService.md#APIlogoutRequest)|-|-|

### Return type

**Object**


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## logoutWithHttpInfo

> ApiResponse<Object> logoutWithHttpInfo(logoutRequest)



退出当前管理端会话。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminAuthService;
import com.bass.bbs.api.AdminAuthService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminAuthService apiInstance = new AdminAuthService(defaultClient);
        Object body = null; // Object | 
        try {
            APIlogoutRequest request = APIlogoutRequest.newBuilder()
                .body(body)
                .build();
            ApiResponse<Object> response = apiInstance.logoutWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminAuthService#logout");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| logoutRequest | [**APIlogoutRequest**](AdminAuthService.md#APIlogoutRequest)|-|-|

### Return type

ApiResponse<**Object**>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIlogoutRequest"></a>
## APIlogoutRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **body** | **Object** |  | |



## refreshToken

> RefreshTokenResp refreshToken(refreshTokenRequest)



轮换管理端 refresh token。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminAuthService;
import com.bass.bbs.api.AdminAuthService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminAuthService apiInstance = new AdminAuthService(defaultClient);
        RefreshTokenReq refreshTokenReq = new RefreshTokenReq(); // RefreshTokenReq | 
        try {
            APIrefreshTokenRequest request = APIrefreshTokenRequest.newBuilder()
                .refreshTokenReq(refreshTokenReq)
                .build();
            RefreshTokenResp result = apiInstance.refreshToken(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminAuthService#refreshToken");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| refreshTokenRequest | [**APIrefreshTokenRequest**](AdminAuthService.md#APIrefreshTokenRequest)|-|-|

### Return type

[**RefreshTokenResp**](RefreshTokenResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## refreshTokenWithHttpInfo

> ApiResponse<RefreshTokenResp> refreshTokenWithHttpInfo(refreshTokenRequest)



轮换管理端 refresh token。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.AdminAuthService;
import com.bass.bbs.api.AdminAuthService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        AdminAuthService apiInstance = new AdminAuthService(defaultClient);
        RefreshTokenReq refreshTokenReq = new RefreshTokenReq(); // RefreshTokenReq | 
        try {
            APIrefreshTokenRequest request = APIrefreshTokenRequest.newBuilder()
                .refreshTokenReq(refreshTokenReq)
                .build();
            ApiResponse<RefreshTokenResp> response = apiInstance.refreshTokenWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling AdminAuthService#refreshToken");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| refreshTokenRequest | [**APIrefreshTokenRequest**](AdminAuthService.md#APIrefreshTokenRequest)|-|-|

### Return type

ApiResponse<[**RefreshTokenResp**](RefreshTokenResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIrefreshTokenRequest"></a>
## APIrefreshTokenRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **refreshTokenReq** | [**RefreshTokenReq**](RefreshTokenReq.md) |  | |


