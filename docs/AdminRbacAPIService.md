# \AdminRbacAPIService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeleteAPIs**](AdminRbacAPIService.md#DeleteAPIs) | **Post** /v1/user/rbac/apis/delete | 
[**PageAPIs**](AdminRbacAPIService.md#PageAPIs) | **Post** /v1/user/rbac/apis/page | 



## DeleteAPIs

> map[string]interface{} DeleteAPIs(ctx).DeleteAPIsReq(deleteAPIsReq).Execute()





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
	deleteAPIsReq := *openapiclient.NewDeleteAPIsReq() // DeleteAPIsReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminRbacAPIService.DeleteAPIs(context.Background()).DeleteAPIsReq(deleteAPIsReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminRbacAPIService.DeleteAPIs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteAPIs`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AdminRbacAPIService.DeleteAPIs`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAPIsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **deleteAPIsReq** | [**DeleteAPIsReq**](DeleteAPIsReq.md) |  | 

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


## PageAPIs

> PageAPIsResp PageAPIs(ctx).PageAPIsReq(pageAPIsReq).Execute()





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
	pageAPIsReq := *openapiclient.NewPageAPIsReq() // PageAPIsReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminRbacAPIService.PageAPIs(context.Background()).PageAPIsReq(pageAPIsReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminRbacAPIService.PageAPIs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageAPIs`: PageAPIsResp
	fmt.Fprintf(os.Stdout, "Response from `AdminRbacAPIService.PageAPIs`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageAPIsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageAPIsReq** | [**PageAPIsReq**](PageAPIsReq.md) |  | 

### Return type

[**PageAPIsResp**](PageAPIsResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

