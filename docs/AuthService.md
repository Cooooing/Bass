# \AuthService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**cancel_account**](AuthService.md#cancel_account) | **POST** /v1/user/auth/cancel-account | 
[**check_registration_availability**](AuthService.md#check_registration_availability) | **GET** /v1/user/auth/register-availability | 
[**complete_password_reset**](AuthService.md#complete_password_reset) | **POST** /v1/user/auth/password-reset/complete | 
[**login**](AuthService.md#login) | **POST** /v1/user/auth/login | 
[**logout**](AuthService.md#logout) | **POST** /v1/user/auth/logout | 
[**refresh_token**](AuthService.md#refresh_token) | **POST** /v1/user/auth/refresh-token | 
[**register**](AuthService.md#register) | **POST** /v1/user/auth/register | 
[**start_password_reset**](AuthService.md#start_password_reset) | **POST** /v1/user/auth/password-reset/start | 



## cancel_account

> serde_json::Value cancel_account(cancel_account_req)


注销账号。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**cancel_account_req** | [**CancelAccountReq**](CancelAccountReq.md) |  | [required] |

### Return type

[**serde_json::Value**](serde_json::Value.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## check_registration_availability

> models::CheckRegistrationAvailabilityResp check_registration_availability(name, email, phone)


检查注册字段是否可用。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**name** | Option<**String**> | 待检查的账号名 |  |
**email** | Option<**String**> | 待检查的邮箱 |  |
**phone** | Option<**String**> | 待检查的手机号 |  |

### Return type

[**models::CheckRegistrationAvailabilityResp**](CheckRegistrationAvailability_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## complete_password_reset

> serde_json::Value complete_password_reset(complete_password_reset_req)


完成密码找回。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**complete_password_reset_req** | [**CompletePasswordResetReq**](CompletePasswordResetReq.md) |  | [required] |

### Return type

[**serde_json::Value**](serde_json::Value.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## login

> models::LoginResp login(login_req)


登录账号。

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


退出登录。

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


刷新登录令牌。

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


## register

> serde_json::Value register(register_req)


注册账号。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**register_req** | [**RegisterReq**](RegisterReq.md) |  | [required] |

### Return type

[**serde_json::Value**](serde_json::Value.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## start_password_reset

> serde_json::Value start_password_reset(start_password_reset_req)


发起密码找回。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**start_password_reset_req** | [**StartPasswordResetReq**](StartPasswordResetReq.md) |  | [required] |

### Return type

[**serde_json::Value**](serde_json::Value.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

