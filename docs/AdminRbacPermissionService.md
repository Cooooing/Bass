# \AdminRbacPermissionService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeletePermission**](AdminRbacPermissionService.md#DeletePermission) | **Post** /v1/user/rbac/permissions/delete | 
[**PagePermissions**](AdminRbacPermissionService.md#PagePermissions) | **Post** /v1/user/rbac/permissions/page | 
[**UpsertPermission**](AdminRbacPermissionService.md#UpsertPermission) | **Post** /v1/user/rbac/permissions | 



## DeletePermission

> map[string]interface{} DeletePermission(ctx).DeletePermissionReq(deletePermissionReq).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	deletePermissionReq := *openapiclient.NewDeletePermissionReq() // DeletePermissionReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminRbacPermissionService.DeletePermission(context.Background()).DeletePermissionReq(deletePermissionReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminRbacPermissionService.DeletePermission``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeletePermission`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AdminRbacPermissionService.DeletePermission`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeletePermissionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **deletePermissionReq** | [**DeletePermissionReq**](DeletePermissionReq.md) |  | 

### Return type

**map[string]interface{}**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PagePermissions

> PagePermissionsResp PagePermissions(ctx).PagePermissionsReq(pagePermissionsReq).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	pagePermissionsReq := *openapiclient.NewPagePermissionsReq() // PagePermissionsReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminRbacPermissionService.PagePermissions(context.Background()).PagePermissionsReq(pagePermissionsReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminRbacPermissionService.PagePermissions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PagePermissions`: PagePermissionsResp
	fmt.Fprintf(os.Stdout, "Response from `AdminRbacPermissionService.PagePermissions`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPagePermissionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pagePermissionsReq** | [**PagePermissionsReq**](PagePermissionsReq.md) |  | 

### Return type

[**PagePermissionsResp**](PagePermissionsResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpsertPermission

> UpsertPermissionResp UpsertPermission(ctx).UpsertPermissionReq(upsertPermissionReq).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	upsertPermissionReq := *openapiclient.NewUpsertPermissionReq() // UpsertPermissionReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminRbacPermissionService.UpsertPermission(context.Background()).UpsertPermissionReq(upsertPermissionReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminRbacPermissionService.UpsertPermission``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpsertPermission`: UpsertPermissionResp
	fmt.Fprintf(os.Stdout, "Response from `AdminRbacPermissionService.UpsertPermission`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUpsertPermissionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **upsertPermissionReq** | [**UpsertPermissionReq**](UpsertPermissionReq.md) |  | 

### Return type

[**UpsertPermissionResp**](UpsertPermissionResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

