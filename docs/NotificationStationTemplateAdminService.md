# \NotificationStationTemplateAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**PageStationTemplateVersions**](NotificationStationTemplateAdminService.md#PageStationTemplateVersions) | **Post** /v1/admin/notification/templates/station/versions/page | 
[**PageStationTemplates**](NotificationStationTemplateAdminService.md#PageStationTemplates) | **Post** /v1/admin/notification/templates/station/page | 
[**UpdateStationTemplate**](NotificationStationTemplateAdminService.md#UpdateStationTemplate) | **Post** /v1/admin/notification/templates/station/update | 



## PageStationTemplateVersions

> PageStationTemplateVersionsResp PageStationTemplateVersions(ctx).PageStationTemplateVersionsReq(pageStationTemplateVersionsReq).Execute()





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
	pageStationTemplateVersionsReq := *openapiclient.NewPageStationTemplateVersionsReq() // PageStationTemplateVersionsReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationStationTemplateAdminService.PageStationTemplateVersions(context.Background()).PageStationTemplateVersionsReq(pageStationTemplateVersionsReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationStationTemplateAdminService.PageStationTemplateVersions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageStationTemplateVersions`: PageStationTemplateVersionsResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationStationTemplateAdminService.PageStationTemplateVersions`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageStationTemplateVersionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageStationTemplateVersionsReq** | [**PageStationTemplateVersionsReq**](PageStationTemplateVersionsReq.md) |  | 

### Return type

[**PageStationTemplateVersionsResp**](PageStationTemplateVersionsResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PageStationTemplates

> PageStationTemplatesResp PageStationTemplates(ctx).PageStationTemplatesReq(pageStationTemplatesReq).Execute()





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
	pageStationTemplatesReq := *openapiclient.NewPageStationTemplatesReq() // PageStationTemplatesReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationStationTemplateAdminService.PageStationTemplates(context.Background()).PageStationTemplatesReq(pageStationTemplatesReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationStationTemplateAdminService.PageStationTemplates``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageStationTemplates`: PageStationTemplatesResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationStationTemplateAdminService.PageStationTemplates`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageStationTemplatesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageStationTemplatesReq** | [**PageStationTemplatesReq**](PageStationTemplatesReq.md) |  | 

### Return type

[**PageStationTemplatesResp**](PageStationTemplatesResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateStationTemplate

> UpdateStationTemplateResp UpdateStationTemplate(ctx).UpdateStationTemplateReq(updateStationTemplateReq).Execute()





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
	updateStationTemplateReq := *openapiclient.NewUpdateStationTemplateReq() // UpdateStationTemplateReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationStationTemplateAdminService.UpdateStationTemplate(context.Background()).UpdateStationTemplateReq(updateStationTemplateReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationStationTemplateAdminService.UpdateStationTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateStationTemplate`: UpdateStationTemplateResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationStationTemplateAdminService.UpdateStationTemplate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUpdateStationTemplateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **updateStationTemplateReq** | [**UpdateStationTemplateReq**](UpdateStationTemplateReq.md) |  | 

### Return type

[**UpdateStationTemplateResp**](UpdateStationTemplateResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

