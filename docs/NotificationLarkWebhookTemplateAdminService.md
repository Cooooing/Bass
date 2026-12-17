# \NotificationLarkWebhookTemplateAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**PageLarkWebhookTemplateVersions**](NotificationLarkWebhookTemplateAdminService.md#PageLarkWebhookTemplateVersions) | **Post** /v1/admin/notification/templates/lark-webhook/versions/page | 
[**PageLarkWebhookTemplates**](NotificationLarkWebhookTemplateAdminService.md#PageLarkWebhookTemplates) | **Post** /v1/admin/notification/templates/lark-webhook/page | 
[**UpdateLarkWebhookTemplate**](NotificationLarkWebhookTemplateAdminService.md#UpdateLarkWebhookTemplate) | **Post** /v1/admin/notification/templates/lark-webhook/update | 



## PageLarkWebhookTemplateVersions

> PageLarkWebhookTemplateVersionsResp PageLarkWebhookTemplateVersions(ctx).PageLarkWebhookTemplateVersionsReq(pageLarkWebhookTemplateVersionsReq).Execute()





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
	pageLarkWebhookTemplateVersionsReq := *openapiclient.NewPageLarkWebhookTemplateVersionsReq() // PageLarkWebhookTemplateVersionsReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationLarkWebhookTemplateAdminService.PageLarkWebhookTemplateVersions(context.Background()).PageLarkWebhookTemplateVersionsReq(pageLarkWebhookTemplateVersionsReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationLarkWebhookTemplateAdminService.PageLarkWebhookTemplateVersions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageLarkWebhookTemplateVersions`: PageLarkWebhookTemplateVersionsResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationLarkWebhookTemplateAdminService.PageLarkWebhookTemplateVersions`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageLarkWebhookTemplateVersionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageLarkWebhookTemplateVersionsReq** | [**PageLarkWebhookTemplateVersionsReq**](PageLarkWebhookTemplateVersionsReq.md) |  | 

### Return type

[**PageLarkWebhookTemplateVersionsResp**](PageLarkWebhookTemplateVersionsResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PageLarkWebhookTemplates

> PageLarkWebhookTemplatesResp PageLarkWebhookTemplates(ctx).PageLarkWebhookTemplatesReq(pageLarkWebhookTemplatesReq).Execute()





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
	pageLarkWebhookTemplatesReq := *openapiclient.NewPageLarkWebhookTemplatesReq() // PageLarkWebhookTemplatesReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationLarkWebhookTemplateAdminService.PageLarkWebhookTemplates(context.Background()).PageLarkWebhookTemplatesReq(pageLarkWebhookTemplatesReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationLarkWebhookTemplateAdminService.PageLarkWebhookTemplates``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageLarkWebhookTemplates`: PageLarkWebhookTemplatesResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationLarkWebhookTemplateAdminService.PageLarkWebhookTemplates`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageLarkWebhookTemplatesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageLarkWebhookTemplatesReq** | [**PageLarkWebhookTemplatesReq**](PageLarkWebhookTemplatesReq.md) |  | 

### Return type

[**PageLarkWebhookTemplatesResp**](PageLarkWebhookTemplatesResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateLarkWebhookTemplate

> UpdateLarkWebhookTemplateResp UpdateLarkWebhookTemplate(ctx).UpdateLarkWebhookTemplateReq(updateLarkWebhookTemplateReq).Execute()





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
	updateLarkWebhookTemplateReq := *openapiclient.NewUpdateLarkWebhookTemplateReq() // UpdateLarkWebhookTemplateReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationLarkWebhookTemplateAdminService.UpdateLarkWebhookTemplate(context.Background()).UpdateLarkWebhookTemplateReq(updateLarkWebhookTemplateReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationLarkWebhookTemplateAdminService.UpdateLarkWebhookTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateLarkWebhookTemplate`: UpdateLarkWebhookTemplateResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationLarkWebhookTemplateAdminService.UpdateLarkWebhookTemplate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUpdateLarkWebhookTemplateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **updateLarkWebhookTemplateReq** | [**UpdateLarkWebhookTemplateReq**](UpdateLarkWebhookTemplateReq.md) |  | 

### Return type

[**UpdateLarkWebhookTemplateResp**](UpdateLarkWebhookTemplateResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

