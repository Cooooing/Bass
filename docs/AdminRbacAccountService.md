# \AdminRbacAccountService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**PageAccountRoles**](AdminRbacAccountService.md#PageAccountRoles) | **Post** /v1/user/rbac/accounts/roles/page | 
[**PageAccounts**](AdminRbacAccountService.md#PageAccounts) | **Post** /v1/user/rbac/accounts/page | 
[**SetAccountRoles**](AdminRbacAccountService.md#SetAccountRoles) | **Post** /v1/user/rbac/accounts/roles | 



## PageAccountRoles

> PageAccountRolesResp PageAccountRoles(ctx).PageAccountRolesReq(pageAccountRolesReq).Execute()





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
	pageAccountRolesReq := *openapiclient.NewPageAccountRolesReq() // PageAccountRolesReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminRbacAccountService.PageAccountRoles(context.Background()).PageAccountRolesReq(pageAccountRolesReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminRbacAccountService.PageAccountRoles``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageAccountRoles`: PageAccountRolesResp
	fmt.Fprintf(os.Stdout, "Response from `AdminRbacAccountService.PageAccountRoles`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageAccountRolesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageAccountRolesReq** | [**PageAccountRolesReq**](PageAccountRolesReq.md) |  | 

### Return type

[**PageAccountRolesResp**](PageAccountRolesResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PageAccounts

> PageAccountsResp PageAccounts(ctx).PageAccountsReq(pageAccountsReq).Execute()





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
	pageAccountsReq := *openapiclient.NewPageAccountsReq() // PageAccountsReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminRbacAccountService.PageAccounts(context.Background()).PageAccountsReq(pageAccountsReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminRbacAccountService.PageAccounts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageAccounts`: PageAccountsResp
	fmt.Fprintf(os.Stdout, "Response from `AdminRbacAccountService.PageAccounts`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageAccountsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageAccountsReq** | [**PageAccountsReq**](PageAccountsReq.md) |  | 

### Return type

[**PageAccountsResp**](PageAccountsResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetAccountRoles

> map[string]interface{} SetAccountRoles(ctx).SetAccountRolesReq(setAccountRolesReq).Execute()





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
	setAccountRolesReq := *openapiclient.NewSetAccountRolesReq() // SetAccountRolesReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminRbacAccountService.SetAccountRoles(context.Background()).SetAccountRolesReq(setAccountRolesReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminRbacAccountService.SetAccountRoles``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetAccountRoles`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AdminRbacAccountService.SetAccountRoles`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetAccountRolesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setAccountRolesReq** | [**SetAccountRolesReq**](SetAccountRolesReq.md) |  | 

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

