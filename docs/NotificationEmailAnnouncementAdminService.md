# \NotificationEmailAnnouncementAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateEmailAnnouncement**](NotificationEmailAnnouncementAdminService.md#CreateEmailAnnouncement) | **Post** /v1/admin/notification/email-announcements/create | 
[**PageEmailAnnouncements**](NotificationEmailAnnouncementAdminService.md#PageEmailAnnouncements) | **Post** /v1/admin/notification/email-announcements/page | 



## CreateEmailAnnouncement

> CreateEmailAnnouncementResp CreateEmailAnnouncement(ctx).CreateEmailAnnouncementReq(createEmailAnnouncementReq).Execute()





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
	createEmailAnnouncementReq := *openapiclient.NewCreateEmailAnnouncementReq() // CreateEmailAnnouncementReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationEmailAnnouncementAdminService.CreateEmailAnnouncement(context.Background()).CreateEmailAnnouncementReq(createEmailAnnouncementReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationEmailAnnouncementAdminService.CreateEmailAnnouncement``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateEmailAnnouncement`: CreateEmailAnnouncementResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationEmailAnnouncementAdminService.CreateEmailAnnouncement`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateEmailAnnouncementRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createEmailAnnouncementReq** | [**CreateEmailAnnouncementReq**](CreateEmailAnnouncementReq.md) |  | 

### Return type

[**CreateEmailAnnouncementResp**](CreateEmailAnnouncementResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PageEmailAnnouncements

> PageEmailAnnouncementsResp PageEmailAnnouncements(ctx).PageEmailAnnouncementsReq(pageEmailAnnouncementsReq).Execute()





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
	pageEmailAnnouncementsReq := *openapiclient.NewPageEmailAnnouncementsReq() // PageEmailAnnouncementsReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationEmailAnnouncementAdminService.PageEmailAnnouncements(context.Background()).PageEmailAnnouncementsReq(pageEmailAnnouncementsReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationEmailAnnouncementAdminService.PageEmailAnnouncements``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageEmailAnnouncements`: PageEmailAnnouncementsResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationEmailAnnouncementAdminService.PageEmailAnnouncements`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageEmailAnnouncementsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageEmailAnnouncementsReq** | [**PageEmailAnnouncementsReq**](PageEmailAnnouncementsReq.md) |  | 

### Return type

[**PageEmailAnnouncementsResp**](PageEmailAnnouncementsResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

