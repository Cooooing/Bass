# \AdminRbacPermissionService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**delete_permission**](AdminRbacPermissionService.md#delete_permission) | **POST** /v1/user/rbac/permissions/delete | 
[**page_permissions**](AdminRbacPermissionService.md#page_permissions) | **POST** /v1/user/rbac/permissions/page | 
[**upsert_permission**](AdminRbacPermissionService.md#upsert_permission) | **POST** /v1/user/rbac/permissions | 



## delete_permission

> serde_json::Value delete_permission(delete_permission_req)


删除自定义 UI 权限。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**delete_permission_req** | [**DeletePermissionReq**](DeletePermissionReq.md) |  | [required] |

### Return type

[**serde_json::Value**](serde_json::Value.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## page_permissions

> models::PagePermissionsResp page_permissions(page_permissions_req)


查询权限树。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_permissions_req** | [**PagePermissionsReq**](PagePermissionsReq.md) |  | [required] |

### Return type

[**models::PagePermissionsResp**](PagePermissions_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## upsert_permission

> models::UpsertPermissionResp upsert_permission(upsert_permission_req)


保存自定义 UI 权限与其 API 关联。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**upsert_permission_req** | [**UpsertPermissionReq**](UpsertPermissionReq.md) |  | [required] |

### Return type

[**models::UpsertPermissionResp**](UpsertPermission_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

