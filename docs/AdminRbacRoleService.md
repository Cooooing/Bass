# \AdminRbacRoleService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**delete_role**](AdminRbacRoleService.md#delete_role) | **POST** /v1/user/rbac/roles/delete | 
[**page_roles**](AdminRbacRoleService.md#page_roles) | **POST** /v1/user/rbac/roles/page | 
[**set_role_permissions**](AdminRbacRoleService.md#set_role_permissions) | **POST** /v1/user/rbac/roles/permissions | 
[**upsert_role**](AdminRbacRoleService.md#upsert_role) | **POST** /v1/user/rbac/roles | 



## delete_role

> serde_json::Value delete_role(delete_role_req)


删除自定义角色。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**delete_role_req** | [**DeleteRoleReq**](DeleteRoleReq.md) |  | [required] |

### Return type

[**serde_json::Value**](serde_json::Value.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## page_roles

> models::PageRolesResp page_roles(page_roles_req)


查询角色。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_roles_req** | [**PageRolesReq**](PageRolesReq.md) |  | [required] |

### Return type

[**models::PageRolesResp**](PageRoles_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## set_role_permissions

> serde_json::Value set_role_permissions(set_role_permissions_req)


替换角色的 UI 权限集合。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**set_role_permissions_req** | [**SetRolePermissionsReq**](SetRolePermissionsReq.md) |  | [required] |

### Return type

[**serde_json::Value**](serde_json::Value.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## upsert_role

> models::UpsertRoleResp upsert_role(upsert_role_req)


保存自定义角色。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**upsert_role_req** | [**UpsertRoleReq**](UpsertRoleReq.md) |  | [required] |

### Return type

[**models::UpsertRoleResp**](UpsertRole_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

