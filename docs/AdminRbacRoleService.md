# \AdminRbacRoleService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeleteRole**](AdminRbacRoleService.md#DeleteRole) | **Post** /v1/user/rbac/roles/delete | 
[**PageRoles**](AdminRbacRoleService.md#PageRoles) | **Post** /v1/user/rbac/roles/page | 
[**SetRolePermissions**](AdminRbacRoleService.md#SetRolePermissions) | **Post** /v1/user/rbac/roles/permissions | 
[**UpsertRole**](AdminRbacRoleService.md#UpsertRole) | **Post** /v1/user/rbac/roles | 



## DeleteRole

> map[string]interface{} DeleteRole(ctx).DeleteRoleReq(deleteRoleReq).Execute()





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
	deleteRoleReq := *openapiclient.NewDeleteRoleReq() // DeleteRoleReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminRbacRoleService.DeleteRole(context.Background()).DeleteRoleReq(deleteRoleReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminRbacRoleService.DeleteRole``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteRole`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AdminRbacRoleService.DeleteRole`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteRoleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **deleteRoleReq** | [**DeleteRoleReq**](DeleteRoleReq.md) |  | 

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


## PageRoles

> PageRolesResp PageRoles(ctx).PageRolesReq(pageRolesReq).Execute()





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
	pageRolesReq := *openapiclient.NewPageRolesReq() // PageRolesReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminRbacRoleService.PageRoles(context.Background()).PageRolesReq(pageRolesReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminRbacRoleService.PageRoles``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageRoles`: PageRolesResp
	fmt.Fprintf(os.Stdout, "Response from `AdminRbacRoleService.PageRoles`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageRolesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageRolesReq** | [**PageRolesReq**](PageRolesReq.md) |  | 

### Return type

[**PageRolesResp**](PageRolesResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetRolePermissions

> map[string]interface{} SetRolePermissions(ctx).SetRolePermissionsReq(setRolePermissionsReq).Execute()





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
	setRolePermissionsReq := *openapiclient.NewSetRolePermissionsReq() // SetRolePermissionsReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminRbacRoleService.SetRolePermissions(context.Background()).SetRolePermissionsReq(setRolePermissionsReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminRbacRoleService.SetRolePermissions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetRolePermissions`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AdminRbacRoleService.SetRolePermissions`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetRolePermissionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setRolePermissionsReq** | [**SetRolePermissionsReq**](SetRolePermissionsReq.md) |  | 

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


## UpsertRole

> UpsertRoleResp UpsertRole(ctx).UpsertRoleReq(upsertRoleReq).Execute()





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
	upsertRoleReq := *openapiclient.NewUpsertRoleReq() // UpsertRoleReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminRbacRoleService.UpsertRole(context.Background()).UpsertRoleReq(upsertRoleReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminRbacRoleService.UpsertRole``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpsertRole`: UpsertRoleResp
	fmt.Fprintf(os.Stdout, "Response from `AdminRbacRoleService.UpsertRole`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUpsertRoleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **upsertRoleReq** | [**UpsertRoleReq**](UpsertRoleReq.md) |  | 

### Return type

[**UpsertRoleResp**](UpsertRoleResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

