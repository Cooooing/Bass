# \NotificationTencentSMSTemplateAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**PageTencentSMSTemplateVersions**](NotificationTencentSMSTemplateAdminService.md#PageTencentSMSTemplateVersions) | **Post** /v1/admin/notification/templates/tencent-sms/versions/page | 
[**PageTencentSMSTemplates**](NotificationTencentSMSTemplateAdminService.md#PageTencentSMSTemplates) | **Post** /v1/admin/notification/templates/tencent-sms/page | 
[**UpdateTencentSMSTemplate**](NotificationTencentSMSTemplateAdminService.md#UpdateTencentSMSTemplate) | **Post** /v1/admin/notification/templates/tencent-sms/update | 



## PageTencentSMSTemplateVersions

> PageTencentSMSTemplateVersionsResp PageTencentSMSTemplateVersions(ctx).PageTencentSMSTemplateVersionsReq(pageTencentSMSTemplateVersionsReq).Execute()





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
	pageTencentSMSTemplateVersionsReq := *openapiclient.NewPageTencentSMSTemplateVersionsReq() // PageTencentSMSTemplateVersionsReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationTencentSMSTemplateAdminService.PageTencentSMSTemplateVersions(context.Background()).PageTencentSMSTemplateVersionsReq(pageTencentSMSTemplateVersionsReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationTencentSMSTemplateAdminService.PageTencentSMSTemplateVersions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageTencentSMSTemplateVersions`: PageTencentSMSTemplateVersionsResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationTencentSMSTemplateAdminService.PageTencentSMSTemplateVersions`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageTencentSMSTemplateVersionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageTencentSMSTemplateVersionsReq** | [**PageTencentSMSTemplateVersionsReq**](PageTencentSMSTemplateVersionsReq.md) |  | 

### Return type

[**PageTencentSMSTemplateVersionsResp**](PageTencentSMSTemplateVersionsResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PageTencentSMSTemplates

> PageTencentSMSTemplatesResp PageTencentSMSTemplates(ctx).PageTencentSMSTemplatesReq(pageTencentSMSTemplatesReq).Execute()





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
	pageTencentSMSTemplatesReq := *openapiclient.NewPageTencentSMSTemplatesReq() // PageTencentSMSTemplatesReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationTencentSMSTemplateAdminService.PageTencentSMSTemplates(context.Background()).PageTencentSMSTemplatesReq(pageTencentSMSTemplatesReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationTencentSMSTemplateAdminService.PageTencentSMSTemplates``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageTencentSMSTemplates`: PageTencentSMSTemplatesResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationTencentSMSTemplateAdminService.PageTencentSMSTemplates`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageTencentSMSTemplatesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageTencentSMSTemplatesReq** | [**PageTencentSMSTemplatesReq**](PageTencentSMSTemplatesReq.md) |  | 

### Return type

[**PageTencentSMSTemplatesResp**](PageTencentSMSTemplatesResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateTencentSMSTemplate

> UpdateTencentSMSTemplateResp UpdateTencentSMSTemplate(ctx).UpdateTencentSMSTemplateReq(updateTencentSMSTemplateReq).Execute()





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
	updateTencentSMSTemplateReq := *openapiclient.NewUpdateTencentSMSTemplateReq() // UpdateTencentSMSTemplateReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationTencentSMSTemplateAdminService.UpdateTencentSMSTemplate(context.Background()).UpdateTencentSMSTemplateReq(updateTencentSMSTemplateReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationTencentSMSTemplateAdminService.UpdateTencentSMSTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateTencentSMSTemplate`: UpdateTencentSMSTemplateResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationTencentSMSTemplateAdminService.UpdateTencentSMSTemplate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUpdateTencentSMSTemplateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **updateTencentSMSTemplateReq** | [**UpdateTencentSMSTemplateReq**](UpdateTencentSMSTemplateReq.md) |  | 

### Return type

[**UpdateTencentSMSTemplateResp**](UpdateTencentSMSTemplateResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

