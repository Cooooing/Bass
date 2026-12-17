# \NotificationEmailTemplateAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**PageEmailTemplateVersions**](NotificationEmailTemplateAdminService.md#PageEmailTemplateVersions) | **Post** /v1/admin/notification/templates/email/versions/page | 
[**PageEmailTemplates**](NotificationEmailTemplateAdminService.md#PageEmailTemplates) | **Post** /v1/admin/notification/templates/email/page | 
[**UpdateEmailTemplate**](NotificationEmailTemplateAdminService.md#UpdateEmailTemplate) | **Post** /v1/admin/notification/templates/email/update | 



## PageEmailTemplateVersions

> PageEmailTemplateVersionsResp PageEmailTemplateVersions(ctx).PageEmailTemplateVersionsReq(pageEmailTemplateVersionsReq).Execute()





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
	pageEmailTemplateVersionsReq := *openapiclient.NewPageEmailTemplateVersionsReq() // PageEmailTemplateVersionsReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationEmailTemplateAdminService.PageEmailTemplateVersions(context.Background()).PageEmailTemplateVersionsReq(pageEmailTemplateVersionsReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationEmailTemplateAdminService.PageEmailTemplateVersions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageEmailTemplateVersions`: PageEmailTemplateVersionsResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationEmailTemplateAdminService.PageEmailTemplateVersions`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageEmailTemplateVersionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageEmailTemplateVersionsReq** | [**PageEmailTemplateVersionsReq**](PageEmailTemplateVersionsReq.md) |  | 

### Return type

[**PageEmailTemplateVersionsResp**](PageEmailTemplateVersionsResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PageEmailTemplates

> PageEmailTemplatesResp PageEmailTemplates(ctx).PageEmailTemplatesReq(pageEmailTemplatesReq).Execute()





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
	pageEmailTemplatesReq := *openapiclient.NewPageEmailTemplatesReq() // PageEmailTemplatesReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationEmailTemplateAdminService.PageEmailTemplates(context.Background()).PageEmailTemplatesReq(pageEmailTemplatesReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationEmailTemplateAdminService.PageEmailTemplates``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageEmailTemplates`: PageEmailTemplatesResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationEmailTemplateAdminService.PageEmailTemplates`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageEmailTemplatesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageEmailTemplatesReq** | [**PageEmailTemplatesReq**](PageEmailTemplatesReq.md) |  | 

### Return type

[**PageEmailTemplatesResp**](PageEmailTemplatesResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateEmailTemplate

> UpdateEmailTemplateResp UpdateEmailTemplate(ctx).UpdateEmailTemplateReq(updateEmailTemplateReq).Execute()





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
	updateEmailTemplateReq := *openapiclient.NewUpdateEmailTemplateReq() // UpdateEmailTemplateReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationEmailTemplateAdminService.UpdateEmailTemplate(context.Background()).UpdateEmailTemplateReq(updateEmailTemplateReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationEmailTemplateAdminService.UpdateEmailTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateEmailTemplate`: UpdateEmailTemplateResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationEmailTemplateAdminService.UpdateEmailTemplate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUpdateEmailTemplateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **updateEmailTemplateReq** | [**UpdateEmailTemplateReq**](UpdateEmailTemplateReq.md) |  | 

### Return type

[**UpdateEmailTemplateResp**](UpdateEmailTemplateResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

