# \AdminRbacAccountService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**page_account_roles**](AdminRbacAccountService.md#page_account_roles) | **POST** /v1/user/rbac/accounts/roles/page | 
[**page_accounts**](AdminRbacAccountService.md#page_accounts) | **POST** /v1/user/rbac/accounts/page | 
[**set_account_roles**](AdminRbacAccountService.md#set_account_roles) | **POST** /v1/user/rbac/accounts/roles | 



## page_account_roles

> models::PageAccountRolesResp page_account_roles(page_account_roles_req)


查询账号当前拥有的后台角色。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_account_roles_req** | [**PageAccountRolesReq**](PageAccountRolesReq.md) |  | [required] |

### Return type

[**models::PageAccountRolesResp**](PageAccountRoles_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## page_accounts

> models::PageAccountsResp page_accounts(page_accounts_req)


分页查询可授予后台角色的账号目录。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_accounts_req** | [**PageAccountsReq**](PageAccountsReq.md) |  | [required] |

### Return type

[**models::PageAccountsResp**](PageAccounts_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## set_account_roles

> serde_json::Value set_account_roles(set_account_roles_req)


替换账号在指定登录域内拥有的角色授权。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**set_account_roles_req** | [**SetAccountRolesReq**](SetAccountRolesReq.md) |  | [required] |

### Return type

[**serde_json::Value**](serde_json::Value.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

