# \AdminAuthService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**get_current_avatar**](AdminAuthService.md#get_current_avatar) | **GET** /v1/admin/auth/avatar | 
[**get_principal**](AdminAuthService.md#get_principal) | **POST** /v1/admin/auth/principal | 
[**login**](AdminAuthService.md#login) | **POST** /v1/admin/auth/login | 
[**logout**](AdminAuthService.md#logout) | **POST** /v1/admin/auth/logout | 
[**refresh_token**](AdminAuthService.md#refresh_token) | **POST** /v1/admin/auth/refresh-token | 



## get_current_avatar

> models::GetCurrentAvatarResp get_current_avatar()


返回当前管理账号的默认头像。

### Parameters

This endpoint does not need any parameter.

### Return type

[**models::GetCurrentAvatarResp**](GetCurrentAvatar_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## get_principal

> models::GetPrincipalResp get_principal(body)


获取当前操作人的角色和 UI 权限树。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**body** | **serde_json::Value** |  | [required] |

### Return type

[**models::GetPrincipalResp**](GetPrincipal_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## login

> models::LoginResp login(login_req)


使用管理端登录域验证账号并签发双 token。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**login_req** | [**LoginReq**](LoginReq.md) |  | [required] |

### Return type

[**models::LoginResp**](Login_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## logout

> serde_json::Value logout(body)


退出当前管理端会话。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**body** | **serde_json::Value** |  | [required] |

### Return type

[**serde_json::Value**](serde_json::Value.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## refresh_token

> models::RefreshTokenResp refresh_token(refresh_token_req)


轮换管理端 refresh token。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**refresh_token_req** | [**RefreshTokenReq**](RefreshTokenReq.md) |  | [required] |

### Return type

[**models::RefreshTokenResp**](RefreshToken_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

